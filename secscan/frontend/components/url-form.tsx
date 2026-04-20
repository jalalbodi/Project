"use client";

import { useRouter } from "next/navigation";
import { FormEvent, startTransition, useState } from "react";

import { startScan } from "@/lib/api";

export function URLForm() {
  const router = useRouter();
  const [url, setURL] = useState("https://example.com");
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setLoading(true);
    setError(null);

    try {
      const response = await startScan(url);
      startTransition(() => {
        router.push(`/scan/${response.scan_id}`);
      });
    } catch (submissionError) {
      setError(
        submissionError instanceof Error
          ? submissionError.message
          : "The scan could not be started."
      );
      setLoading(false);
    }
  }

  return (
    <form onSubmit={handleSubmit} className="space-y-4">
      <label className="block">
        <span className="mb-2 block text-sm font-medium uppercase tracking-[0.2em] text-ink/55">
          Target URL
        </span>
        <input
          type="url"
          required
          value={url}
          onChange={(event) => setURL(event.target.value)}
          placeholder="https://target.example"
          className="w-full rounded-2xl border border-ink/10 bg-white/90 px-5 py-4 text-lg text-ink outline-none transition focus:border-pine focus:ring-4 focus:ring-pine/15"
        />
      </label>

      <div className="flex flex-col gap-3 sm:flex-row sm:items-center">
        <button
          type="submit"
          disabled={loading}
          className="inline-flex min-w-44 items-center justify-center rounded-full bg-ink px-6 py-3 text-sm font-semibold uppercase tracking-[0.2em] text-white transition hover:bg-pine disabled:cursor-not-allowed disabled:opacity-60"
        >
          {loading ? "Starting..." : "Launch Scan"}
        </button>
        <p className="text-sm text-ink/60">
          Private, loopback, and link-local targets are blocked before any outbound request.
        </p>
      </div>

      {error ? (
        <div className="rounded-2xl border border-ember/20 bg-ember/10 px-4 py-3 text-sm text-ember">
          {error}
        </div>
      ) : null}
    </form>
  );
}
