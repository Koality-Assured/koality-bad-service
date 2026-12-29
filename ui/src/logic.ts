// Pure presentation helpers for the bundled UI.

export const TOKEN_FOR_LINKS = "localbench-dev-token-001";

export function statusLabel(status: string): string {
  switch (status) {
    case "queued":
      return "Queued for the practice worker";
    case "running":
      return "Analyzing the practice document";
    case "done":
      return "Analysis complete";
    default:
      return status;
  }
}

export function parseStats(raw: unknown): Record<string, unknown> | null {
  if (raw == null) return null;
  if (typeof raw === "object") return raw as Record<string, unknown>;
  if (typeof raw === "string" && raw.length > 0) {
    try {
      const parsed: unknown = JSON.parse(raw);
      return typeof parsed === "object" && parsed !== null
        ? (parsed as Record<string, unknown>)
        : null;
    } catch {
      return null;
    }
  }
  return null;
}

// Report links are plain <a href> anchors, so the shared training token is
// passed as a query parameter for them.
export function reportDownloadUrl(reportFile: string): string {
  const name = encodeURIComponent(reportFile);
  return `/api/reports/download?name=${name}&token=${TOKEN_FOR_LINKS}`;
}
