import { ScanReport } from "@/lib/types";

interface ScoreSummaryProps {
  report: ScanReport | null;
  loading: boolean;
}

export function ScoreSummary({ report, loading }: ScoreSummaryProps) {
  return (
    <section className="grid gap-6 lg:grid-cols-[0.7fr_1.3fr]">
      <div className="panel-dark p-8">
        <p className="text-sm uppercase tracking-[0.2em] text-cloud/70">Overall grade</p>
        <div className="mt-6 flex items-end gap-4">
          <span className="text-7xl font-bold">{loading ? "…" : report?.grade ?? "-"}</span>
          <span className="pb-3 text-sm uppercase tracking-[0.2em] text-cloud/70">
            {loading ? "scoring" : `${report?.score ?? 0}/100`}
          </span>
        </div>
        <p className="mt-6 text-sm leading-7 text-white/75">
          {report?.normalized_target ?? "Initializing scan target..."}
        </p>
      </div>

      <div className="panel p-8">
        <p className="text-sm uppercase tracking-[0.2em] text-pine/80">Assessment summary</p>
        <div className="mt-5 grid gap-4 sm:grid-cols-3">
          {[
            {
              label: "Modules Completed",
              value: loading ? "…" : `${report?.summary.modules_completed ?? 0}/${report?.summary.modules_total ?? 7}`
            },
            {
              label: "Warnings",
              value: loading ? "…" : String(report?.summary.warning_count ?? 0)
            },
            {
              label: "Failures",
              value: loading ? "…" : String(report?.summary.fail_count ?? 0)
            }
          ].map((item) => (
            <div key={item.label} className="rounded-2xl border border-ink/10 bg-white/70 p-4">
              <p className="text-sm text-ink/55">{item.label}</p>
              <p className="mt-2 text-3xl font-semibold text-ink">{item.value}</p>
            </div>
          ))}
        </div>
      </div>
    </section>
  );
}
