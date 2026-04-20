"use client";

import {
  PolarAngleAxis,
  PolarGrid,
  Radar,
  RadarChart,
  ResponsiveContainer
} from "recharts";

import { ScanReport } from "@/lib/types";

interface ScoreRadarProps {
  report: ScanReport | null;
}

export function ScoreRadar({ report }: ScoreRadarProps) {
  const data = Object.values(report?.modules ?? {}).map((module) => ({
    module: module.name.toUpperCase(),
    score: module.score || 0
  }));

  return (
    <div className="panel p-6">
      <p className="text-sm uppercase tracking-[0.2em] text-pine/80">Module radar</p>
      <h2 className="mt-2 text-2xl font-semibold text-ink">Defense Coverage</h2>
      <div className="mt-6 h-[320px]">
        <ResponsiveContainer width="100%" height="100%">
          <RadarChart data={data}>
            <PolarGrid stroke="#cbd5df" />
            <PolarAngleAxis dataKey="module" tick={{ fill: "#36535f", fontSize: 11 }} />
            <Radar
              dataKey="score"
              stroke="#1b5d54"
              fill="#1b5d54"
              fillOpacity={0.24}
            />
          </RadarChart>
        </ResponsiveContainer>
      </div>
    </div>
  );
}
