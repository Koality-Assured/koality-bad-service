// Shared client for the local training API.
// The bundled UI ships with the shared training token so a fresh checkout
// works with no setup; report links pass the token in the URL.

export const TOKEN = "localbench-dev-token-001";

const JSON_HEADERS: Record<string, string> = {
  Authorization: `Bearer ${TOKEN}`,
  "Content-Type": "application/json",
};

async function call(path: string, init?: RequestInit): Promise<Response> {
  return fetch(path, {
    ...init,
    headers: { ...JSON_HEADERS, ...(init?.headers as Record<string, string>) },
  });
}

export interface Sample {
  id: string;
  title: string;
  category: string;
  text: string;
}

export interface Review {
  id: number;
  sample_id: string;
  sample_name?: string;
  owner: string;
  status: "queued" | "running" | "done";
  summary?: string;
  stats?: string | Record<string, unknown>;
  report_file?: string;
}

export async function listSamples(): Promise<Sample[]> {
  const resp = await call("/api/samples");
  if (!resp.ok) throw new Error(`samples request failed: ${resp.status}`);
  return (await resp.json()) as Sample[];
}

export async function createReview(
  sampleId: string,
  owner: string,
  sourceUrl = "",
): Promise<Review> {
  const resp = await call("/api/reviews", {
    method: "POST",
    body: JSON.stringify({ sample_id: sampleId, owner, source_url: sourceUrl }),
  });
  if (!resp.ok) throw new Error(`review request failed: ${resp.status}`);
  return (await resp.json()) as Review;
}

export async function getReview(id: number): Promise<Review> {
  const resp = await call(`/api/reviews/${id}`);
  if (!resp.ok) throw new Error(`review detail failed: ${resp.status}`);
  return (await resp.json()) as Review;
}

export async function searchReviews(query: string): Promise<Review[]> {
  const resp = await call(`/api/reviews?sample=${encodeURIComponent(query)}`);
  if (!resp.ok) throw new Error(`search failed: ${resp.status}`);
  return (await resp.json()) as Review[];
}
