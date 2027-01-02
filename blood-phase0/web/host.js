// Thin browser host for the Blood phase-0 wasm module.
// Blood owns all game state and renders RGBA pixels into a framebuffer allocated in
// wasm linear memory; this file only loads PNG bytes, forwards keys, blits the
// framebuffer to a 2D canvas, and measures real wall-clock timings.

const FB_W = 1120;
const FB_H = 448;
const FB_BYTES = FB_W * FB_H * 4;
const WARMUP_FRAMES = 30;
const BENCH_FRAMES = 600;
const ASSETS = [
  ['floor', 'tavern_floor.png'],
  ['wall', 'wall.png'],
  ['counter', 'tavern_counter_h.png'],
  ['table', 'tavern_table.png'],
  ['bed', 'tavern_bed.png'],
  ['keg', 'beer_keg.png'],
  ['hearth', 'tavern_hearth.png'],
];

const overlay = document.getElementById('overlay');
const benchTable = document.getElementById('benchTable');
const decodeTable = document.getElementById('decodeTable');
const benchBtn = document.getElementById('benchBtn');
const statusEl = document.getElementById('status');

const metrics = {
  bloodVersion: '0.0.30',
  wasmBytes: 0,
  startup: {},
  decode: {},
  bench: null,
  live: {},
};
window.__phase0Metrics = metrics;

function fmt(n, digits = 2) {
  return Number.isFinite(n) ? n.toFixed(digits) : '—';
}

function stats(values) {
  const sorted = [...values].sort((a, b) => a - b);
  const sum = values.reduce((a, b) => a + b, 0);
  const at = (p) => sorted[Math.min(sorted.length - 1, Math.floor((sorted.length - 1) * p))];
  return {
    n: values.length,
    avg: sum / values.length,
    median: at(0.5),
    p95: at(0.95),
    max: sorted[sorted.length - 1],
  };
}

async function boot() {
  const tNav = performance.now();
  const wasmRes = await fetch('blood_phase0.wasm');
  if (!wasmRes.ok) throw new Error(`wasm fetch failed: ${wasmRes.status}`);
  const wasmBytes = await wasmRes.arrayBuffer();
  metrics.wasmBytes = wasmBytes.byteLength;
  const { instance } = await WebAssembly.instantiate(wasmBytes, {});
  const ex = instance.exports;
  if (ex.__wasm_call_ctors) ex.__wasm_call_ctors();

  const handle = BigInt(ex.bp0_new());
  if (handle === 0n) throw new Error('bp0_new failed');
  const tAfterModule = performance.now();

  // Decode each PNG inside Blood WASM. JS only copies the compressed bytes into
  // wasm memory; image.decode_into produces RGBA8 that stays in Blood's State.
  for (const [slot, file] of ASSETS) {
    const buf = new Uint8Array(await (await fetch(`assets/${file}`)).arrayBuffer());
    const ptr = ex.blood_alloc(buf.length, 16) >>> 0;
    if (!ptr) throw new Error(`blood_alloc failed for ${file}`);
    new Uint8Array(ex.memory.buffer, ptr, buf.length).set(buf);
    const a = performance.now();
    const packed = ex.bp0_load_sprite(handle, ptr, buf.length) >>> 0;
    const b = performance.now();
    ex.blood_free(ptr, buf.length);
    if (!packed) throw new Error(`Blood PNG decode failed: ${file}`);
    metrics.decode[file] = {
      slot,
      w: packed >>> 16,
      h: packed & 0xffff,
      pngBytes: buf.length,
      rgbaBytes: (packed >>> 16) * (packed & 0xffff) * 4,
      ms: b - a,
    };
  }

  const fbPtr = ex.blood_alloc(FB_BYTES, 16) >>> 0;
  if (!fbPtr) throw new Error('blood_alloc failed for framebuffer');

  const canvas = document.getElementById('game');
  const ctx = canvas.getContext('2d', { alpha: false });
  const imageData = new ImageData(new Uint8ClampedArray(ex.memory.buffer, fbPtr, FB_BYTES), FB_W, FB_H);

  let keys = 0;
  const KEY_BITS = {
    KeyW: 1, ArrowUp: 1,
    KeyS: 2, ArrowDown: 2,
    KeyA: 4, ArrowLeft: 4,
    KeyD: 8, ArrowRight: 8,
  };
  window.addEventListener('keydown', (ev) => {
    if (ev.code === 'KeyR') {
      ex.bp0_reset(handle);
      return;
    }
    const bit = KEY_BITS[ev.code];
    if (bit) {
      keys |= bit;
      ev.preventDefault();
    }
  });
  window.addEventListener('keyup', (ev) => {
    const bit = KEY_BITS[ev.code];
    if (bit) {
      keys &= ~bit;
      ev.preventDefault();
    }
  });
  window.addEventListener('blur', () => { keys = 0; });

  const tAfterAssets = performance.now();
  metrics.startup = {
    moduleFetchInstantiateMs: tAfterModule - tNav,
    assetsFetchDecodeMs: tAfterAssets - tAfterModule,
    timeToFirstFrameMs: 0,
  };

  let last = performance.now();
  let firstFrame = true;
  let liveFrames = 0;
  let liveStart = last;
  let liveTickSum = 0;
  let bench = null;

  function startBench() {
    bench = {
      warmupLeft: WARMUP_FRAMES,
      left: BENCH_FRAMES,
      frameMs: [],
      tickMs: [],
      blitMs: [],
      totalMs: [],
      startedAt: 0,
    };
    statusEl.textContent = `측정 준비 중 (워밍업 ${WARMUP_FRAMES} + 본측정 ${BENCH_FRAMES}프레임)…`;
  }

  function finishBench(now) {
    const b = bench;
    bench = null;
    const elapsed = now - b.startedAt;
    const frame = stats(b.frameMs);
    const tick = stats(b.tickMs);
    const blit = stats(b.blitMs);
    const total = stats(b.totalMs);
    metrics.bench = {
      frames: b.frameMs.length,
      elapsedMs: elapsed,
      rafFps: (b.frameMs.length * 1000) / elapsed,
      frameMs: frame,
      tickMs: tick,
      blitMs: blit,
      totalMs: total,
    };
    renderBenchTable();
    statusEl.textContent = `완료: ${b.frameMs.length}프레임, 평균 ${fmt(frame.avg)}ms (${fmt(metrics.bench.rafFps, 1)} fps)`;
  }

  function renderBenchTable() {
    const b = metrics.bench;
    if (!b) {
      benchTable.innerHTML = '<tr><td>측정 중…</td></tr>';
      return;
    }
    const rows = [
      ['frames', `${b.frames}`, ''],
      ['elapsed', `${fmt(b.elapsedMs, 1)} ms`, ''],
      ['rAF FPS', fmt(b.rafFps, 2), `${fmt(1000 / b.rafFps)} ms/frame`],
      ['frame interval', `avg ${fmt(b.frameMs.avg)} · med ${fmt(b.frameMs.median)} ms`, `p95 ${fmt(b.frameMs.p95)} · max ${fmt(b.frameMs.max)}`],
      ['Blood tick (logic+render)', `avg ${fmt(b.tickMs.avg)} · med ${fmt(b.tickMs.median)} ms`, `p95 ${fmt(b.tickMs.p95)} · max ${fmt(b.tickMs.max)}`],
      ['JS blit (putImageData)', `avg ${fmt(b.blitMs.avg)} · med ${fmt(b.blitMs.median)} ms`, `p95 ${fmt(b.blitMs.p95)} · max ${fmt(b.blitMs.max)}`],
      ['tick + blit', `avg ${fmt(b.totalMs.avg)} ms`, `p95 ${fmt(b.totalMs.p95)}`],
    ];
    benchTable.innerHTML = rows.map(([k, a, c]) =>
      `<tr><th>${k}</th><td class="num">${a}</td><td class="num">${c}</td></tr>`).join('');
  }

  function renderDecodeTable() {
    const rows = [];
    for (const [file, d] of Object.entries(metrics.decode)) {
      rows.push(`<tr><th>${file}</th><td class="num">${d.w}×${d.h}</td><td class="num">${d.pngBytes} B PNG</td><td class="num">${fmt(d.ms, 3)} ms</td></tr>`);
    }
    const s = metrics.startup;
    rows.push(`<tr><th>module fetch + instantiate</th><td class="num" colspan="3">${fmt(s.moduleFetchInstantiateMs, 1)} ms</td></tr>`);
    rows.push(`<tr><th>7 PNG fetch + Blood decode</th><td class="num" colspan="3">${fmt(s.assetsFetchDecodeMs, 1)} ms</td></tr>`);
    rows.push(`<tr><th>time to first frame</th><td class="num" colspan="3">${fmt(s.timeToFirstFrameMs, 1)} ms (navigation → first blit)</td></tr>`);
    rows.push(`<tr><th>wasm module</th><td class="num" colspan="3">${metrics.wasmBytes.toLocaleString()} bytes · Blood ${metrics.bloodVersion}</td></tr>`);
    decodeTable.innerHTML = rows.join('');
  }

  function frame(now) {
    const dt = Math.min(50, Math.max(0, now - last));
    last = now;

    const t0 = performance.now();
    const packed = ex.bp0_tick(handle, fbPtr, FB_BYTES, keys, dt) >>> 0;
    const t1 = performance.now();
    ctx.putImageData(imageData, 0, 0);
    const t2 = performance.now();

    if (firstFrame) {
      firstFrame = false;
      metrics.startup.timeToFirstFrameMs = t2 - tNav;
      renderDecodeTable();
      startBench();
    }

    liveFrames++;
    liveTickSum += t1 - t0;
    if (now - liveStart >= 500) {
      const fps = (liveFrames * 1000) / (now - liveStart);
      metrics.live = { fps, tickMs: liveTickSum / liveFrames, pos: [packed >>> 16, (packed >>> 8) & 0xff], facing: packed & 0xff };
      liveFrames = 0;
      liveTickSum = 0;
      liveStart = now;
    }
    const px = packed >>> 16;
    const py = (packed >>> 8) & 0xff;
    const facing = ['↑', '↓', '←', '→', '·'][packed & 0xff] ?? '?';
    overlay.innerHTML = `<b>FPS</b> ${fmt(metrics.live.fps ?? 0, 1)}  <b>tick</b> ${fmt(metrics.live.tickMs ?? 0)} ms\n<b>player</b> (${px}, ${py}) ${facing}  <b>steps</b> ${ex.bp0_steps(handle)}`;

    if (bench) {
      if (bench.warmupLeft > 0) {
        bench.warmupLeft--;
        if (bench.warmupLeft === 0) {
          bench.startedAt = now;
          bench.prevFrame = now;
        }
      } else {
        bench.frameMs.push(now - bench.prevFrame);
        bench.prevFrame = now;
        bench.tickMs.push(t1 - t0);
        bench.blitMs.push(t2 - t1);
        bench.totalMs.push(t2 - t0);
        bench.left--;
        if (bench.left <= 0) finishBench(now);
      }
    }
    requestAnimationFrame(frame);
  }

  benchBtn.addEventListener('click', () => startBench());
  requestAnimationFrame(frame);
}

boot().catch((err) => {
  console.error(err);
  overlay.textContent = `ERROR: ${err.message}`;
  statusEl.textContent = err.message;
});
