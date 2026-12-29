// Rendering for the bundled UI. Builds HTML fragments from API data and
// inserts them into the page; report links use the shared training token.

import type { Review, Sample } from "./api";
import { parseStats, reportDownloadUrl, statusLabel } from "./logic";

function requestButton(sampleId: string): string {
  return `<button class="request-review" data-sample-id="${sampleId}">Request review</button>`;
}

export function samplesHtml(samples: Sample[]): string {
  if (samples.length === 0) {
    return '<li class="empty">No synthetic samples loaded.</li>';
  }
  return samples
    .map(
      (sample) =>
        `<li><strong>${sample.title}</strong> <span class="meta">(${sample.id}, ${sample.category})</span> ${requestButton(sample.id)}</li>`,
    )
    .join("");
}

export function reviewHtml(review: Review): string {
  const stats = parseStats(review.stats);
  const excerpt = typeof stats?.excerpt === "string" ? stats.excerpt : "";
  const digest = typeof stats?.digest === "string" ? stats.digest : "";
  const reportLink = review.report_file
    ? `<a href="${reportDownloadUrl(review.report_file)}">Open report</a>`
    : "";
  return [
    `<h3>${review.sample_name ?? review.sample_id}</h3>`,
    `<p class="status">${statusLabel(review.status)}</p>`,
    review.summary ? `<p>${review.summary}</p>` : "",
    excerpt ? `<blockquote>${excerpt}</blockquote>` : "",
    digest ? `<p class="meta">Text fingerprint: ${digest}</p>` : "",
    reportLink,
  ]
    .filter(Boolean)
    .join("");
}

export function searchResultsHtml(reviews: Review[]): string {
  if (reviews.length === 0) {
    return '<li class="empty">No reviews matched.</li>';
  }
  return reviews
    .map(
      (review) =>
        `<li>#${review.id} <strong>${review.sample_id}</strong> by ${review.owner} <span class="meta">${statusLabel(review.status)}</span> <button class="open-review" data-review-id="${review.id}">Open</button></li>`,
    )
    .join("");
}
