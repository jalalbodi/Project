package scanner

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"

	"secscan/backend/internal/scanner/modules"
)

type Service struct {
	store      *Store
	logger     *slog.Logger
	httpClient *http.Client
	modules    []Module
}

func NewService(logger *slog.Logger) *Service {
	moduleList := []Module{
		modules.NewPortsScanner(),
		modules.NewHeadersScanner(),
		modules.NewTLSScanner(),
		modules.NewFuzzScanner(),
		modules.NewXSSScanner(),
		modules.NewSQLiScanner(),
		modules.NewCVEScanner(logger),
	}

	return &Service{
		store:      NewStore(),
		logger:     logger,
		httpClient: NewSafeHTTPClient(15 * time.Second),
		modules:    moduleList,
	}
}

func (s *Service) StartScan(ctx context.Context, rawTarget string) (string, error) {
	target, err := ResolveAndValidateTarget(ctx, rawTarget)
	if err != nil {
		return "", err
	}

	id := uuid.NewString()
	report := &ScanReport{
		ID:               id,
		Target:           rawTarget,
		NormalizedTarget: target.DisplayURL,
		Status:           StatusQueued,
		Score:            0,
		Grade:            "N/A",
		Progress:         0,
		CreatedAt:        time.Now().UTC(),
		UpdatedAt:        time.Now().UTC(),
		Summary: Summary{
			ModulesTotal: len(s.modules),
		},
		Modules: make(map[string]*ModuleResult, len(s.modules)),
	}

	for _, module := range s.modules {
		report.Modules[module.Name()] = &ModuleResult{
			Name:   module.Name(),
			Status: StatusQueued,
			Meta:   map[string]any{},
		}
	}

	job := s.store.Create(report)
	job.Publish(ScanUpdate{
		Type:      "queued",
		ScanID:    id,
		Status:    StatusQueued,
		Message:   "scan queued",
		Progress:  0,
		Timestamp: time.Now().UTC(),
	})

	go s.runScan(context.Background(), job, target)

	return id, nil
}

func (s *Service) Get(id string) (ScanReport, error) {
	job, ok := s.store.Get(id)
	if !ok {
		return ScanReport{}, errors.New("scan not found")
	}

	return job.Snapshot(), nil
}

func (s *Service) Subscribe(id string) (<-chan ScanUpdate, func(), error) {
	job, ok := s.store.Get(id)
	if !ok {
		return nil, nil, errors.New("scan not found")
	}

	ch, unsubscribe := job.Subscribe()
	return ch, unsubscribe, nil
}

func (s *Service) runScan(ctx context.Context, job *ScanJob, target *ResolvedTarget) {
	job.Update(func(report *ScanReport) {
		report.Status = StatusRunning
		report.Progress = 1
	})

	job.Publish(ScanUpdate{
		Type:      "started",
		ScanID:    job.Snapshot().ID,
		Status:    StatusRunning,
		Message:   "scan started",
		Progress:  1,
		Timestamp: time.Now().UTC(),
	})

	type moduleExecution struct {
		module Module
	}

	tasks := make(chan moduleExecution)
	results := make(chan ModuleResult)
	var workerWG sync.WaitGroup

	workerCount := 4
	if len(s.modules) < workerCount {
		workerCount = len(s.modules)
	}

	for i := 0; i < workerCount; i++ {
		workerWG.Add(1)
		go func() {
			defer workerWG.Done()

			for task := range tasks {
				moduleName := task.module.Name()
				started := time.Now().UTC()

				job.Update(func(report *ScanReport) {
					report.Modules[moduleName].Status = StatusRunning
					report.Modules[moduleName].StartedAt = started
				})

				job.Publish(ScanUpdate{
					Type:      "module_started",
					ScanID:    job.Snapshot().ID,
					Status:    StatusRunning,
					Module:    moduleName,
					Message:   fmt.Sprintf("%s scan started", moduleName),
					Progress:  job.Snapshot().Progress,
					Timestamp: time.Now().UTC(),
				})

				moduleResult := task.module.Run(ctx, target, s.httpClient)
				moduleResult.Name = moduleName
				moduleResult.StartedAt = started
				if moduleResult.CompletedAt.IsZero() {
					moduleResult.CompletedAt = time.Now().UTC()
				}
				moduleResult.DurationMS = moduleResult.CompletedAt.Sub(started).Milliseconds()

				results <- moduleResult
			}
		}()
	}

	go func() {
		for _, module := range s.modules {
			tasks <- moduleExecution{module: module}
		}
		close(tasks)
		workerWG.Wait()
		close(results)
	}()

	completed := 0
	for result := range results {
		completed++

		progress := 5 + int(float64(completed)/float64(len(s.modules))*90)
		snapshot := job.Update(func(report *ScanReport) {
			module := report.Modules[result.Name]
			module.Status = result.Status
			module.CompletedAt = result.CompletedAt
			module.DurationMS = result.DurationMS
			module.Score = clampScore(result.Score)
			module.Meta = cloneMap(result.Meta)
			module.Error = result.Error
			module.Findings = append([]Vulnerability(nil), result.Findings...)

			report.Progress = progress
			report.Summary.ModulesCompleted = completed
		})

		job.Publish(ScanUpdate{
			Type:      "module_completed",
			ScanID:    snapshot.ID,
			Status:    StatusRunning,
			Module:    result.Name,
			Message:   fmt.Sprintf("%s scan completed", result.Name),
			Progress:  progress,
			Timestamp: time.Now().UTC(),
		})
	}

	finalSnapshot := job.Update(func(report *ScanReport) {
		report.Status = StatusCompleted
		report.Progress = 100
		report.Vulnerabilities = collectFindings(report.Modules)
		report.Score = computeOverallScore(report.Modules)
		report.Grade = GradeFromScore(report.Score)
		report.Summary.WarningCount, report.Summary.FailCount, report.Summary.PassedChecks = summarize(report.Modules)
	})

	job.Publish(ScanUpdate{
		Type:      "completed",
		ScanID:    finalSnapshot.ID,
		Status:    StatusCompleted,
		Message:   "scan completed",
		Progress:  100,
		Timestamp: time.Now().UTC(),
		Report:    &finalSnapshot,
	})

	s.logger.Info("scan completed",
		"scan_id", finalSnapshot.ID,
		"target", finalSnapshot.NormalizedTarget,
		"score", finalSnapshot.Score,
		"grade", finalSnapshot.Grade,
	)
}

func collectFindings(modules map[string]*ModuleResult) []Vulnerability {
	var findings []Vulnerability
	for _, module := range modules {
		findings = append(findings, module.Findings...)
	}

	sort.SliceStable(findings, func(i, j int) bool {
		return severityRank(findings[i].Severity) > severityRank(findings[j].Severity)
	})

	return findings
}

func summarize(modules map[string]*ModuleResult) (warnings int, fails int, passed int) {
	for _, module := range modules {
		if len(module.Findings) == 0 && module.Status == StatusCompleted {
			passed++
		}

		for _, finding := range module.Findings {
			switch finding.Severity {
			case SeverityInfo, SeverityLow:
				warnings++
			default:
				fails++
			}
		}
	}

	return warnings, fails, passed
}

func severityRank(severity Severity) int {
	switch severity {
	case SeverityCritical:
		return 5
	case SeverityHigh:
		return 4
	case SeverityMedium:
		return 3
	case SeverityLow:
		return 2
	default:
		return 1
	}
}

func computeOverallScore(modules map[string]*ModuleResult) int {
	if len(modules) == 0 {
		return 0
	}

	total := 0
	for _, module := range modules {
		total += clampScore(module.Score)
	}

	return total / len(modules)
}

func GradeFromScore(score int) string {
	switch {
	case score >= 90:
		return "A"
	case score >= 80:
		return "B"
	case score >= 70:
		return "C"
	case score >= 60:
		return "D"
	case score >= 50:
		return "E"
	default:
		return "F"
	}
}

func clampScore(score int) int {
	switch {
	case score < 0:
		return 0
	case score > 100:
		return 100
	default:
		return score
	}
}
