import { ScanUpdate } from "@/lib/types";

interface LiveTimelineProps {
  timeline: ScanUpdate[];
  loading: boolean;
}

export function LiveTimeline({ timeline, loading }: LiveTimelineProps) {
  return (
    <div className="panel p-6">
      <p className="text-sm uppercase tracking-[0.2em] text-pine/80">Live stream</p>
      <h2 className="mt-2 text-2xl font-semibold text-ink">Execution Timeline</h2>
      <div className="mt-5 space-y-3">
        {timeline.length === 0 && loading ? (
          <div className="rounded-2xl border border-ink/10 bg-white/70 px-4 py-4 text-sm text-ink/60">
            Waiting for backend events...
          </div>
        ) : null}

        {timeline.map((item) => (
          <div key={`${item.type}-${item.timestamp}-${item.module ?? ""}`} className="rounded-2xl border border-ink/10 bg-white/75 px-4 py-4">
            <div className="flex items-center justify-between gap-3">
              <p className="text-sm font-semibold uppercase tracking-[0.16em] text-ink">
                {item.module ?? item.type}
              </p>
              <span className="text-xs text-ink/45">{new Date(item.timestamp).toLocaleTimeString()}</span>
            </div>
            <p className="mt-2 text-sm text-ink/65">{item.message}</p>
          </div>
        ))}
      </div>
    </div>
  );
}
