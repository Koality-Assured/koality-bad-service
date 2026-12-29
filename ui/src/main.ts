// Entry point for the bundled local UI. Wires the sample catalog, review
// requests, polling, and the search box to the local API through the proxy.

import { createReview, getReview, listSamples, searchReviews } from "./api";
import type { Review } from "./api";
import { reviewHtml, samplesHtml, searchResultsHtml } from "./render";

const OWNER_KEY = "localbench-owner";

function el<T extends HTMLElement>(id: string): T {
  const node = document.getElementById(id);
  if (!node) throw new Error(`missing #${id}`);
  return node as T;
}

function ownerName(): string {
  const input = el<HTMLInputElement>("owner");
  const saved = localStorage.getItem(OWNER_KEY) ?? "";
  input.value = saved;
  input.addEventListener("change", () => localStorage.setItem(OWNER_KEY, input.value));
  return saved || "trainee";
}

async function openReview(id: number): Promise<void> {
  const detail = el<HTMLDivElement>("review-detail");
  const review = await getReview(id);
  detail.innerHTML = reviewHtml(review);
}

async function requestReview(sampleId: string, owner: string): Promise<void> {
  const detail = el<HTMLDivElement>("review-detail");
  const review = await createReview(sampleId, owner);
  detail.innerHTML = `<p class="status">Review #${review.id} queued...</p>`;

  for (let attempt = 0; attempt < 120; attempt++) {
    const current: Review = await getReview(review.id);
    if (current.status === "done") {
      detail.innerHTML = reviewHtml(current);
      return;
    }
    await new Promise((resolve) => setTimeout(resolve, 1000));
  }
  detail.innerHTML = '<p class="status">Still running after 2 minutes; refresh later.</p>';
}

export async function start(): Promise<void> {
  const owner = ownerName();
  const sampleList = el<HTMLUListElement>("sample-list");
  const samples = await listSamples();
  sampleList.innerHTML = samplesHtml(samples);

  sampleList.addEventListener("click", (event) => {
    const target = event.target as HTMLElement;
    const sampleId = target.dataset?.sampleId;
    if (sampleId) {
      void requestReview(sampleId, owner);
    }
  });

  el<HTMLButtonElement>("search-btn").addEventListener("click", () => {
    void (async () => {
      const query = el<HTMLInputElement>("query").value.trim();
      const results = await searchReviews(query);
      el<HTMLUListElement>("search-results").innerHTML = searchResultsHtml(results);
    })();
  });

  el<HTMLUListElement>("search-results").addEventListener("click", (event) => {
    const target = event.target as HTMLElement;
    const reviewId = target.dataset?.reviewId;
    if (reviewId) {
      void openReview(Number(reviewId));
    }
  });
}

if (typeof document !== "undefined") {
  void start();
}
