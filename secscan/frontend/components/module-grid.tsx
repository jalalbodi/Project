import clsx from "clsx";

import { ScanReport } from "@/lib/types";

interface ModuleGridProps {
  report: ScanReport | null;
}

export function ModuleGrid({ report }: ModuleGridProps) {
  const modules = Object.values(report?.modules ?? {});

  return (
    <section className="panel p-6">
      <div className="flex flex-wrap items-end justify-between gap-3">
        <div>
          <p className="text-sm uppercase tracking-[0.2em] text-pine/80">Modules</p>
          <h2 className="mt-2 text-2xl font-semibold text-ink">Parallel Scanner Results</h2>
        </div>
      </div>

      <div className="mt-6 grid gap-4 md:grid-cols-2 xl:grid-cols-4">
        {modules.map((module) => (
          <article key={module.name} className="rounded-[24px] border border-ink/10 bg-white/80 p-5">
            <div className="flex items-center justify-between gap-3">
              <h3 className="text-lg font-semibold text-ink">{module.name}</h3>
              <span
                className={clsx(
                  "badge px-2.5 py-1 text-[10px]",
                  module.status === "completed"
                    ? "bg-pine/15 text-pine"
                    : module.status === "failed"
                      ? "bg-ember/15 text-ember"
                      : "bg-gold/15 text-gold"
                )}
              >
                {module.status}
              </span>
            </div>
            <p className="mt-5 text-4xl font-bold text-ink">{module.score ?? 0}</p>
            <p className="mt-1 text-sm text-ink/55">module score</p>
            <div className="mt-4 flex items-center justify-between text-sm text-ink/60">
              <span>{module.findings.length} findings</span>
              <span>{module.duration_ms ?? 0} ms</span>
            </div>
            {module.error ? (
              <p className="mt-4 rounded-2xl bg-ember/10 px-3 py-2 text-sm text-ember">{module.error}</p>
            ) : null}
          </article>
        ))}
      </div>
    </section>
  );
}
