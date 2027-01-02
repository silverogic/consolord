#!/usr/bin/env node
// Headless Chrome proof harness for the Blood UI/audio/input wave-1 increment.
// Usage: node blood/web/tools/proof.mjs [--out proof/blood-ui]
// Requires: built blood/dist/blood_ui.wasm and Chrome/Chromium installed.
import { spawn } from 'node:child_process';
import fs from 'node:fs';
import path from 'node:path';
import os from 'node:os';
import { fileURLToPath } from 'node:url';

const here = path.dirname(fileURLToPath(import.meta.url));
const repo = path.resolve(here, '..', '..', '..');
const args = process.argv.slice(2);
const arg = (name, fallback) => { const i = args.indexOf(name); return i >= 0 && args[i + 1] ? args[i + 1] : fallback; };
const outDir = path.resolve(arg('--out', path.join(repo, 'proof', 'blood-ui')));
const screensDir = path.join(outDir, 'screens');
fs.mkdirSync(screensDir, { recursive: true });

const PORT = Number(arg('--port', 8791));
const CDP_PORT = Number(arg('--cdp-port', 9333));
const CHROME = [
  process.env.CHROME_PATH,
  'C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe',
  'C:\\Program Files (x86)\\Google\\Chrome\\Application\\chrome.exe',
  path.join(process.env.LOCALAPPDATA || '', 'Google\\Chrome\\Application\\chrome.exe'),
  '/usr/bin/google-chrome', '/usr/bin/chromium', '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome',
].find((p) => p && fs.existsSync(p));
if (!CHROME) throw new Error('Chrome not found (set CHROME_PATH)');

const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

class CDP {
  constructor(url) {
    this.ws = new WebSocket(url);
    this.id = 0;
    this.pending = new Map();
    this.ws.onmessage = (ev) => {
      const m = JSON.parse(ev.data);
      if (m.id && this.pending.has(m.id)) {
        const { resolve, reject } = this.pending.get(m.id);
        this.pending.delete(m.id);
        if (m.error) reject(new Error(JSON.stringify(m.error))); else resolve(m.result);
      }
    };
  }
  open() { return new Promise((res, rej) => { this.ws.onopen = res; this.ws.onerror = rej; }); }
  send(method, params = {}) {
    const id = ++this.id;
    return new Promise((resolve, reject) => {
      this.pending.set(id, { resolve, reject });
      this.ws.send(JSON.stringify({ id, method, params }));
    });
  }
  async eval(expression, awaitPromise = true) {
    const r = await this.send('Runtime.evaluate', { expression, returnByValue: true, awaitPromise });
    if (r.exceptionDetails) throw new Error(`eval failed: ${JSON.stringify(r.exceptionDetails)}\n${expression.slice(0, 200)}`);
    return r.result.value;
  }
}

async function waitReady(cdp, timeoutMs = 30000) {
  const t0 = Date.now();
  while (Date.now() - t0 < timeoutMs) {
    try {
      const st = await cdp.eval(`({ready: document.body && document.body.dataset.ready, err: window.__bloodMetrics && window.__bloodMetrics.error, href: location.href})`);
      if (st.ready === 'error') throw new Error(`boot error: ${st.err}`);
      if (st.ready === '1') return st;
    } catch (e) {
      if (String(e).includes('boot error')) throw e;
    }
    await sleep(80);
  }
  throw new Error('timeout waiting for page ready');
}

function dispatchKey(cdp, code, key, vk) {
  const base = { code, key, windowsVirtualKeyCode: vk, nativeVirtualKeyCode: vk };
  return cdp.send('Input.dispatchKeyEvent', { type: 'keyDown', ...base, text: key.length === 1 ? key : undefined })
    .then(() => cdp.send('Input.dispatchKeyEvent', { type: 'keyUp', ...base }));
}

async function main() {
  const server = spawn(process.execPath, [path.join(repo, 'blood', 'serve.mjs'), '--port', String(PORT)], { cwd: repo, stdio: ['ignore', 'pipe', 'pipe'] });
  await new Promise((res, rej) => {
    const t = setTimeout(() => rej(new Error('server start timeout')), 8000);
    server.stdout.on('data', (d) => { if (String(d).includes('http://')) { clearTimeout(t); res(); } });
    server.stderr.on('data', (d) => process.stderr.write(d));
  });
  const userDir = fs.mkdtempSync(path.join(os.tmpdir(), 'blood-ui-chrome-'));
  const chrome = spawn(CHROME, [
    '--headless=new', '--disable-gpu', '--hide-scrollbars', '--no-first-run', '--no-default-browser-check',
    `--remote-debugging-port=${CDP_PORT}`, `--user-data-dir=${userDir}`,
    '--autoplay-policy=no-user-gesture-required', '--window-size=1280,720',
    '--force-device-scale-factor=1', '--disable-background-timer-throttling', '--disable-renderer-backgrounding',
    'about:blank',
  ], { stdio: ['ignore', 'ignore', 'ignore'] });

  let cdp;
  try {
    let targets = null;
    for (let i = 0; i < 80; i++) {
      try {
        const list = await (await fetch(`http://127.0.0.1:${CDP_PORT}/json/list`)).json();
        targets = list.filter((t) => t.type === 'page');
        if (targets.length) break;
      } catch { /* retry */ }
      await sleep(150);
    }
    if (!targets || !targets.length) throw new Error('Chrome CDP target not found');
    cdp = new CDP(targets[0].webSocketDebuggerUrl);
    await cdp.open();
    await cdp.send('Page.enable');
    await cdp.send('Runtime.enable');
    await cdp.send('Emulation.setDeviceMetricsOverride', { width: 1280, height: 720, deviceScaleFactor: 1, mobile: false });

    const base = `http://127.0.0.1:${PORT}/`;
    const navigate = async (url, wait = true) => {
      await cdp.send('Page.navigate', { url });
      if (wait) { await sleep(120); return waitReady(cdp); }
    };
    const raf = (n = 4) => cdp.eval(`new Promise(r => { let k=${n}; const f=()=>{ if(--k<=0) r(true); else requestAnimationFrame(f); }; requestAnimationFrame(f); })`);
    const shot = async (file) => {
      const res = await cdp.send('Page.captureScreenshot', { format: 'png' });
      fs.writeFileSync(file, Buffer.from(res.data, 'base64'));
    };

    // ---- Boot + audio observation on creation (select BGM) ----
    await navigate(`${base}?screen=creation&lang=en&embed=1`);
    await raf(8);
    await sleep(1400);
    const bootMetrics = await cdp.eval(`window.__bloodMetrics`);
    const audioStart = await cdp.eval(`({state: window.__bloodMetrics.audio.contextState, available: window.__bloodMetrics.audio.available, current: window.__bloodMetrics.audio.currentTrack, events: window.__bloodMetrics.audio.events.slice(-20), rms: window.__bloodMetrics.audio.rmsLog.slice(-6)})`);

    // ---- Screenshots: 9 screens x ko/en ----
    const screens = ['creation', 'explore', 'combat', 'inventory', 'tavern', 'market', 'chapel', 'board', 'pause'];
    const shots = [];
    for (const lang of ['en', 'ko']) {
      for (const sc of screens) {
        await cdp.eval(`window.__blood.setScreen(${JSON.stringify(sc)}); window.__blood.exports.bd_set_lang(window.__blood.handle, ${lang === 'ko' ? 1 : 0}); true`);
        await raf(5);
        await sleep(60);
        const file = path.join(screensDir, `${sc}_${lang}.png`);
        await shot(file);
        shots.push({ screen: sc, lang, file: path.relative(repo, file).replace(/\\/g, '/'), bytes: fs.statSync(file).size });
      }
    }

    // ---- Extra proof shots: dialogue page 2 and combat FX frame ----
    const extraShots = [];
    await cdp.eval(`window.__blood.setScreen('explore'); window.__blood.exports.bd_set_lang(window.__blood.handle, 1); true`);
    await raf(4);
    await dispatchKey(cdp, 'KeyE', 'e', 69); await raf(3);
    await dispatchKey(cdp, 'KeyE', 'e', 69); await raf(4);
    await sleep(60);
    {
      const f = path.join(screensDir, 'explore_dialogue2_ko.png');
      await shot(f); extraShots.push({ screen: 'explore_dialogue2', lang: 'ko', file: path.relative(repo, f).replace(/\\/g, '/'), bytes: fs.statSync(f).size });
    }
    await cdp.eval(`window.__blood.setScreen('combat'); window.__blood.exports.bd_set_lang(window.__blood.handle, 1); true`);
    await raf(4);
    await dispatchKey(cdp, 'Digit1', '1', 49); await raf(3); await sleep(30);
    {
      const f = path.join(screensDir, 'combat_fx_ko.png');
      await shot(f); extraShots.push({ screen: 'combat_fx', lang: 'ko', file: path.relative(repo, f).replace(/\\/g, '/'), bytes: fs.statSync(f).size });
    }
    shots.push(...extraShots);

    // ---- Input proof via real CDP keyboard events ----
    await navigate(`${base}?screen=creation&lang=en&embed=1`);
    await raf(4);
    const inputLog = [];
    const screenNow = async () => cdp.eval(`({screen: window.__bloodMetrics.screen, lang: window.__bloodMetrics.lang, muted: window.__bloodMetrics.muted, nameEdit: window.__bloodMetrics.nameEdit, textInputs: window.__bloodMetrics.input.textInputs, keydowns: window.__bloodMetrics.input.keydowns})`);
    const step = async (label, code, key, vk, expect) => {
      await dispatchKey(cdp, code, key, vk);
      await raf(3);
      await sleep(40);
      const st = await screenNow();
      inputLog.push({ step: label, key: code, got: st.screen, lang: st.lang, muted: st.muted, nameEdit: !!st.nameEdit, textInputs: st.textInputs, expect, ok: expect ? st.screen === expect : true });
    };
    // name edit: N toggles edit mode, typing "z" forwards via bd_text_input, Backspace removes it, Enter exits
    await step('creation: enter name edit (N)', 'KeyN', 'n', 78);
    await step('creation: type z in name', 'KeyZ', 'z', 90);
    await step('creation: backspace name', 'Backspace', 'Backspace', 8);
    await step('creation: finish name edit (Enter)', 'Enter', 'Enter', 13);
    const nameProof = await screenNow();
    inputLog.push({ step: 'creation: name input check', ok: nameProof.nameEdit === false && nameProof.textInputs >= 1, nameEdit: !!nameProof.nameEdit, textInputs: nameProof.textInputs });
    await step('creation: pick 4th class (Digit4)', 'Digit4', '4', 52);
    await step('creation: F2 toggles KO', 'F2', 'F2', 113);
    const langAfterF2 = (await screenNow()).lang;
    await step('creation: F2 toggles back EN', 'F2', 'F2', 113);
    await step('creation: start game (Enter)', 'Enter', 'Enter', 13, 'explore');
    await step('explore: open inventory (I)', 'KeyI', 'i', 73, 'inventory');
    await step('inventory: Tab focus slots', 'Tab', 'Tab', 9, 'inventory');
    await step('inventory: rotate preview (E)', 'KeyE', 'e', 69, 'inventory');
    await step('inventory: close (Esc)', 'Escape', 'Escape', 27, 'explore');
    await step('explore: move right (D)', 'KeyD', 'd', 68, 'explore');
    await step('explore: move down (S)', 'KeyS', 's', 83, 'explore');
    await step('explore: open market (M)', 'KeyM', 'm', 77, 'market');
    await step('market: buy selected (B)', 'KeyB', 'b', 66, 'market');
    await step('market: leave (Esc)', 'Escape', 'Escape', 27, 'explore');
    await step('explore: open tavern (T)', 'KeyT', 't', 84, 'tavern');
    await step('tavern: eat item 1 (Digit1)', 'Digit1', '1', 49, 'tavern');
    await step('tavern: leave (Esc)', 'Escape', 'Escape', 27, 'explore');
    await step('explore: open chapel (C)', 'KeyC', 'c', 67, 'chapel');
    await step('chapel: pray (Digit1)', 'Digit1', '1', 49, 'chapel');
    await step('chapel: leave (Esc)', 'Escape', 'Escape', 27, 'explore');
    await step('explore: open board (B)', 'KeyB', 'b', 66, 'board');
    await step('board: accept quest 1 (Digit1)', 'Digit1', '1', 49, 'board');
    await step('board: leave (Esc)', 'Escape', 'Escape', 27, 'explore');
    await step('explore: start combat (F)', 'KeyF', 'f', 70, 'combat');
    await step('combat: attack (Digit1)', 'Digit1', '1', 49, 'combat');
    await step('combat: flee (Digit5)', 'Digit5', '5', 53, 'explore');
    await step('explore: open pause (Esc)', 'Escape', 'Escape', 27, 'pause');
    await step('pause: resume (Esc)', 'Escape', 'Escape', 27, 'explore');
    await step('explore: toggle wilds (G)', 'KeyG', 'g', 71, 'explore');
    await step('explore: back to town (G)', 'KeyG', 'g', 71, 'explore');
    await step('explore: toggle side panel (H)', 'KeyH', 'h', 72, 'explore');
    // F8 mute / unmute
    await dispatchKey(cdp, 'F8', 'F8', 119); await raf(3); await sleep(80);
    const mutedOn = (await screenNow()).muted;
    await dispatchKey(cdp, 'F8', 'F8', 119); await raf(3); await sleep(80);
    const mutedOff = (await screenNow()).muted;
    inputLog.push({ step: 'explore: F8 mute', key: 'F8', muted: mutedOn, ok: mutedOn === true });
    inputLog.push({ step: 'explore: F8 unmute', key: 'F8', muted: mutedOff, ok: mutedOff === false });
    const inputProof = { langAfterF2, steps: inputLog, passed: inputLog.filter((s) => s.ok !== false).length, total: inputLog.length };
    fs.writeFileSync(path.join(outDir, 'input_proof.json'), JSON.stringify(inputProof, null, 2));

    // ---- Audio proof: cycle BGM tracks through screens + create SFX events + RMS ----
    await navigate(`${base}?screen=creation&lang=ko&embed=1`);
    await raf(5);
    await sleep(500);
    // press T twice in creation to cycle select -> town -> eisenberg
    await dispatchKey(cdp, 'KeyT', 't', 84); await raf(3); await sleep(350);
    await dispatchKey(cdp, 'KeyT', 't', 84); await raf(3); await sleep(350);
    for (const sc of ['combat', 'tavern', 'chapel', 'market', 'explore', 'inventory']) {
      await cdp.eval(`window.__blood.setScreen(${JSON.stringify(sc)}); true`);
      await raf(3);
      await sleep(320);
    }
    // emit several SFX through real model actions
    await cdp.eval(`window.__blood.setScreen('explore'); true`); await raf(3);
    await dispatchKey(cdp, 'KeyD', 'd', 68); await raf(3); await sleep(120);
    await dispatchKey(cdp, 'KeyM', 'm', 77); await raf(3); await sleep(120);
    await dispatchKey(cdp, 'KeyB', 'b', 66); await raf(3); await sleep(200); // buy -> coin
    await dispatchKey(cdp, 'KeyS', 's', 83); await raf(3); await sleep(80);  // select next
    await dispatchKey(cdp, 'KeyB', 'b', 66); await raf(3); await sleep(200);
    await dispatchKey(cdp, 'Escape', 'Escape', 27); await raf(3); await sleep(100);
    await dispatchKey(cdp, 'KeyT', 't', 84); await raf(3); await sleep(150);
    await dispatchKey(cdp, 'Digit1', '1', 49); await raf(3); await sleep(200); // eat -> eat sfx
    await dispatchKey(cdp, 'Escape', 'Escape', 27); await raf(3); await sleep(120);
    await dispatchKey(cdp, 'KeyF', 'f', 70); await raf(3); await sleep(150);
    await dispatchKey(cdp, 'Digit1', '1', 49); await raf(3); await sleep(250); // attack sfx + hit
    await sleep(400);
    // F8 mute while BGM is playing: master gain -> 0, source stopped; unmute resumes.
    const preMuteRms = await cdp.eval(`window.__bloodMetrics.audio.rmsLog.slice(-3)`);
    await dispatchKey(cdp, 'F8', 'F8', 119); await raf(3); await sleep(450);
    const duringMute = await cdp.eval(`({muted: window.__bloodMetrics.muted, audioMuted: window.__bloodMetrics.audio.muted, track: window.__bloodMetrics.audio.currentTrack, ctx: window.__bloodMetrics.audio.contextState, hasSource: !!window.__blood.audio.currentBgmSource, masterGain: window.__blood.audio.masterGain ? window.__blood.audio.masterGain.gain.value : null, events: window.__bloodMetrics.audio.events.slice(-3)})`);
    await dispatchKey(cdp, 'F8', 'F8', 119); await raf(3); await sleep(450);
    const afterUnmute = await cdp.eval(`({muted: window.__bloodMetrics.muted, audioMuted: window.__bloodMetrics.audio.muted, track: window.__bloodMetrics.audio.currentTrack, hasSource: !!window.__blood.audio.currentBgmSource, masterGain: window.__blood.audio.masterGain ? window.__blood.audio.masterGain.gain.value : null, events: window.__bloodMetrics.audio.events.slice(-3), rms: window.__bloodMetrics.audio.rmsLog.slice(-2)})`);
    const audioProof = await cdp.eval(`({
      available: window.__bloodMetrics.audio.available,
      contextState: window.__bloodMetrics.audio.contextState,
      currentTrack: window.__bloodMetrics.audio.currentTrack,
      files: window.__bloodMetrics.audio.files,
      events: window.__bloodMetrics.audio.events,
      rmsLog: window.__bloodMetrics.audio.rmsLog,
    })`);
    audioProof.startup = audioStart;
    audioProof.muteTest = { preMuteRms, duringMute, afterUnmute };
    audioProof.totalAssetsBytes = audioProof.files.reduce((a, f) => a + (f.bytes || 0), 0);
    fs.writeFileSync(path.join(outDir, 'audio_proof.json'), JSON.stringify(audioProof, null, 2));

    // ---- full metrics dump (after fresh boot) ----
    await navigate(`${base}?screen=explore&lang=ko&embed=1`);
    await raf(20);
    await sleep(300);
    const finalMetrics = await cdp.eval(`window.__bloodMetrics`);

    // ---- demo page screenshot (non-embed, 1400x1000) ----
    await cdp.send('Emulation.setDeviceMetricsOverride', { width: 1400, height: 1000, deviceScaleFactor: 1, mobile: false });
    await navigate(`${base}?screen=explore&lang=ko`);
    await raf(10);
    await sleep(500);
    await shot(path.join(outDir, 'demo_explore_ko.png'));
    await cdp.send('Emulation.setDeviceMetricsOverride', { width: 1400, height: 1000, deviceScaleFactor: 1, mobile: false });
    await navigate(`${base}?screen=creation&lang=en`);
    await raf(10);
    await sleep(400);
    await shot(path.join(outDir, 'demo_creation_en.png'));

    // ---- write reports ----
    const atlasManifest = JSON.parse(fs.readFileSync(path.join(repo, 'blood', 'web', 'ui', 'atlas_manifest.json'), 'utf8'));
    const report = {
      generatedAt: new Date().toISOString(),
      chrome: CHROME,
      wasmBytes: finalMetrics.wasmBytes,
      startup: bootMetrics.startup,
      atlas: bootMetrics.atlas,
      atlasManifest,
      fonts: bootMetrics.fonts,
      images: bootMetrics.images,
      tick: finalMetrics.tick,
      render: finalMetrics.render,
      audioSummary: {
        available: audioProof.available,
        contextState: audioProof.contextState,
        currentTrack: audioProof.currentTrack,
        files: audioProof.files.map((f) => ({ kind: f.kind, name: f.name, bytes: f.bytes, duration: f.duration, channels: f.channels, sampleRate: f.sampleRate })),
        totalAssetsBytes: audioProof.totalAssetsBytes,
        bgmEvents: audioProof.events.filter((e) => e.type === 'bgm').length,
        sfxEvents: audioProof.events.filter((e) => e.type === 'sfx' && e.action === 'play').length,
        muteEvents: audioProof.events.filter((e) => e.type === 'mute').length,
        rmsSamples: audioProof.rmsLog.length,
        maxRms: audioProof.rmsLog.reduce((m, r) => Math.max(m, r.rms), 0),
        muteTest: audioProof.muteTest ? {
          duringMuted: audioProof.muteTest.duringMute.muted,
          duringGain: audioProof.muteTest.duringMute.masterGain,
          duringSource: audioProof.muteTest.duringMute.hasSource,
          afterMuted: audioProof.muteTest.afterUnmute.muted,
          afterGain: audioProof.muteTest.afterUnmute.masterGain,
          afterSource: audioProof.muteTest.afterUnmute.hasSource,
        } : null,
      },
      inputProof: { passed: inputProof.passed, total: inputProof.total, langAfterF2 },
      screenshots: shots,
      audioProofFile: 'audio_proof.json',
      inputProofFile: 'input_proof.json',
    };
    fs.writeFileSync(path.join(outDir, 'metrics.json'), JSON.stringify(report, null, 2));
    console.log(JSON.stringify({
      ok: true, outDir,
      wasmBytes: report.wasmBytes,
      atlas: { totalPngBytes: report.atlas.totalPngBytes, totalDecodeMs: +report.atlas.totalDecodeMs.toFixed(2), faces: report.atlas.faces.length },
      startup: report.startup,
      tick: report.tick,
      audio: report.audioSummary,
      input: report.inputProof,
      shots: shots.length,
    }, null, 2));
  } finally {
    try { cdp && cdp.ws.close(); } catch { /* ignore */ }
    try { chrome.kill(); } catch { /* ignore */ }
    try { server.kill(); } catch { /* ignore */ }
    await sleep(200);
    try { fs.rmSync(userDir, { recursive: true, force: true }); } catch { /* ignore */ }
  }
}

main().catch((e) => { console.error(e); process.exit(1); });
