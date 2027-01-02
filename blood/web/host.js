// Consolord Blood UI host: loads the freestanding wasm32 UI module, atlas PNGs,
// optional portrait/monster images and pre-baked WAV audio; forwards keyboard
// input; drains audio commands to WebAudio; blits the 1280x720 RGBA framebuffer.
// Demo query params: ?screen=creation|explore|combat|inventory|tavern|market|chapel|board|pause
//                     ?lang=ko|en  ?embed=1  ?norender=0

const FB_W = 1280;
const FB_H = 720;
const FB_BYTES = FB_W * FB_H * 4;
const SCREENS = [
  ['creation', 0], ['explore', 1], ['combat', 2], ['inventory', 3], ['tavern', 4],
  ['market', 5], ['chapel', 6], ['board', 7], ['pause', 8], ['dialogue', 9],
];
const SCREEN_NAMES = Object.fromEntries(SCREENS.map(([n, i]) => [i, n]));
const FACE_FILES = [
  ['atlas_16.png', 0], ['atlas_22.png', 1], ['atlas_30.png', 2],
];
const IMAGES = [
  ['slime.png', 0], ['wolf.png', 1], ['npc_innkeeper.png', 2], ['npc_bishop.png', 3],
  ['npc_merchant.png', 4], ['npc_guildmaster.png', 5], ['tavern_interior.png', 6],
];
const BGM_TRACKS = ['town', 'eisenberg', 'bruges', 'winchester', 'tavern', 'chapel', 'wilds', 'combat', 'select'];
const BGM_VOLUMES = [0.28, 0.27, 0.27, 0.26, 0.28, 0.26, 0.26, 0.30, 0.26];
const SFX_NAMES = [
  'step_stone_l', 'step_stone_r', 'step_grass_l', 'step_grass_r',
  'click', 'coin', 'eat', 'attack', 'skill', 'hit', 'victory', 'door',
];

const params = new URLSearchParams(location.search);
const startScreenName = (params.get('screen') || 'creation').toLowerCase();
const startScreenId = (() => {
  const hit = SCREENS.find(([n]) => n === startScreenName);
  if (hit) return hit[1];
  if (startScreenName === 'title') return 0;
  return 0;
})();
const startLangParam = params.get('lang');
const freshMode = params.get('fresh') === '1';
const STORAGE_KEYS = { save: 'consolord.save.v1', options: 'consolord.options.v1' };
let storedOptions = null;
let storedSaveText = null;
try {
  if (!freshMode) {
    storedOptions = JSON.parse(localStorage.getItem(STORAGE_KEYS.options) || 'null');
    storedSaveText = localStorage.getItem(STORAGE_KEYS.save);
  }
} catch (e) { storedOptions = null; storedSaveText = null; }
const startLangKo = ((startLangParam || (storedOptions && storedOptions.lang) || 'en').toLowerCase().startsWith('ko'));
const embedMode = params.get('embed') === '1';

if (embedMode) document.documentElement.classList.add('embed');

const canvas = document.getElementById('game');
canvas.width = FB_W;
canvas.height = FB_H;
const ctx = canvas.getContext('2d', { alpha: false });
const ui = {
  status: document.getElementById('status'),
  screenButtons: document.getElementById('screenButtons'),
  langBtn: document.getElementById('langBtn'),
  soundBtn: document.getElementById('soundBtn'),
  metrics: document.getElementById('metrics'),
  audioLog: document.getElementById('audioLog'),
  audioState: document.getElementById('audioState'),
  stage: document.getElementById('stage'),
  resumeBtn: document.getElementById('resumeBtn'),
};

const bootT = performance.now();
const metrics = {
  ready: false,
  wasmBytes: 0,
  screen: startScreenName,
  lang: startLangKo ? 'ko' : 'en',
  screenName: SCREEN_NAMES[startScreenId],
  startup: {},
  atlas: { faces: [], totalPngBytes: 0, totalDecodeMs: 0 },
  images: [],
  tick: { frames: 0, avgMs: 0, p95Ms: 0, maxMs: 0 },
  render: {},
  input: { keydowns: 0, lastCode: null, textInputs: 0 },
  audio: {
    available: false, contextState: null, currentTrack: null, muted: false,
    mixer: { master: 100, bgm: 100, sfx: 100 },
    files: [], events: [], rmsLog: [],
  },
  persistence: {
    storage: true, optionsRestored: false, saveImported: false,
    savePersisted: false, saveBytes: 0, saveUpdatedAt: null,
  },
  fonts: { loadedFaces: 0, missingGlyphs: null },
};
window.__bloodMetrics = metrics;

function fmt(n, d = 2) { return Number.isFinite(n) ? n.toFixed(d) : '?'; }
function nowMs() { return performance.now() - bootT; }
function logAudio(type, data) {
  const rec = Object.assign({ t: +nowMs().toFixed(1), type }, data || {});
  metrics.audio.events.push(rec);
  if (metrics.audio.events.length > 400) metrics.audio.events.shift();
  if (ui.audioLog) {
    const lines = metrics.audio.events.slice(-9).map((e) => JSON.stringify(e));
    ui.audioLog.textContent = lines.join('\n');
  }
}

// ------------------------------------------------------------ keyboard map
// matches blood/input.blood bit layout: word 0 = bits 0..31, word 1 = bits 32..63
const b = (n) => (1 << (n % 32)) >>> 0;
const KEYMAP = {
  ArrowUp: [0, b(0)], KeyW: [0, b(4)],
  ArrowDown: [0, b(1)], KeyS: [0, b(6)],
  ArrowLeft: [0, b(2)], KeyA: [0, b(5)],
  ArrowRight: [0, b(3)], KeyD: [0, b(7)],
  KeyE: [0, b(8)], Enter: [0, b(9)], Escape: [0, b(10)], Tab: [0, b(11)],
  Space: [0, b(12)], Backspace: [0, b(13)], F1: [0, b(14)], F2: [0, b(15)], F8: [0, b(16)],
  F5: [1, b(12)], F9: [1, b(13)], ShiftLeft: [1, b(14)], ShiftRight: [1, b(15)],
  Digit1: [0, b(17)], Digit2: [0, b(18)], Digit3: [0, b(19)], Digit4: [0, b(20)],
  Digit5: [0, b(21)], Digit6: [0, b(22)], Digit7: [0, b(23)], Digit8: [0, b(24)], Digit9: [0, b(25)],
  KeyI: [0, b(26)], KeyM: [0, b(27)], KeyT: [0, b(28)], KeyC: [0, b(29)], KeyB: [0, b(30)], KeyF: [0, b(31)],
  KeyQ: [1, b(0)], KeyU: [1, b(1)], KeyR: [1, b(2)], KeyN: [1, b(3)], KeyX: [1, b(4)], KeyH: [1, b(5)],
  KeyL: [1, b(6)], KeyP: [1, b(7)], KeyG: [1, b(8)], KeyJ: [1, b(9)], KeyK: [1, b(10)], KeyV: [1, b(11)],
};
const down = [0, 0];
const pressed = [0, 0];
let ex = null;
let handle = 0n;
let audioCtx = null;
let masterGain = null;
let analyser = null;
let bgmBuffer = {};
let sfxBuffer = {};
let currentBgmId = -1;
let currentBgmSource = null;
let currentBgmGain = null;
let currentBgmStart = 0;
let muted = !!(storedOptions && storedOptions.muted);
const mixer = {
  master: Number.isFinite(storedOptions && storedOptions.master) ? Math.max(0, Math.min(100, storedOptions.master)) : 100,
  bgm: Number.isFinite(storedOptions && storedOptions.bgm) ? Math.max(0, Math.min(100, storedOptions.bgm)) : 100,
  sfx: Number.isFinite(storedOptions && storedOptions.sfx) ? Math.max(0, Math.min(100, storedOptions.sfx)) : 100,
};
metrics.audio.muted = muted;
metrics.audio.mixer = { master: mixer.master, bgm: mixer.bgm, sfx: mixer.sfx };
let lastPersistedOptions = '';
let rmsTimer = null;

function currentOptions() {
  return { lang: metrics.lang, muted, master: mixer.master, bgm: mixer.bgm, sfx: mixer.sfx };
}

function persistOptions(force = false) {
  try {
    const opts = currentOptions();
    const enc = JSON.stringify(opts);
    if (!force && enc === lastPersistedOptions) return;
    lastPersistedOptions = enc;
    localStorage.setItem(STORAGE_KEYS.options, enc);
  } catch (e) { /* storage unavailable */ }
}

function queueKeyPress(code) {
  const m = KEYMAP[code];
  if (!m) return false;
  pressed[m[0]] = (pressed[m[0]] | m[1]) >>> 0;
  down[m[0]] = (down[m[0]] | m[1]) >>> 0;
  return true;
}

window.addEventListener('keydown', (ev) => {
  if (ev.ctrlKey || ev.metaKey || ev.altKey) return; // leave browser shortcuts (Ctrl+L etc.)
  const m = KEYMAP[ev.code];
  if (!m) {
    // Printable text (e.g. name field letters outside the mapped hotkeys).
    if (ex && handle && ev.key && ev.key.length === 1 && !ev.repeat) {
      const cp = ev.key.codePointAt(0);
      if (cp >= 32) {
        ex.bd_text_input(handle, cp);
        metrics.input.textInputs++;
      }
    }
    return;
  }
  ev.preventDefault();
  resumeAudio();
  if (!down[m[0]] || ev.repeat) { /* keep held */ }
  if (!ev.repeat) {
    pressed[m[0]] = (pressed[m[0]] | m[1]) >>> 0;
    metrics.input.keydowns++;
    metrics.input.lastCode = ev.code;
    if (ex && handle && ev.key && ev.key.length === 1) {
      const cp = ev.key.codePointAt(0);
      if (cp >= 32) {
        ex.bd_text_input(handle, cp);
        metrics.input.textInputs++;
      }
    }
  }
  down[m[0]] = (down[m[0]] | m[1]) >>> 0;
});
window.addEventListener('keyup', (ev) => {
  const m = KEYMAP[ev.code];
  if (!m) return;
  down[m[0]] = (down[m[0]] & ~m[1]) >>> 0;
  ev.preventDefault();
});
window.addEventListener('blur', () => { down[0] = 0; down[1] = 0; pressed[0] = 0; pressed[1] = 0; });

// ------------------------------------------------------------ audio host bridge
function setupAudio() {
  const AC = window.AudioContext || window.webkitAudioContext;
  if (!AC) return;
  try {
    audioCtx = new AC();
    masterGain = audioCtx.createGain();
    masterGain.gain.value = muted ? 0 : mixer.master / 100;
    analyser = audioCtx.createAnalyser();
    analyser.fftSize = 512;
    masterGain.connect(analyser);
    analyser.connect(audioCtx.destination);
    metrics.audio.available = true;
    metrics.audio.contextState = audioCtx.state;
    audioCtx.onstatechange = () => { metrics.audio.contextState = audioCtx.state; };
    if (rmsTimer) clearInterval(rmsTimer);
    rmsTimer = setInterval(sampleRms, 180);
  } catch (e) {
    logAudio('error', { message: String(e) });
  }
}

function resumeAudio() {
  if (audioCtx && audioCtx.state === 'suspended') {
    audioCtx.resume().then(() => { metrics.audio.contextState = audioCtx.state; }).catch(() => {});
  }
}

async function loadAudioBuffers() {
  if (!audioCtx) return;
  const jobs = [];
  for (let i = 0; i < BGM_TRACKS.length; i++) {
    const name = BGM_TRACKS[i];
    const url = `audio/bgm_${name}.wav`;
    jobs.push((async () => {
      try {
        const arr = await (await fetch(url)).arrayBuffer();
        const buf = await audioCtx.decodeAudioData(arr.slice(0));
        bgmBuffer[i] = buf;
        metrics.audio.files.push({ kind: 'bgm', id: i, name, url, bytes: arr.byteLength, duration: +buf.duration.toFixed(3), channels: buf.numberOfChannels, sampleRate: buf.sampleRate });
      } catch (e) {
        logAudio('error', { message: `decode ${url}: ${e}` });
      }
    })());
  }
  for (let i = 0; i < SFX_NAMES.length; i++) {
    const name = SFX_NAMES[i];
    const url = `audio/sfx_${name}.wav`;
    jobs.push((async () => {
      try {
        const arr = await (await fetch(url)).arrayBuffer();
        const buf = await audioCtx.decodeAudioData(arr.slice(0));
        sfxBuffer[i] = buf;
        metrics.audio.files.push({ kind: 'sfx', id: i, name, url, bytes: arr.byteLength, duration: +buf.duration.toFixed(3), channels: buf.numberOfChannels, sampleRate: buf.sampleRate });
      } catch (e) {
        logAudio('error', { message: `decode ${url}: ${e}` });
      }
    })());
  }
  await Promise.all(jobs);
}

function stopBgm(reason) {
  if (currentBgmSource) {
    try { currentBgmSource.stop(); } catch { /* already stopped */ }
    try { currentBgmSource.disconnect(); } catch { /* ignore */ }
    currentBgmSource = null;
    currentBgmGain = null;
    if (reason) logAudio('stop', { track: BGM_TRACKS[currentBgmId] ?? null, trackId: currentBgmId, reason });
  }
}

function startBgm(id, action) {
  if (id < 0 || id >= BGM_TRACKS.length) return;
  if (muted) {
    logAudio('bgm', { action: 'queued-muted', track: BGM_TRACKS[id], trackId: id, loop: true });
    return;
  }
  if (!audioCtx || !bgmBuffer[id]) {
    logAudio('bgm', { action: audioCtx ? 'buffer-missing' : 'no-audiocontext', track: BGM_TRACKS[id], trackId: id, loop: true });
    return;
  }
  stopBgm('switch');
  resumeAudio();
  const src = audioCtx.createBufferSource();
  src.buffer = bgmBuffer[id];
  src.loop = true;
  const g = audioCtx.createGain();
  const trackGain = BGM_VOLUMES[id] * (mixer.bgm / 100);
  g.gain.value = trackGain;
  src.connect(g);
  g.connect(masterGain);
  src.start(0);
  currentBgmSource = src;
  currentBgmGain = g;
  currentBgmStart = audioCtx.currentTime;
  metrics.audio.currentTrack = BGM_TRACKS[id];
  logAudio('bgm', {
    action, track: BGM_TRACKS[id], trackId: id, loop: true, volume: trackGain,
    mixer: { master: mixer.master, bgm: mixer.bgm, sfx: mixer.sfx },
    effectiveGain: trackGain * (muted ? 0 : mixer.master / 100),
    duration: +bgmBuffer[id].duration.toFixed(3), contextTime: +audioCtx.currentTime.toFixed(3),
    contextState: audioCtx.state,
  });
}

function playSfx(id) {
  if (id < 0 || id >= SFX_NAMES.length) return;
  if (muted) { logAudio('sfx', { action: 'skipped-muted', name: SFX_NAMES[id], id }); return; }
  if (!audioCtx || !sfxBuffer[id]) {
    logAudio('sfx', { action: audioCtx ? 'buffer-missing' : 'no-audiocontext', name: SFX_NAMES[id], id });
    return;
  }
  resumeAudio();
  const src = audioCtx.createBufferSource();
  src.buffer = sfxBuffer[id];
  const g = audioCtx.createGain();
  const gain = 0.45 * (mixer.sfx / 100);
  g.gain.value = gain;
  src.connect(g);
  g.connect(masterGain);
  src.start(0);
  logAudio('sfx', { action: 'play', name: SFX_NAMES[id], id, duration: +sfxBuffer[id].duration.toFixed(3), volume: gain });
}

function applyMixer() {
  metrics.audio.mixer = { master: mixer.master, bgm: mixer.bgm, sfx: mixer.sfx };
  if (masterGain) masterGain.gain.value = muted ? 0 : mixer.master / 100;
  if (currentBgmGain && currentBgmId >= 0) {
    currentBgmGain.gain.value = (BGM_VOLUMES[currentBgmId] || 0.28) * (mixer.bgm / 100);
  }
  logAudio('mixer', { master: mixer.master, bgm: mixer.bgm, sfx: mixer.sfx, muted });
  persistOptions();
  updateControlLabels();
}

function applyMute(val) {
  muted = !!val;
  metrics.audio.muted = muted;
  if (masterGain) masterGain.gain.value = muted ? 0 : mixer.master / 100;
  logAudio('mute', { muted, track: BGM_TRACKS[currentBgmId] ?? null });
  if (muted) {
    stopBgm('muted');
  } else if (currentBgmId >= 0 && !currentBgmSource) {
    startBgm(currentBgmId, 'unmute-resume');
  }
  persistOptions();
  updateControlLabels();
}

function drainAudio() {
  if (!ex || !handle) return;
  for (let i = 0; i < 64; i++) {
    const cmd = Number(ex.bd_audio_pop(handle));
    if (cmd < 0) break;
    const kind = (cmd >> 8) & 0xff;
    const id = cmd & 0xff;
    if (kind === 1) {
      currentBgmId = id;
      startBgm(id, 'play');
    } else if (kind === 2) {
      playSfx(id);
    } else if (kind === 3) {
      applyMute(id === 1);
    } else if (kind === 4) {
      mixer.bgm = id; applyMixer();
    } else if (kind === 5) {
      mixer.sfx = id; applyMixer();
    } else if (kind === 6) {
      mixer.master = id; applyMixer();
    }
  }
}

function sampleRms() {
  if (!analyser || !audioCtx) return;
  if (audioCtx.state !== 'running') { metrics.audio.contextState = audioCtx.state; return; }
  const buf = new Float32Array(analyser.fftSize);
  analyser.getFloatTimeDomainData(buf);
  let sum = 0;
  for (let i = 0; i < buf.length; i++) sum += buf[i] * buf[i];
  const rms = Math.sqrt(sum / buf.length);
  if (currentBgmSource) {
    const rec = {
      t: +nowMs().toFixed(0), track: BGM_TRACKS[currentBgmId], contextTime: +audioCtx.currentTime.toFixed(3),
      elapsed: +(audioCtx.currentTime - currentBgmStart).toFixed(3), rms: +rms.toFixed(5), muted,
    };
    metrics.audio.rmsLog.push(rec);
    if (metrics.audio.rmsLog.length > 60) metrics.audio.rmsLog.shift();
  }
}

// ------------------------------------------------------------ wasm helpers
async function fetchBytes(url) {
  const res = await fetch(url);
  if (!res.ok) throw new Error(`fetch ${url}: ${res.status}`);
  return new Uint8Array(await res.arrayBuffer());
}

function withWasmBytes(bytes, fn) {
  const ptr = ex.blood_alloc(bytes.length, 16) >>> 0;
  if (!ptr) throw new Error('blood_alloc failed');
  new Uint8Array(ex.memory.buffer, ptr, bytes.length).set(bytes);
  try { return fn(ptr, bytes.length); } finally { ex.blood_free(ptr, bytes.length); }
}

function readWasmSaveText() {
  if (!ex || !handle || !ex.bd_save_len || !ex.bd_save_read) return null;
  const len = ex.bd_save_len(handle) >>> 0;
  if (!len) return '';
  const ptr = ex.blood_alloc(len, 16) >>> 0;
  if (!ptr) return null;
  try {
    const got = ex.bd_save_read(handle, ptr, len) >>> 0;
    return new TextDecoder().decode(new Uint8Array(ex.memory.buffer, ptr, got).slice());
  } finally {
    ex.blood_free(ptr, len);
  }
}

let lastSavedText = storedSaveText || null;

function persistSaveIfChanged() {
  try {
    const txt = readWasmSaveText();
    if (txt === null) return;
    if (txt && txt !== lastSavedText) {
      lastSavedText = txt;
      localStorage.setItem(STORAGE_KEYS.save, txt);
      metrics.persistence.savePersisted = true;
      metrics.persistence.saveBytes = txt.length;
      metrics.persistence.saveUpdatedAt = Date.now();
    }
  } catch (e) {
    logAudio('error', { message: 'persist save: ' + e });
  }
}

function updateControlLabels() {
  const ko = metrics.lang === 'ko';
  if (ui.langBtn) ui.langBtn.textContent = ko ? 'Language: 한국어' : 'Language: English';
  if (ui.soundBtn) ui.soundBtn.textContent = muted ? (ko ? 'Sound: OFF (F8)' : 'Sound: OFF (F8)') : (ko ? 'Sound: ON (F8)' : 'Sound: ON (F8)');
  if (ui.audioState) {
    ui.audioState.textContent = `${metrics.audio.available ? 'WebAudio' : 'audio n/a'} | ctx=${metrics.audio.contextState ?? '?'} | track=${metrics.audio.currentTrack ?? '-'} | muted=${muted} | mix=${mixer.master}/${mixer.bgm}/${mixer.sfx}`;
  }
}

function buildScreenButtons() {
  if (!ui.screenButtons) return;
  ui.screenButtons.innerHTML = '';
  for (const [name, id] of SCREENS) {
    const btn = document.createElement('button');
    btn.type = 'button';
    btn.dataset.screenId = String(id);
    btn.textContent = name;
    btn.addEventListener('click', () => {
      resumeAudio();
      ex.bd_set_screen(handle, BigInt(id));
      metrics.screen = name;
      metrics.screenName = name;
      const u = new URL(location.href);
      u.searchParams.set('screen', name);
      history.replaceState(null, '', u);
      updateActiveButton(id);
    });
    ui.screenButtons.appendChild(btn);
  }
}

function updateActiveButton(screenId) {
  if (!ui.screenButtons) return;
  for (const btn of ui.screenButtons.querySelectorAll('button')) {
    btn.classList.toggle('active', Number(btn.dataset.screenId) === screenId);
  }
}

function fitCanvas() {
  if (!ui.stage) return;
  if (embedMode) {
    const sw = window.innerWidth, sh = window.innerHeight;
    const scale = Math.min(sw / FB_W, sh / FB_H);
    canvas.style.width = `${Math.floor(FB_W * scale)}px`;
    canvas.style.height = `${Math.floor(FB_H * scale)}px`;
    canvas.style.position = 'absolute';
    canvas.style.left = `${Math.floor((sw - FB_W * scale) / 2)}px`;
    canvas.style.top = `${Math.floor((sh - FB_H * scale) / 2)}px`;
  } else {
    canvas.style.width = '';
    canvas.style.height = '';
  }
}

async function boot() {
  fitCanvas();
  window.addEventListener('resize', fitCanvas);
  const t0 = performance.now();
  const wasmBytes = await fetchBytes('blood_ui.wasm');
  metrics.wasmBytes = wasmBytes.byteLength;
  const { instance } = await WebAssembly.instantiate(wasmBytes, {});
  ex = instance.exports;
  if (ex.__wasm_call_ctors) ex.__wasm_call_ctors();
  const tModule = performance.now();

  handle = BigInt(ex.bd_new(startLangKo ? 1 : 0));
  if (handle === 0n) throw new Error('bd_new failed (catalog/i18n load)');
  buildScreenButtons();

  // Restore persisted options (language/mute/mixer) from localStorage.
  if (ex.bd_set_volumes) ex.bd_set_volumes(handle, mixer.master >>> 0, mixer.bgm >>> 0, mixer.sfx >>> 0);
  if (muted && ex.bd_set_muted) ex.bd_set_muted(handle, 1);
  if (storedOptions) metrics.persistence.optionsRestored = true;
  lastPersistedOptions = JSON.stringify(currentOptions());
  // Restore persisted save JSON (F9 works in a brand-new browser session).
  if (storedSaveText && ex.bd_save_import) {
    try {
      const sbytes = new TextEncoder().encode(storedSaveText);
      const ok = withWasmBytes(sbytes, (ptr, len) => ex.bd_save_import(handle, ptr, len)) >>> 0;
      if (ok) {
        metrics.persistence.saveImported = true;
        metrics.persistence.saveBytes = sbytes.length;
        lastSavedText = storedSaveText;
      }
    } catch (e) {
      logAudio('error', { message: 'restore save: ' + e });
    }
  }

  // Font atlases: decode inside Blood via image.decode_into.
  for (const [file, idx] of FACE_FILES) {
    const bytes = await fetchBytes(`ui/${file}`);
    const a = performance.now();
    const ok = withWasmBytes(bytes, (ptr, len) => ex.bd_load_face(handle, idx, ptr, len)) >>> 0;
    const ms = performance.now() - a;
    if (!ok) throw new Error(`font atlas decode failed: ${file}`);
    metrics.atlas.faces.push({ file, idx, pngBytes: bytes.length, decodeMs: +ms.toFixed(3) });
    metrics.atlas.totalPngBytes += bytes.length;
    metrics.atlas.totalDecodeMs += ms;
  }
  metrics.fonts.loadedFaces = metrics.atlas.faces.length;
  const tAtlas = performance.now();

  // Portrait / enemy images (optional; UI falls back to procedural art on failure).
  for (const [file, slot] of IMAGES) {
    try {
      const bytes = await fetchBytes(`assets/${file}`);
      const a = performance.now();
      const ok = withWasmBytes(bytes, (ptr, len) => ex.bd_load_image(handle, slot, ptr, len)) >>> 0;
      metrics.images.push({ file, slot, bytes: bytes.length, ok: !!ok, decodeMs: +(performance.now() - a).toFixed(3) });
    } catch (e) {
      metrics.images.push({ file, slot, ok: false, error: String(e) });
    }
  }
  const tImages = performance.now();

  // Audio context + decode all WAVs (non-fatal if unavailable).
  setupAudio();
  const tAudio0 = performance.now();
  await loadAudioBuffers();
  metrics.startup.audioDecodeMs = +(performance.now() - tAudio0).toFixed(1);
  metrics.startup.audioFiles = metrics.audio.files.length;
  metrics.audio.files.sort((a, c) => a.kind === c.kind ? a.id - c.id : a.kind < c.kind ? -1 : 1);
  const tAudio = performance.now();

  // Set initial screen / lang via exports before allocating framebuffer.
  ex.bd_set_screen(handle, BigInt(startScreenId));
  if (startLangKo) ex.bd_set_lang(handle, 1);

  const fbPtr = ex.blood_alloc(FB_BYTES, 16) >>> 0;
  if (!fbPtr) throw new Error('blood_alloc framebuffer failed');
  let memBuf = ex.memory.buffer;
  let imageData = new ImageData(new Uint8ClampedArray(memBuf, fbPtr, FB_BYTES), FB_W, FB_H);

  metrics.startup = Object.assign({}, metrics.startup, {
    moduleFetchInstantiateMs: +(tModule - t0).toFixed(1),
    atlasFetchDecodeMs: +(tAtlas - tModule).toFixed(1),
    imagesFetchDecodeMs: +(tImages - tAtlas).toFixed(1),
    timeToFirstFrameMs: 0,
    totalBootMs: +(tAudio - t0).toFixed(1),
  });

  updateControlLabels();
  let last = performance.now();
  let frames = 0;
  let tickSamples = [];
  let lastStatus = -1;
  let lastUiUpdate = 0;
  let frozen = false;

  function frame(now) {
    const dt = Math.min(50, Math.max(0, now - last));
    last = now;
    if (frozen) { requestAnimationFrame(frame); return; }
    const tA = performance.now();
    const status = ex.bd_tick(handle, fbPtr, FB_BYTES, down[0] >>> 0, down[1] >>> 0, pressed[0] >>> 0, pressed[1] >>> 0, dt | 0) >>> 0;
    pressed[0] = 0; pressed[1] = 0;
    const tB = performance.now();
    drainAudio();
    if (frames % 6 === 0) persistSaveIfChanged();
    if (ex.memory.buffer !== memBuf) {
      memBuf = ex.memory.buffer;
      imageData = new ImageData(new Uint8ClampedArray(memBuf, fbPtr, FB_BYTES), FB_W, FB_H);
    }
    ctx.putImageData(imageData, 0, 0);
    const tC = performance.now();

    frames++;
    metrics.tick.frames = frames;
    tickSamples.push(tB - tA);
    if (tickSamples.length > 120) tickSamples.shift();
    const sorted = [...tickSamples].sort((x, y) => x - y);
    metrics.tick.avgMs = +(tickSamples.reduce((x, y) => x + y, 0) / tickSamples.length).toFixed(3);
    metrics.tick.p95Ms = +(sorted[Math.min(sorted.length - 1, Math.floor(sorted.length * 0.95))] || 0).toFixed(3);
    metrics.tick.maxMs = +(sorted[sorted.length - 1] || 0).toFixed(3);
    metrics.render = { lastTickMs: +(tB - tA).toFixed(3), lastPutImageMs: +(tC - tB).toFixed(3), fbBytes: FB_BYTES, width: FB_W, height: FB_H };

    if (frames === 1) {
      metrics.startup.timeToFirstFrameMs = +(tC - t0).toFixed(1);
      metrics.ready = true;
      document.body.dataset.ready = '1';
    }
    if (status !== lastStatus) {
      lastStatus = status;
      const sid = status & 0xff;
      const prevLang = metrics.lang;
      const prevMuted = metrics.muted;
      metrics.screen = SCREEN_NAMES[sid] || String(sid);
      metrics.screenId = sid;
      metrics.lang = (status & 256) ? 'ko' : 'en';
      metrics.muted = !!(status & 512);
      metrics.nameEdit = !!(status & 1024);
      if (metrics.lang !== prevLang || metrics.muted !== prevMuted) persistOptions();
      updateActiveButton(sid);
      updateControlLabels();
    }
    if (ui.status && now - lastUiUpdate > 250) {
      lastUiUpdate = now;
      const sid = metrics.screenId ?? startScreenId;
      ui.status.textContent = `screen=${metrics.screen} lang=${metrics.lang} tick=${fmt(metrics.tick.avgMs)}ms p95=${fmt(metrics.tick.p95Ms)}ms fps≈${fmt(1000 / Math.max(1, dt), 0)} audio=${metrics.audio.currentTrack ?? '-'}${muted ? ' (muted)' : ''}`;
      if (ui.metrics) {
        ui.metrics.textContent = JSON.stringify({
          wasmBytes: metrics.wasmBytes, atlas: metrics.atlas, images: metrics.images.length,
          tick: metrics.tick, render: metrics.render, audio: {
            available: metrics.audio.available, contextState: metrics.audio.contextState,
            currentTrack: metrics.audio.currentTrack, muted, decodedFiles: metrics.audio.files.length,
            rmsSamples: metrics.audio.rmsLog.length, lastRms: metrics.audio.rmsLog[metrics.audio.rmsLog.length - 1] || null,
          },
        }, null, 1);
      }
    }
    requestAnimationFrame(frame);
  }
  requestAnimationFrame(frame);

  if (ui.langBtn) {
    ui.langBtn.addEventListener('click', () => {
      resumeAudio();
      const ko = ex.bd_toggle_lang(handle) >>> 0;
      metrics.lang = ko ? 'ko' : 'en';
      updateControlLabels();
    });
  }
  if (ui.soundBtn) {
    ui.soundBtn.addEventListener('click', () => {
      resumeAudio();
      ex.bd_toggle_mute(handle);
    });
  }
  if (ui.resumeBtn) ui.resumeBtn.addEventListener('click', resumeAudio);
  canvas.addEventListener('pointerdown', () => { resumeAudio(); canvas.focus(); });
  canvas.tabIndex = 0;

  // Expose hooks for proof scripts / integration.
  window.__blood = {
    exports: ex,
    handle,
    metrics,
    fbPtr,
    get audio() { return { context: audioCtx, masterGain, analyser, currentBgmSource, get currentBgmId() { return currentBgmId; }, get bgmGain() { return currentBgmGain ? currentBgmGain.gain.value : null; } }; },
    playBgm(id) { ex.bd_set_screen(handle, BigInt(0)); },
    trigger(code) {
      if (!KEYMAP[code]) return false;
      const m = KEYMAP[code];
      down[m[0]] = (down[m[0]] | m[1]) >>> 0;
      pressed[m[0]] = (pressed[m[0]] | m[1]) >>> 0;
      return true;
    },
    release(code) {
      const m = KEYMAP[code];
      if (m) down[m[0]] = (down[m[0]] & ~m[1]) >>> 0;
    },
    setScreen(name) {
      const hit = SCREENS.find(([n]) => n === name);
      if (hit) ex.bd_set_screen(handle, BigInt(hit[1]));
    },
    state(field) {
      return ex.bd_state_int ? Number(ex.bd_state_int(handle, field >>> 0)) : 0;
    },
    // Deterministic proof hooks: freeze the rAF loop and advance exact ticks.
    freeze(v) { frozen = !!v; return frozen; },
    step(n = 1, dtMs = 16) {
      let st = 0;
      for (let i = 0; i < n; i++) {
        st = ex.bd_tick(handle, fbPtr, FB_BYTES, down[0] >>> 0, down[1] >>> 0, pressed[0] >>> 0, pressed[1] >>> 0, dtMs) >>> 0;
        pressed[0] = 0; pressed[1] = 0;
      }
      drainAudio();
      if (ex.memory.buffer !== memBuf) {
        memBuf = ex.memory.buffer;
        imageData = new ImageData(new Uint8ClampedArray(memBuf, fbPtr, FB_BYTES), FB_W, FB_H);
      }
      ctx.putImageData(imageData, 0, 0);
      lastStatus = st;
      const sid = st & 0xff;
      metrics.screen = SCREEN_NAMES[sid] || String(sid);
      metrics.screenId = sid;
      metrics.lang = (st & 256) ? 'ko' : 'en';
      metrics.muted = !!(st & 512);
      metrics.nameEdit = !!(st & 1024);
      metrics.tick.frames += n;
      updateActiveButton(sid);
      updateControlLabels();
      return st;
    },
    save() { return ex.bd_save_now ? ex.bd_save_now(handle) >>> 0 : 0; },
    load() { return ex.bd_load_now ? ex.bd_load_now(handle) >>> 0 : 0; },
    saveText() { return readWasmSaveText(); },
    storedSaveText() { try { return localStorage.getItem(STORAGE_KEYS.save); } catch { return null; } },
    storedOptions() { try { return JSON.parse(localStorage.getItem(STORAGE_KEYS.options) || 'null'); } catch { return null; } },
    setMixer(master, bgm, sfx) {
      if (ex.bd_set_volumes) {
        ex.bd_set_volumes(handle, Number(master) >>> 0, Number(bgm) >>> 0, Number(sfx) >>> 0);
      }
      return { master: mixer.master, bgm: mixer.bgm, sfx: mixer.sfx };
    },
    getMixer() { return { master: mixer.master, bgm: mixer.bgm, sfx: mixer.sfx, muted }; },
    importSave(text) {
      if (!ex.bd_save_import) return 0;
      const bytes = new TextEncoder().encode(String(text));
      const ok = withWasmBytes(bytes, (ptr, len) => ex.bd_save_import(handle, ptr, len)) >>> 0;
      if (ok) lastSavedText = String(text);
      return ok;
    },
    persistSaveNow() { persistSaveIfChanged(); return metrics.persistence; },
    clearStorage() {
      try { localStorage.removeItem(STORAGE_KEYS.save); localStorage.removeItem(STORAGE_KEYS.options); } catch { /* ignore */ }
    },
  };
}

boot().catch((err) => {
  console.error(err);
  metrics.error = String(err && err.stack ? err.stack : err);
  if (ui.status) ui.status.textContent = `ERROR: ${err.message}`;
  document.body.dataset.ready = 'error';
});
