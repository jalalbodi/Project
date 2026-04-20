"use client";

import clsx from "clsx";
import Link from "next/link";
import { startTransition, useDeferredValue, useEffect, useState } from "react";

import { fetchScan, pdfURL, streamURL } from "@/lib/api";
import { ScanReport, ScanUpdate } from "@/lib/types";
import { LiveTimeline } from "@/components/live-timeline";
import { ModuleGrid } from "@/components/module-grid";
import { ScoreRadar } from "@/components/score-radar";
import { ScoreSummary } from "@/components/score-summary";
import { VulnerabilityList } from "@/components/vulnerability-list";

interface ScanExperienceProps {
  scanId: string;
}

export function ScanExperience({ scanId }: ScanExperienceProps) {
  const [report, setReport] = useState<ScanReport | null>(null);
  const [timeline, setTimeline] = useState<ScanUpdate[]>([]);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);

  const deferredReport = useDeferredValue(report);

  useEffect(() => {
    let cancelled = false;

    async function syncReport() {
      try {
        const nextReport = await fetchScan(scanId);
        if (cancelled) {
          return;
        }

        startTransition(() => {
          setReport(nextReport);
        });
      } catch (fetchError) {
        if (!cancelled) {
          setError(fetchError instanceof Error ? fetchError.message : "Failed to load scan");
        }
      } finally {
        if (!cancelled) {
          setLoading(false);
        }
      }
    }

    async function handleUpdate(event: MessageEvent) {
      const update = JSON.parse(event.data) as ScanUpdate;
      if (cancelled) {
        return;
      }

      setTimeline((current) => [update, ...current].slice(0, 20));

      if (update.report) {
        startTransition(() => {
          setReport(update.report ?? null);
          setLoading(false);
        });
        return;
      }

      await syncReport();
    }

    void syncReport();

    const source = new EventSource(streamURL(scanId));
    const events = ["snapshot", "module_started", "module_completed", "completed"];
    const listeners = events.map((eventName) => {
      const listener = (event: Event) => {
        void handleUpdate(event as MessageEvent);
      };
      source.addEventListener(eventName, listener);
      return { eventName, listener };
    });

    source.onerror = () => {
      source.close();
    };

    return () => {
      cancelled = true;
      listeners.forEach(({ eventName, listener }) => {
        source.removeEventListener(eventName, listener);
      });
      source.close();
    };
  }, [scanId]);

  return (
    <main className="min-h-screen px-4 py-8 sm:px-6 lg:px-10">
      <div className="mx-auto flex max-w-7xl flex-col gap-6">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div>
            <p className="text-sm uppercase tracking-[0.2em] text-pine/80">Scan Session</p>
            <h1 className="mt-2 text-3xl font-bold tracking-tight text-ink sm:text-4xl">
              Report {scanId.slice(0, 8)}
            </h1>
          </div>
          <div className="flex gap-3">
            <Link
              href="/"
              className="inline-flex items-center rounded-full border border-ink/10 bg-white/70 px-5 py-3 text-sm font-semibold text-ink transition hover:border-pine hover:text-pine"
            >
              New Scan
            </Link>
            <a
              href={pdfURL(scanId)}
              className="inline-flex items-center rounded-full bg-ink px-5 py-3 text-sm font-semibold text-white transition hover:bg-pine"
            >
              Export PDF
            </a>
          </div>
        </div>

        {error ? (
          <div className="rounded-3xl border border-ember/25 bg-ember/10 px-5 py-4 text-sm text-ember">
            {error}
          </div>
        ) : null}

        <section className="grid gap-6 xl:grid-cols-[1.15fr_0.85fr]">
          <div className="space-y-6">
            <ScoreSummary report={deferredReport} loading={loading} />
            <div className="grid gap-6 lg:grid-cols-[1fr_1fr]">
              <ScoreRadar report={deferredReport} />
              <LiveTimeline timeline={timeline} loading={loading} />
            </div>
          </div>

          <div className="panel p-6">
            <div className="flex items-center justify-between">
              <div>
                <p className="text-sm uppercase tracking-[0.2em] text-pine/80">Scan Progress</p>
                <h2 className="mt-2 text-2xl font-semibold text-ink">Execution Status</h2>
              </div>
              <div
                className={clsx(
                  "badge",
                  report?.status === "completed"
                    ? "bg-pine/15 text-pine"
                    : report?.status === "failed"
                      ? "bg-ember/15 text-ember"
                      : "bg-gold/15 text-gold"
                )}
              >
                {report?.status ?? "loading"}
              </div>
            </div>

            <div className="mt-5 h-3 overflow-hidden rounded-full bg-ink/10">
              <div
                className="h-full rounded-full bg-gradient-to-r from-ember via-gold to-pine transition-[width] duration-500"
                style={{ width: `${report?.progress ?? 5}%` }}
              />
            </div>
            <p className="mt-3 text-sm text-ink/60">
              {report ? `${report.progress}% complete` : "Preparing scan..."}
            </p>
          </div>
        </section>

        <ModuleGrid report={deferredReport} />
        <VulnerabilityList report={deferredReport} />
      </div>
    </main>
  );
}
