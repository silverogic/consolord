#!/usr/bin/env node
// Zero-dependency static server for the Blood phase-0 spike demo.
// Usage: node serve.mjs [--port 8765] [--root .]
// Serves web/index.html, web/host.js, dist/blood_phase0.wasm and assets/*.png.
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
const root = path.resolve(arg('--root', here));

const MIME = {
  '.html': 'text/html; charset=utf-8',
  '.js': 'text/javascript; charset=utf-8',
  '.mjs': 'text/javascript; charset=utf-8',
  '.wasm': 'application/wasm',
  '.png': 'image/png',
  '.json': 'application/json; charset=utf-8',
  '.css': 'text/css; charset=utf-8',
};

// Map URL path -> file on disk. A built proof/web directory is self-contained
// (wasm + assets beside index.html); the source tree keeps wasm in dist/.
function resolve(urlPath) {
  const clean = decodeURIComponent(urlPath.split('?')[0]);
  if (clean === '/' || clean === '/index.html') {
    const selfContained = path.join(root, 'index.html');
    if (fs.existsSync(selfContained)) return selfContained;
    return path.join(root, 'web', 'index.html');
  }
  if (clean === '/host.js') {
    const selfContained = path.join(root, 'host.js');
    if (fs.existsSync(selfContained)) return selfContained;
    return path.join(root, 'web', 'host.js');
  }
  if (clean === '/blood_phase0.wasm') {
    const beside = path.join(root, 'blood_phase0.wasm');
    if (fs.existsSync(beside)) return beside;
    return path.join(root, 'dist', 'blood_phase0.wasm');
  }
  if (clean.startsWith('/assets/')) {
    const name = path.basename(clean);
    return path.join(root, 'assets', name);
  }
  return null;
}

const server = http.createServer((req, res) => {
  let file;
  try {
    file = resolve(req.url || '/');
  } catch {
    file = null;
  }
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
  console.log(`Blood phase 0 demo: http://127.0.0.1:${port}/  (root: ${root})`);
});
