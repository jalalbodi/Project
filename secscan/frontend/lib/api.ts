import { ScanReport, StartScanResponse } from "@/lib/types";

export const API_BASE_URL =
  process.env.NEXT_PUBLIC_API_BASE_URL || "http://localhost:8080";

export async function startScan(url: string): Promise<StartScanResponse> {
  const response = await fetch(`${API_BASE_URL}/api/scan`, {
    method: "POST",
    headers: {
      "Content-Type": "application/json"
    },
    body: JSON.stringify({ url })
  });

  if (!response.ok) {
    const payload = await response.json().catch(() => ({ error: "Failed to start scan" }));
    throw new Error(payload.error || "Failed to start scan");
  }

  return response.json();
}

export async function fetchScan(id: string): Promise<ScanReport> {
  const response = await fetch(`${API_BASE_URL}/api/scan/${id}`, {
    cache: "no-store"
  });

  if (!response.ok) {
    const payload = await response.json().catch(() => ({ error: "Failed to fetch scan" }));
    throw new Error(payload.error || "Failed to fetch scan");
  }

  return response.json();
}

export function streamURL(id: string): string {
  return `${API_BASE_URL}/api/scan/${id}/stream`;
}

export function pdfURL(id: string): string {
  return `${API_BASE_URL}/api/scan/${id}/report.pdf`;
}
