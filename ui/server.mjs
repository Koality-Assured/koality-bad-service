// Local static server for the bundled UI plus a thin /api proxy to the Go
// API. Serves only three fixed asset paths; everything else under /api/* is
// proxied verbatim to the API service.

import http from "node:http";
import { readFile } from "node:fs/promises";
import path from "node:path";
import { fileURLToPath } from "node:url";

const PORT = Number(process.env.PORT || 3000);
const API_URL = new URL(process.env.API_URL || "http://127.0.0.1:8080");
const HERE = path.dirname(fileURLToPath(import.meta.url));

const STATIC_FILES = {
  "/": path.join(HERE, "public", "index.html"),
  "/styles.css": path.join(HERE, "public", "styles.css"),
  "/bundle.js": path.join(HERE, "dist", "bundle.js"),
};

const MIME = {
  ".html": "text/html; charset=utf-8",
  ".css": "text/css; charset=utf-8",
  ".js": "text/javascript; charset=utf-8",
};

function serveStatic(req, res) {
  const file = STATIC_FILES[req.url];
  if (!file) {
    res.writeHead(404);
    res.end("not found");
    return;
  }
  readFile(file)
    .then((data) => {
      res.writeHead(200, { "Content-Type": MIME[path.extname(file)] || "application/octet-stream" });
      res.end(data);
    })
    .catch(() => {
      res.writeHead(404);
      res.end("not found");
    });
}

function proxyToApi(req, res) {
  const headers = { ...req.headers };
  delete headers.host;
  const upstream = http.request(
    {
      hostname: API_URL.hostname,
      port: API_URL.port,
      method: req.method,
      path: req.url,
      headers,
    },
    (upstreamRes) => {
      res.writeHead(upstreamRes.statusCode, upstreamRes.headers);
      upstreamRes.pipe(res);
    },
  );
  upstream.on("error", () => {
    res.writeHead(502);
    res.end("api unavailable");
  });
  req.pipe(upstream);
}

const server = http.createServer((req, res) => {
  if (req.url.startsWith("/api/") || req.url === "/api") {
    proxyToApi(req, res);
  } else {
    serveStatic(req, res);
  }
});

server.listen(PORT, () => {
  console.log(`local UI listening on port ${PORT} (API: ${API_URL.origin})`);
});
