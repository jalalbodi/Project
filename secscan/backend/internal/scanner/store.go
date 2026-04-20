package scanner

import (
	"sync"
	"time"
)

type ScanJob struct {
	mu          sync.RWMutex
	report      *ScanReport
	subscribers map[chan ScanUpdate]struct{}
}

type Store struct {
	mu   sync.RWMutex
	jobs map[string]*ScanJob
}

func NewStore() *Store {
	return &Store{jobs: make(map[string]*ScanJob)}
}

func (s *Store) Create(report *ScanReport) *ScanJob {
	job := &ScanJob{
		report:      report,
		subscribers: make(map[chan ScanUpdate]struct{}),
	}

	s.mu.Lock()
	s.jobs[report.ID] = job
	s.mu.Unlock()

	return job
}

func (s *Store) Get(id string) (*ScanJob, bool) {
	s.mu.RLock()
	job, ok := s.jobs[id]
	s.mu.RUnlock()
	return job, ok
}

func (j *ScanJob) Update(fn func(report *ScanReport)) ScanReport {
	j.mu.Lock()
	defer j.mu.Unlock()

	fn(j.report)
	j.report.UpdatedAt = time.Now().UTC()

	return cloneReport(j.report)
}

func (j *ScanJob) Snapshot() ScanReport {
	j.mu.RLock()
	defer j.mu.RUnlock()
	return cloneReport(j.report)
}

func (j *ScanJob) Subscribe() (<-chan ScanUpdate, func()) {
	ch := make(chan ScanUpdate, 32)

	j.mu.Lock()
	j.subscribers[ch] = struct{}{}
	j.mu.Unlock()

	unsubscribe := func() {
		j.mu.Lock()
		delete(j.subscribers, ch)
		j.mu.Unlock()
	}

	return ch, unsubscribe
}

func (j *ScanJob) Publish(update ScanUpdate) {
	j.mu.RLock()
	subs := make([]chan ScanUpdate, 0, len(j.subscribers))
	for ch := range j.subscribers {
		subs = append(subs, ch)
	}
	j.mu.RUnlock()

	for _, ch := range subs {
		select {
		case ch <- update:
		default:
		}
	}
}

func cloneReport(report *ScanReport) ScanReport {
	out := *report
	out.Vulnerabilities = append([]Vulnerability(nil), report.Vulnerabilities...)
	out.Modules = make(map[string]*ModuleResult, len(report.Modules))

	for name, module := range report.Modules {
		moduleCopy := *module
		moduleCopy.Findings = append([]Vulnerability(nil), module.Findings...)
		moduleCopy.Meta = cloneMap(module.Meta)
		out.Modules[name] = &moduleCopy
	}

	return out
}

func cloneMap(input map[string]any) map[string]any {
	if input == nil {
		return nil
	}

	out := make(map[string]any, len(input))
	for key, value := range input {
		switch cast := value.(type) {
		case []string:
			out[key] = append([]string(nil), cast...)
		case []int:
			out[key] = append([]int(nil), cast...)
		case map[string]string:
			copyMap := make(map[string]string, len(cast))
			for nestedKey, nestedValue := range cast {
				copyMap[nestedKey] = nestedValue
			}
			out[key] = copyMap
		case map[string]any:
			out[key] = cloneMap(cast)
		default:
			out[key] = value
		}
	}

	return out
}
