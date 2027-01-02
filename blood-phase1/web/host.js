// Browser host for Blood Phase 1A probe:
//  - loads Blood WASM (no imports), decodes Korean PNG glyph atlases inside Blood,
//    blits the 1600x900 RGBA framebuffer to Canvas 2D
//  - asks Blood to synthesize 22050 Hz stereo PCM for tavern BGM + SFX, builds
//    WebAudio AudioBuffers from wasm memory, plays looping BGM with mute toggle
const SCREEN_W = 1600;
const SCREEN_H = 900;
const SCREEN_BYTES = SCREEN_W * SCREEN_H * 4;
const ATLASES = [
  { slot: 0, png: 'assets/ko_atlas_16.png', json: 'assets/ko_atlas_16.json', size: 16 },
  { slot: 1, png: 'assets/ko_atlas_32.png', json: 'assets/ko_atlas_32.json', size: 32 },
];
const AUDIO_TRACKS = [
  { id: 0, name: 'tavern_bgm', loop: true },
  { id: 1, name: 'sfx_click', loop: false },
  { id: 2, name: 'sfx_coin', loop: false },
  { id: 3, name: 'sfx_attack', loop: false },
  { id: 4, name: 'sfx_skill', loop: false },
  { id: 5, name: 'sfx_hit', loop: false },
  { id: 6, name: 'sfx_door', loop: false },
  { id: 7, name: 'sfx_victory', loop: false },
];

const statusEl = document.getElementById('status');
const textTable = document.getElementById('textTable');
const audioTable = document.getElementById('audioTable');
const muteBtn = document.getElementById('muteBtn');
const canvas = document.getElementById('game');

const metrics = {
  bloodVersion: '0.0.30',
  wasmBytes: 0,
  startup: {},
  atlases: {},
  text: { tick: null, bench: null },
  audio: {
    tracks: {},
    playback: null,
    loopProbe: null,
    mute: null,
  },
};
window.__phase1Metrics = metrics;

function stats(values) {
  if (!values.length) return null;
  const sorted = [...values].sort((a, b) => a - b);
  const sum = values.reduce((a, b) => a + b, 0);
  const at = (p) => sorted[Math.min(sorted.length - 1, Math.floor((sorted.length - 1) * p))];
  return {
    n: values.length,
    avg: sum / values.length,
    median: at(0.5),
    p95: at(0.95),
    max: sorted[sorted.length - 1],
    min: sorted[0],
  };
}

let ex = null;
let handle = 0n;
let fbPtr = 0;
let ctx2d = null;
let imageData = null;
let imageDataBuffer = null;
const rng = { tickMs: [], blitMs: [], frameMs: [], frames: 0, bench: null };
const audio = {
  ctx: null,
  gain: null,
  buffers: {},
  pcm: {},
  source: null,
  current: null,
  muted: false,
  toggleCount: 0,
  lastToggleMs: 0,
  lastError: null,
};

function refreshImageData() {
  if (imageDataBuffer === ex.memory.buffer && imageData) return;
  imageDataBuffer = ex.memory.buffer;
  imageData = new ImageData(new Uint8ClampedArray(ex.memory.buffer, fbPtr, SCREEN_BYTES), SCREEN_W, SCREEN_H);
}

function wasmCall(fn, ...args) {
  const r = fn(...args);
  return typeof r === 'bigint' ? Number(r) : r;
}

function loadBytesIntoWasm(bytes) {
  const ptr = ex.blood_alloc(bytes.length, 16) >>> 0;
  if (!ptr) throw new Error('blood_alloc failed');
  new Uint8Array(ex.memory.buffer, ptr, bytes.length).set(bytes);
  return ptr;
}

async function loadAtlas(slot, pngPath, jsonPath, size) {
  const tFetch0 = performance.now();
  const [pngRes, jsonRes] = await Promise.all([fetch(pngPath), fetch(jsonPath)]);
  if (!pngRes.ok || !jsonRes.ok) throw new Error(`atlas fetch failed ${pngPath}`);
  const png = new Uint8Array(await pngRes.arrayBuffer());
  const jsonBytes = new Uint8Array(await jsonRes.arrayBuffer());
  const fetchMs = performance.now() - tFetch0;
  const parsed = JSON.parse(new TextDecoder().decode(jsonBytes));
  const pPtr = loadBytesIntoWasm(png);
  const jPtr = loadBytesIntoWasm(jsonBytes);
  const t0 = performance.now();
  const count = ex.bp1_load_atlas(handle, slot >>> 0, pPtr, png.length >>> 0, jPtr, jsonBytes.length >>> 0) >>> 0;
  const ms = performance.now() - t0;
  ex.blood_free(pPtr, png.length);
  ex.blood_free(jPtr, jsonBytes.length);
  if (!count) throw new Error(`Blood atlas decode/parse failed for ${pngPath}`);
  return {
    slot,
    size,
    pngPath,
    pngBytes: png.length,
    jsonBytes: jsonBytes.length,
    atlasW: parsed.atlasW,
    atlasH: parsed.atlasH,
    cellW: parsed.cellW,
    cellH: parsed.cellH,
    lineHeight: parsed.lineHeight,
    glyphCount: count,
    expectedGlyphs: parsed.glyphCount,
    fetchMs,
    decodeParseMs: ms,
  };
}

function pcmStats(int16) {
  let peak = 0;
  let sumSq = 0;
  for (let i = 0; i < int16.length; i++) {
    const v = int16[i];
    const a = v < 0 ? -v : v;
    if (a > peak) peak = a;
    sumSq += v * v;
  }
  return {
    peak,
    rms: Math.sqrt(sumSq / Math.max(1, int16.length)),
  };
}

function synthAllAudio() {
  const out = {};
  for (const tr of AUDIO_TRACKS) {
    const frames = wasmCall(ex.bp1_audio_frames, tr.id);
    const bytes = frames * 4;
    const ptr = ex.blood_alloc(bytes, 16) >>> 0;
    if (!ptr) throw new Error('blood_alloc failed for audio');
    const t0 = performance.now();
    const written = ex.bp1_audio_synth(ptr, bytes >>> 0, tr.id) >>> 0;
    const ms = performance.now() - t0;
    const copy = new Uint8Array(ex.memory.buffer, ptr, bytes).slice();
    ex.blood_free(ptr, bytes);
    if (written !== frames) throw new Error(`audio synth failed for ${tr.name}`);
    const int16 = new Int16Array(copy.buffer, copy.byteOffset, frames * 2).slice();
    const st = pcmStats(int16);
    audio.pcm[tr.id] = { int16, frames };
    out[tr.name] = {
      trackId: tr.id,
      frames,
      seconds: frames / 22050,
      pcmBytes: bytes,
      peak: st.peak,
      rms: Number(st.rms.toFixed(1)),
      synthMs: ms,
    };
  }
  return out;
}

function ensureAudioContext() {
  if (audio.ctx) return audio.ctx;
  const AC = window.AudioContext || window.webkitAudioContext;
  if (!AC) throw new Error('WebAudio not available');
  audio.ctx = new AC({ sampleRate: 48000, latencyHint: 'interactive' });
  audio.gain = audio.ctx.createGain();
  audio.gain.gain.value = audio.muted ? 0 : 1;
  audio.gain.connect(audio.ctx.destination);
  return audio.ctx;
}

function buildAudioBuffers() {
  const ctx = ensureAudioContext();
  for (const tr of AUDIO_TRACKS) {
    if (audio.buffers[tr.id]) continue;
    const info = audio.pcm[tr.id];
    const t0 = performance.now();
    const buf = ctx.createBuffer(2, info.frames, 22050);
    const L = new Float32Array(info.frames);
    const R = new Float32Array(info.frames);
    for (let i = 0; i < info.frames; i++) {
      L[i] = info.int16[i * 2] / 32768;
      R[i] = info.int16[i * 2 + 1] / 32768;
    }
    buf.copyToChannel(L, 0);
    buf.copyToChannel(R, 1);
    audio.buffers[tr.id] = buf;
    metrics.audio.tracks[tr.name].audioBufferMs = performance.now() - t0;
    metrics.audio.tracks[tr.name].durationSec = buf.duration;
    metrics.audio.tracks[tr.name].contextSampleRate = ctx.sampleRate;
  }
}

function startBgm() {
  const ctx = ensureAudioContext();
  if (audio.source) {
    try { audio.source.stop(); } catch {}
    try { audio.source.disconnect(); } catch {}
    audio.source = null;
  }
  const src = ctx.createBufferSource();
  src.buffer = audio.buffers[0];
  src.loop = true;
  src.connect(audio.gain);
  audio.source = src;
  audio.current = 'tavern_bgm';
  if (ctx.state === 'suspended') ctx.resume();
  src.start();
  return src;
}

function stopBgm() {
  if (audio.source) {
    try { audio.source.stop(); } catch {}
    try { audio.source.disconnect(); } catch {}
    audio.source = null;
  }
  audio.current = null;
}

function playSfx(trackId) {
  const ctx = ensureAudioContext();
  if (ctx.state === 'suspended') ctx.resume();
  const src = ctx.createBufferSource();
  src.buffer = audio.buffers[trackId];
  src.connect(audio.gain);
  src.start();
  return src;
}

function setMuted(m) {
  audio.muted = !!m;
  if (audio.gain) audio.gain.gain.value = audio.muted ? 0 : 1;
  if (muteBtn) muteBtn.textContent = audio.muted ? '음소거: 켜짐 (M)' : '음소거: 꺼짐 (M)';
  metrics.audio.mute = {
    muted: audio.muted,
    gainValue: audio.gain ? audio.gain.gain.value : null,
    toggleCount: audio.toggleCount,
    lastToggleMs: audio.lastToggleMs,
  };
}

function toggleMute() {
  const t0 = performance.now();
  setMuted(!audio.muted);
  audio.toggleCount += 1;
  audio.lastToggleMs = performance.now() - t0;
  metrics.audio.mute = {
    muted: audio.muted,
    gainValue: audio.gain ? audio.gain.gain.value : null,
    toggleCount: audio.toggleCount,
    lastToggleMs: audio.lastToggleMs,
  };
  return audio.muted;
}

function renderOverlay() {
  const tick = rng.tickMs.length ? stats(rng.tickMs.slice(-120)) : null;
  if (statusEl) {
    statusEl.textContent = `frames=${rng.frames} tick=${tick ? tick.median.toFixed(2) : '?'}ms f16=${metrics.atlases['16'] ? metrics.atlases['16'].glyphCount : '?'} glyphs audio=${audio.ctx ? audio.ctx.state : 'off'}${audio.muted ? ' (muted)' : ''}`;
  }
}

function updateTables() {
  if (textTable) {
    const rows = [];
    for (const k of ['16', '32']) {
      const a = metrics.atlases[k];
      if (!a) continue;
      rows.push(`<tr><th>${k}px 아틀라스</th><td class="num">${a.glyphCount} 글리프 · ${a.atlasW}×${a.atlasH}px · PNG ${a.pngBytes} B · JSON ${a.jsonBytes} B</td></tr>`);
      rows.push(`<tr><th>${k}px 디코드+파싱</th><td class="num">${a.decodeParseMs.toFixed(2)} ms</td></tr>`);
    }
    if (rng.bench) {
      rows.push(`<tr><th>텍스트 드로우(전체 씬)</th><td class="num">${rng.bench.perSceneMs.toFixed(3)} ms / ${rng.bench.repeats}회</td></tr>`);
    }
    if (rng.tickMs.length) {
      const t = stats(rng.tickMs.slice(-120));
      rows.push(`<tr><th>bp1_tick 전체 씬</th><td class="num">avg ${t.avg.toFixed(2)} · med ${t.median.toFixed(2)} · p95 ${t.p95.toFixed(2)} ms</td></tr>`);
    }
    textTable.innerHTML = rows.join('');
  }
  if (audioTable) {
    const rows = [];
    const t0 = metrics.audio.tracks.tavern_bgm;
    if (t0) rows.push(`<tr><th>BGM 합성 (Blood)</th><td class="num">${t0.frames} frames (${t0.seconds.toFixed(2)}s) · ${t0.synthMs.toFixed(2)} ms</td></tr>`);
    rows.push(`<tr><th>AudioContext</th><td class="num">${audio.ctx ? `${audio.ctx.state} · ${audio.ctx.sampleRate} Hz` : '미생성'}</td></tr>`);
    if (metrics.audio.playback) {
      const p = metrics.audio.playback;
      const sig = p.firstBgmSignalMs !== undefined ? p.firstBgmSignalMs : p.sfxFirstSignalMs;
      rows.push(`<tr><th>재생 시작 지연</th><td class="num">start() ${(p.sfxStartCallMs ?? 0).toFixed(3)} ms · 첫 신호 ${sig !== null && sig !== undefined ? sig.toFixed(1) : '?'} ms</td></tr>`);
    }
    if (metrics.audio.loopProbe) {
      const l = metrics.audio.loopProbe;
      rows.push(`<tr><th>루프 연속성</th><td class="num">관측 ${l.observedSec.toFixed(2)}s · ${l.loopCrossings}회 경계 통과 · 캡처비 ${l.captureRatio.toFixed(3)} · 최대 무음 ${l.maxZeroRunMs.toFixed(2)} ms</td></tr>`);
    }
    if (metrics.audio.mute) {
      const m = metrics.audio.mute;
      const mt = m.lastToggleMs !== undefined ? m.lastToggleMs : (m.toggleOnMs ?? 0);
      rows.push(`<tr><th>음소거 토글</th><td class="num">${m.muted ? '켜짐' : '꺼짐'} · gain ${m.gainValue} · ${mt.toFixed(3)} ms</td></tr>`);
    }
    audioTable.innerHTML = rows.join('');
  }
}

function benchText(repeats = 20) {
  if (!ex || !fbPtr) return null;
  const t0 = performance.now();
  const glyphs = ex.bp1_bench_text(handle, fbPtr, SCREEN_BYTES >>> 0, repeats >>> 0) >>> 0;
  const ms = performance.now() - t0;
  const perScene = ms / repeats;
  rng.bench = {
    repeats,
    totalMs: ms,
    perSceneMs: perScene,
    loadedGlyphs: glyphs,
    note: 'draw_all_text benchmark: panel/hero shapes + all Korean glyph blits (no full-screen clear); loadedGlyphs = 16px+32px atlas entries',
  };
  metrics.text.bench = rng.bench;
  return rng.bench;
}

let lastFramePerf = 0;
function frame(now) {
  const t0 = performance.now();
  const tickMs = ex.bp1_tick(handle, fbPtr, SCREEN_BYTES >>> 0, (now & 0xffffffff) >>> 0) >>> 0;
  const t1 = performance.now();
  refreshImageData();
  ctx2d.putImageData(imageData, 0, 0);
  const t2 = performance.now();
  rng.frames += 1;
  rng.tickMs.push(t1 - t0);
  rng.blitMs.push(t2 - t1);
  if (lastFramePerf) rng.frameMs.push(now - lastFramePerf);
  lastFramePerf = now;
  if (rng.tickMs.length > 600) rng.tickMs.shift();
  if (rng.blitMs.length > 600) rng.blitMs.shift();
  if (rng.frameMs.length > 600) rng.frameMs.shift();
  if (rng.frames % 20 === 0) {
    renderOverlay();
    updateTables();
  }
  if (rng.frames === 8) {
    window.__phase1Ready = true;
  }
  requestAnimationFrame(frame);
}

async function runLoopProbe(seconds) {
  const ctx = ensureAudioContext();
  if (ctx.state === 'suspended') await ctx.resume();
  stopBgm();
  setMuted(false);
  const buf = audio.buffers[0];
  const src = ctx.createBufferSource();
  src.buffer = buf;
  src.loop = true;
  const sp = ctx.createScriptProcessor(2048, 2, 2);
  const callbacks = [];
  let totalFrames = 0;
  let maxZeroRun = 0;
  let curZeroRun = 0;
  let peak = 0;
  let firstSignalPerf = null;
  sp.onaudioprocess = (ev) => {
    const perf = performance.now();
    const ctxTime = ctx.currentTime;
    const L = ev.inputBuffer.getChannelData(0);
    let sumSq = 0;
    let maxAbs = 0;
    for (let i = 0; i < L.length; i++) {
      const v = L[i];
      const a = v < 0 ? -v : v;
      if (a > maxAbs) maxAbs = a;
      if (a > peak) peak = a;
      sumSq += v * v;
      if (a < 1e-6) {
        curZeroRun += 1;
        if (curZeroRun > maxZeroRun) maxZeroRun = curZeroRun;
      } else {
        curZeroRun = 0;
        if (firstSignalPerf === null) firstSignalPerf = perf;
      }
    }
    totalFrames += L.length;
    callbacks.push({ ctxTime, perf, rms: Math.sqrt(sumSq / L.length), maxAbs });
  };
  src.connect(audio.gain);
  audio.gain.connect(sp);
  sp.connect(ctx.destination);
  const t0 = performance.now();
  const startCtx = ctx.currentTime;
  src.start();
  const startCallMs = performance.now() - t0;
  await new Promise((r) => setTimeout(r, Math.round(seconds * 1000)));
  const endCtx = ctx.currentTime;
  const endPerf = performance.now();
  try { src.stop(); } catch {}
  try { src.disconnect(); } catch {}
  try { audio.gain.disconnect(sp); } catch {}
  try { sp.disconnect(); } catch {}
  audio.gain.connect(ctx.destination);
  const observedSec = endCtx - startCtx;
  const duration = buf.duration;
  const loopCrossings = Math.floor(observedSec / duration);
  const boundaryTimes = [];
  for (let k = 1; k <= loopCrossings; k++) boundaryTimes.push(startCtx + duration * k);
  const boundaryCb = callbacks.filter((c) => boundaryTimes.some((bt) => Math.abs(c.ctxTime - bt) <= 0.08));
  const minBoundaryRms = boundaryCb.length ? Math.min(...boundaryCb.map((c) => c.rms)) : null;
  const perCbGaps = [];
  for (let i = 1; i < callbacks.length; i++) perCbGaps.push(callbacks[i].perf - callbacks[i - 1].perf);
  const cbStats = stats(perCbGaps);
  const res = {
    requestedSeconds: seconds,
    observedSec,
    wallSec: (endPerf - t0) / 1000,
    bufferDurationSec: duration,
    loopCrossings,
    loopCrossed: loopCrossings >= 1,
    startCallMs,
    firstCallbackMs: callbacks.length ? callbacks[0].perf - t0 : null,
    firstSignalMs: firstSignalPerf !== null ? firstSignalPerf - t0 : null,
    callbacks: callbacks.length,
    totalContextFrames: totalFrames,
    contextSampleRate: ctx.sampleRate,
    expectedContextFrames: observedSec * ctx.sampleRate,
    captureRatio: totalFrames / Math.max(1, observedSec * ctx.sampleRate),
    maxCallbackGapMs: cbStats ? cbStats.max : null,
    callbackIntervalP95Ms: cbStats ? cbStats.p95 : null,
    callbackIntervalAvgMs: cbStats ? cbStats.avg : null,
    peak,
    maxZeroRunMs: (maxZeroRun / ctx.sampleRate) * 1000,
    boundaryCallbacks: boundaryCb.length,
    minBoundaryRms: minBoundaryRms,
    ctxBaseLatency: typeof ctx.baseLatency === 'number' ? ctx.baseLatency : null,
    ctxOutputLatency: typeof ctx.outputLatency === 'number' ? ctx.outputLatency : null,
    ctxState: ctx.state,
    loopMode: 'AudioBufferSourceNode.loop=true (sample-exact whole-buffer loop)',
    note: 'boundary RMS measured from ScriptProcessor output at each buffer.duration crossing; captureRatio compares frames received to AudioContext clamp time',
  };
  metrics.audio.loopProbe = res;
  return res;
}

async function runAudioProbe(seconds = 9.0) {
  const ctx = ensureAudioContext();
  if (ctx.state === 'suspended') await ctx.resume();
  // 1) SFX latency (click, non-loop)
  const sfx = ctx.createBufferSource();
  sfx.buffer = audio.buffers[1];
  const sp = ctx.createScriptProcessor(512, 2, 2);
  let sfxFirst = null;
  let sfxFirstNonZero = null;
  sp.onaudioprocess = (ev) => {
    const p = performance.now();
    if (sfxFirst === null) sfxFirst = p;
    const L = ev.inputBuffer.getChannelData(0);
    for (let i = 0; i < L.length; i++) {
      if (Math.abs(L[i]) > 1e-5) { if (sfxFirstNonZero === null) sfxFirstNonZero = p; break; }
    }
  };
  sfx.connect(audio.gain);
  audio.gain.connect(sp);
  sp.connect(ctx.destination);
  const tSfx = performance.now();
  sfx.start();
  const sfxStartCallMs = performance.now() - tSfx;
  await new Promise((r) => setTimeout(r, 400));
  try { sfx.stop(); sfx.disconnect(); } catch {}
  try { audio.gain.disconnect(sp); sp.disconnect(); } catch {}
  audio.gain.connect(ctx.destination);
  metrics.audio.playback = {
    sfxTrack: 'sfx_click',
    sfxStartCallMs,
    sfxFirstCallbackMs: sfxFirst !== null ? sfxFirst - tSfx : null,
    sfxFirstSignalMs: sfxFirstNonZero !== null ? sfxFirstNonZero - tSfx : null,
    contextState: ctx.state,
    contextSampleRate: ctx.sampleRate,
    baseLatency: typeof ctx.baseLatency === 'number' ? ctx.baseLatency : null,
    outputLatency: typeof ctx.outputLatency === 'number' ? ctx.outputLatency : null,
    note: 'ScriptProcessor callback timing includes one 512-frame block (10.7 ms at 48 kHz)',
  };
  // 2) loop continuity
  const loop = await runLoopProbe(seconds);
  // 3) mute toggle timing (affects gain node used by BGM source)
  const m0 = audio.muted;
  const tt0 = performance.now();
  toggleMute();
  const offMs = performance.now() - tt0;
  const tt1 = performance.now();
  toggleMute();
  const onMs = performance.now() - tt1;
  const muteRes = {
    startedMuted: m0,
    toggleOffMs: offMs,
    toggleOnMs: onMs,
    lastToggleMs: onMs,
    muted: audio.muted,
    finalMuted: audio.muted,
    gainValue: audio.gain.gain.value,
    toggleCount: audio.toggleCount,
  };
  metrics.audio.mute = muteRes;
  metrics.audio.playback.firstBgmSignalMs = loop.firstSignalMs;
  updateTables();
  return { playback: metrics.audio.playback, loopProbe: loop, mute: muteRes };
}

async function collectMetrics() {
  // wait until at least 40 frames have rendered
  const deadline = performance.now() + 15000;
  while (rng.frames < 40 && performance.now() < deadline) {
    await new Promise((r) => requestAnimationFrame(r));
  }
  // text draw benchmark: 3 batches of 20 scene draws, take best median
  const batches = [];
  for (let i = 0; i < 3; i++) batches.push(benchText(20));
  batches.sort((a, b) => a.perSceneMs - b.perSceneMs);
  const bench = batches[1];
  metrics.text.bench = bench;
  const tickStats = stats(rng.tickMs.slice(-300));
  const blitStats = stats(rng.blitMs.slice(-300));
  const frameStats = stats(rng.frameMs.slice(-300));
  metrics.text.tick = tickStats;
  metrics.text.blit = blitStats;
  metrics.text.rafInterval = frameStats;
  metrics.text.framesRendered = rng.frames;
  metrics.text.screen = { w: SCREEN_W, h: SCREEN_H, bytes: SCREEN_BYTES };
  metrics.text.note = 'tick includes full 1600x900 scene clear + all shapes + all Korean text draws';
  updateTables();
  return metrics;
}

async function boot() {
  const tNav = performance.now();
  const wasmRes = await fetch('blood_phase1.wasm');
  if (!wasmRes.ok) throw new Error(`wasm fetch failed: ${wasmRes.status}`);
  const wasmBuf = await wasmRes.arrayBuffer();
  metrics.wasmBytes = wasmBuf.byteLength;
  const { instance } = await WebAssembly.instantiate(wasmBuf, {});
  ex = instance.exports;
  if (ex.__wasm_call_ctors) ex.__wasm_call_ctors();
  handle = ex.bp1_new();
  if (handle === 0n) throw new Error('bp1_new failed');
  metrics.startup.moduleMs = performance.now() - tNav;

  const tAtlas = performance.now();
  const atlasResults = {};
  for (const a of ATLASES) {
    atlasResults[String(a.size)] = await loadAtlas(a.slot, a.png, a.json, a.size);
  }
  metrics.atlases = atlasResults;
  metrics.startup.atlasMs = performance.now() - tAtlas;

  const tAudio = performance.now();
  metrics.audio.tracks = synthAllAudio();
  metrics.startup.audioSynthMs = performance.now() - tAudio;
  ensureAudioContext();
  const tBuf = performance.now();
  buildAudioBuffers();
  metrics.startup.audioBufferMs = performance.now() - tBuf;

  fbPtr = ex.blood_alloc(SCREEN_BYTES, 16) >>> 0;
  if (!fbPtr) throw new Error('blood_alloc failed for framebuffer');
  ctx2d = canvas.getContext('2d', { alpha: false });
  refreshImageData();
  metrics.startup.totalMs = performance.now() - tNav;

  // initial draw + first frame benchmark
  ex.bp1_tick(handle, fbPtr, SCREEN_BYTES >>> 0, 0);
  refreshImageData();
  ctx2d.putImageData(imageData, 0, 0);
  metrics.startup.firstFrameMs = performance.now() - tNav;

  window.__phase1 = {
    metrics,
    collectMetrics,
    runAudioProbe,
    benchText,
    toggleMute,
    setMuted,
    startBgm,
    stopBgm,
    playSfx,
    get audio() { return audio; },
    get rng() { return rng; },
  };
  window.__toggleMute = toggleMute;
  window.__startAudio = startBgm;
  window.__collectMetrics = collectMetrics;
  window.__runAudioProbe = runAudioProbe;
  requestAnimationFrame(frame);
}

if (muteBtn) muteBtn.addEventListener('click', toggleMute);
const audioStartBtn = document.getElementById('audioStartBtn');
const audioStopBtn = document.getElementById('audioStopBtn');
const sfxBtn = document.getElementById('sfxBtn');
const benchBtn = document.getElementById('benchBtn');
if (audioStartBtn) audioStartBtn.addEventListener('click', () => { ensureAudioContext(); startBgm(); });
if (audioStopBtn) audioStopBtn.addEventListener('click', stopBgm);
if (sfxBtn) sfxBtn.addEventListener('click', () => { playSfx(1); });
if (benchBtn) benchBtn.addEventListener('click', () => { benchText(30); updateTables(); });
window.addEventListener('keydown', (ev) => {
  if (ev.code === 'KeyM') toggleMute();
});

boot().catch((err) => {
  metrics.error = String(err && err.stack || err);
  if (statusEl) statusEl.textContent = '오류: ' + String(err);
  console.error(err);
  window.__phase1Error = String(err && err.stack || err);
});
