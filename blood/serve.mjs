#!/usr/bin/env node
// Zero-dependency static server for the Blood UI demo / proof site.
// Usage:
//   node blood/serve.mjs [--port 8765] [--root blood/web]
//   node blood/serve.mjs --root proof/blood-ui/web --port 8765
// Maps /blood_ui.wasm to <root>/blood_ui.wasm when present, else to the
// source-tree build output blood/dist/blood_ui.wasm.
import http from 'node:http';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const here = path.dirname(fileURLToPath(import.meta.url));
const args = process.argv.slice(2);
const arg = (name, fallback) => {
  const i = args.indexOf(name);
  return i >= 0 && args[i + 1] ? args[i + 1] : fallback;
};
const port = Number(arg('--port', process.env.PORT || 8765));
let root = path.resolve(arg('--root', path.join(here, 'web')));
const MIME = {
  '.html': 'text/html; charset=utf-8',
  '.js': 'text/javascript; charset=utf-8',
  '.mjs': 'text/javascript; charset=utf-8',
  '.wasm': 'application/wasm',
  '.png': 'image/png',
  '.json': 'application/json; charset=utf-8',
  '.css': 'text/css; charset=utf-8',
  '.wav': 'audio/wav',
  '.yaml': 'text/yaml; charset=utf-8',
  '.txt': 'text/plain; charset=utf-8',
};

function resolve(urlPath) {
  const clean = decodeURIComponent((urlPath || '/').split('?')[0]);
  if (clean === '/' || clean === '/index.html') {
    const p = path.join(root, 'index.html');
    if (fs.existsSync(p)) return p;
    return path.join(root, 'web', 'index.html');
  }
  if (clean === '/blood_ui.wasm') {
    const beside = path.join(root, 'blood_ui.wasm');
    if (fs.existsSync(beside)) return beside;
    const srcDist = path.join(here, 'dist', 'blood_ui.wasm');
    if (fs.existsSync(srcDist)) return srcDist;
    return path.join(root, 'dist', 'blood_ui.wasm');
  }
  // Prevent path traversal; map URL path under root.
  const rel = clean.replace(/^\/+/, '');
  const target = path.resolve(root, rel);
  if (!target.startsWith(root + path.sep) && target !== root) return null;
  if (fs.existsSync(target) && fs.statSync(target).isFile()) return target;
  // Self-contained proof dir may keep index/host directly in root.
  const alt = path.join(root, 'web', rel);
  if (alt.startsWith(root + path.sep) && fs.existsSync(alt) && fs.statSync(alt).isFile()) return alt;
  return null;
}

const server = http.createServer((req, res) => {
  let file;
  try { file = resolve(req.url || '/'); } catch { file = null; }
  if (!file || !fs.existsSync(file)) {
    res.writeHead(404, { 'content-type': 'text/plain; charset=utf-8' });
    res.end(`not found: ${req.url}\n`);
    return;
  }
  const ext = path.extname(file).toLowerCase();
  res.writeHead(200, {
    'content-type': MIME[ext] || 'application/octet-stream',
    'cache-control': 'no-store',
  });
  fs.createReadStream(file).pipe(res);
});

server.listen(port, '127.0.0.1', () => {
  console.log(`Blood UI demo: http://127.0.0.1:${port}/  (root: ${root})`);
});
