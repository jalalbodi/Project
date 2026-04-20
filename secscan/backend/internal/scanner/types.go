package scanner

import "secscan/backend/internal/scanner/model"

type Status = model.Status
type Severity = model.Severity
type Vulnerability = model.Vulnerability
type ModuleResult = model.ModuleResult
type Summary = model.Summary
type ScanReport = model.ScanReport
type ScanUpdate = model.ScanUpdate
type ResolvedTarget = model.ResolvedTarget
type Module = model.Module

const (
	StatusQueued    = model.StatusQueued
	StatusRunning   = model.StatusRunning
	StatusCompleted = model.StatusCompleted
	StatusFailed    = model.StatusFailed
)

const (
	SeverityInfo     = model.SeverityInfo
	SeverityLow      = model.SeverityLow
	SeverityMedium   = model.SeverityMedium
	SeverityHigh     = model.SeverityHigh
	SeverityCritical = model.SeverityCritical
)
