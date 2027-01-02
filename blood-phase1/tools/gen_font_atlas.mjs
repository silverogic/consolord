// Offline bitmap glyph atlas generator for Korean text in Blood.
// Renders every unique codepoint of the committed corpus (assets/korean_corpus.txt)
// with the game font (internal/gfx/assets/font.otf) via headless Chrome Canvas 2D,
// then writes committed atlases: assets/ko_atlas_16.png/json and ko_atlas_32.png/json.
//
// Provenance: output is committed; Blood build/runtime/tests only need the PNG+JSON.
// Re-running this generator is optional and requires Chrome + the original font.otf.
// Usage: node tools/gen_font_atlas.mjs [font.otf] [corpus.txt] [outDir]
import { readFileSync, writeFileSync } from 'node:fs';
import http from 'node:http';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { launchChrome } from './chrome_cdp.mjs';

const here = dirname(fileURLToPath(import.meta.url));
const fontPath = process.argv[2] || join(here, '..', '..', 'internal', 'gfx', 'assets', 'font.otf');
const corpusPath = process.argv[3] || join(here, '..', 'assets', 'korean_corpus.txt');
const outDir = process.argv[4] || join(here, '..', 'assets');
const SIZES = [16, 32];

const fontBytes = readFileSync(fontPath);
const corpus = readFileSync(corpusPath, 'utf8');
const cpSet = new Set();
for (const ch of corpus) {
  const cp = ch.codePointAt(0);
  if (cp === 10 || cp === 13 || cp === 9) continue;
  if (cp >= 32 && cp <= 126) cpSet.add(cp);
  else if (cp > 126) cpSet.add(cp);
}
// Ensure the replacement/fallback char and space are always present.
cpSet.add(32);
cpSet.add(63); // '?'
const chars = [...cpSet].sort((a, b) => a - b);

const pageHtml = `<!doctype html><meta charset="utf-8"><title>atlas</title>
<script>
window.__chars = ${JSON.stringify(chars)};
window.buildAtlas = async function(size) {
  const cps = window.__chars;
  const c = document.createElement('canvas');
  const ctx = c.getContext('2d');
  ctx.font = size + 'px GameFont';
  ctx.textBaseline = 'alphabetic';
  let maxAdv = 1, maxAsc = 1, maxDesc = 1;
  for (const cp of cps) {
    const ch = String.fromCodePoint(cp);
    const m = ctx.measureText(ch);
    if (m.width > maxAdv) maxAdv = m.width;
    if (m.actualBoundingBoxAscent > maxAsc) maxAsc = m.actualBoundingBoxAscent;
    if (m.actualBoundingBoxDescent > maxDesc) maxDesc = m.actualBoundingBoxDescent;
  }
  const cellW = Math.ceil(maxAdv) + 2;
  const baseline = Math.ceil(maxAsc) + 1;
  const cellH = baseline + Math.ceil(maxDesc) + 1;
  const maxW = 1024;
  const cols = Math.max(1, Math.floor(maxW / cellW));
  const rows = Math.ceil(cps.length / cols);
  const atlasW = cols * cellW;
  const atlasH = rows * cellH;
  c.width = atlasW;
  c.height = atlasH;
  const ctx2 = c.getContext('2d');
  ctx2.font = size + 'px GameFont';
  ctx2.textBaseline = 'alphabetic';
  ctx2.fillStyle = '#ffffff';
  ctx2.clearRect(0, 0, atlasW, atlasH);
  const glyphs = [];
  for (let i = 0; i < cps.length; i++) {
    const cp = cps[i];
    const ch = String.fromCodePoint(cp);
    const x = (i % cols) * cellW;
    const y = Math.floor(i / cols) * cellH;
    ctx2.fillText(ch, x + 1, y + baseline);
    const adv = Math.ceil(ctx2.measureText(ch).width);
    glyphs.push({ c: cp, x, y, w: cellW, h: cellH, adv });
  }
  const pngBase64 = c.toDataURL('image/png').split(',')[1];
  return {
    pngBase64,
    metrics: {
      font: 'font.otf',
      size,
      glyphCount: cps.length,
      cellW,
      cellH,
      baseline,
      lineHeight: Math.ceil(size * 1.4),
      atlasW,
      atlasH,
      glyphs,
    },
  };
};
</script>`;

const server = http.createServer((req, res) => {
  const url = new URL(req.url, 'http://127.0.0.1');
  if (url.pathname === '/') {
    res.writeHead(200, { 'content-type': 'text/html; charset=utf-8' });
    res.end(pageHtml);
  } else if (url.pathname === '/font.otf') {
    res.writeHead(200, { 'content-type': 'font/otf' });
    res.end(fontBytes);
  } else if (url.pathname === '/chars.json') {
    res.writeHead(200, { 'content-type': 'application/json' });
    res.end(JSON.stringify(chars));
  } else {
    res.writeHead(404); res.end();
  }
});
await new Promise((resolve) => server.listen(0, '127.0.0.1', resolve));
const port = server.address().port;
const chrome = await launchChrome({ port: 9361, extraArgs: ['--window-size=1200,900'] });
try {
  const url = `http://127.0.0.1:${port}/`;
  const loaded = chrome.waitEvent('Page.loadEventFired');
  await chrome.send('Page.enable');
  await chrome.send('Runtime.enable');
  await chrome.send('Page.navigate', { url });
  await loaded;
  await chrome.evaluate(`(async () => {
    const f = new FontFace('GameFont', 'url(/font.otf)');
    await f.load();
    document.fonts.add(f);
    await document.fonts.ready;
    window.__fontReady = true;
    return true;
  })()`);
  for (const size of SIZES) {
    const t0 = Date.now();
    const raw = await chrome.evaluate(`(async () => JSON.stringify(await window.buildAtlas(${size})))()`);
    const data = JSON.parse(raw);
    const png = Buffer.from(data.pngBase64, 'base64');
    const pngPath = join(outDir, `ko_atlas_${size}.png`);
    const jsonPath = join(outDir, `ko_atlas_${size}.json`);
    writeFileSync(pngPath, png);
    writeFileSync(jsonPath, JSON.stringify(data.metrics) + '\n', 'utf8');
    console.log(`size ${size}: ${data.metrics.glyphCount} glyphs, ${data.metrics.atlasW}x${data.metrics.atlasH}, png ${png.length} B, json ${JSON.stringify(data.metrics).length} B (${Date.now() - t0} ms)`);
  }
  console.log(`corpus unique chars: ${chars.length}`);
} finally {
  await chrome.close();
  server.close();
}
