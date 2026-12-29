import { describe, expect, it } from "vitest";
import { parseStats, reportDownloadUrl, statusLabel } from "../src/logic";

describe("statusLabel", () => {
  it("labels the three known statuses", () => {
    expect(statusLabel("queued")).toBe("Queued for the practice worker");
    expect(statusLabel("running")).toBe("Analyzing the practice document");
    expect(statusLabel("done")).toBe("Analysis complete");
  });

  it("passes unknown statuses through", () => {
    expect(statusLabel("mystery")).toBe("mystery");
  });
});

describe("parseStats", () => {
  it("parses a JSON string payload", () => {
    expect(parseStats('{"word_count": 12}')).toEqual({ word_count: 12 });
  });

  it("passes through an object payload", () => {
    expect(parseStats({ word_count: 12 })).toEqual({ word_count: 12 });
  });

  it("returns null for empty and malformed payloads", () => {
    expect(parseStats(null)).toBeNull();
    expect(parseStats("")).toBeNull();
    expect(parseStats("not json")).toBeNull();
  });
});

describe("reportDownloadUrl", () => {
  it("encodes the report file name and carries the link token", () => {
    expect(reportDownloadUrl("report-3.txt")).toBe(
      "/api/reports/download?name=report-3.txt&token=localbench-dev-token-001",
    );
  });
});
