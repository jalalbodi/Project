export type Status = "queued" | "running" | "completed" | "failed";
export type Severity = "info" | "low" | "medium" | "high" | "critical";

export interface Vulnerability {
  id: string;
  module: string;
  title: string;
  severity: Severity;
  owasp: string;
  description: string;
  evidence: string;
  recommendation: string;
  references?: string[];
}

export interface ModuleResult {
  name: string;
  status: Status;
  score: number;
  started_at?: string;
  completed_at?: string;
  duration_ms?: number;
  error?: string;
  meta?: Record<string, unknown>;
  findings: Vulnerability[];
}

export interface ScanSummary {
  modules_total: number;
  modules_completed: number;
  passed_checks: number;
  warning_count: number;
  fail_count: number;
}

export interface ScanReport {
  id: string;
  target: string;
  normalized_target: string;
  status: Status;
  score: number;
  grade: string;
  progress: number;
  created_at: string;
  updated_at: string;
  summary: ScanSummary;
  modules: Record<string, ModuleResult>;
  vulnerabilities: Vulnerability[];
}

export interface ScanUpdate {
  type: string;
  scan_id: string;
  status: Status;
  module?: string;
  message: string;
  progress: number;
  timestamp: string;
  report?: ScanReport;
}

export interface StartScanResponse {
  scan_id: string;
  status: Status;
  url: string;
}
