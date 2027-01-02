#!/usr/bin/env node
// Headless Chrome proof harness for the Blood wave-2 integration build.
// Usage: node blood/web/tools/proof_integrate.mjs [--out proof/blood-integrate]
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
const outDir = path.resolve(arg('--out', path.join(repo, 'proof', 'blood-integrate')));
const screensDir = path.join(outDir, 'screens');
fs.mkdirSync(screensDir, { recursive: true });

const PORT = Number(arg('--port', 8796));
const CDP_PORT = Number(arg('--cdp-port', 9346));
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
    if (r.exceptionDetails) throw new Error(`eval failed: ${JSON.stringify(r.exceptionDetails)}\n${expression.slice(0, 240)}`);
    return r.result.value;
  }
}

const KEY = {
  KeyW: ['w', 87], KeyA: ['a', 65], KeyS: ['s', 83], KeyD: ['d', 68],
  KeyE: ['e', 69], KeyI: ['i', 73], KeyM: ['m', 77], KeyT: ['t', 84], KeyC: ['c', 67],
  KeyB: ['b', 66], KeyF: ['f', 70], KeyG: ['g', 71], KeyH: ['h', 72], KeyN: ['n', 78],
  KeyX: ['x', 88], KeyU: ['u', 85], KeyR: ['r', 82], KeyQ: ['q', 81], KeyZ: ['z', 90],
  Enter: ['Enter', 13], Escape: ['Escape', 27], Tab: ['Tab', 9], Backspace: ['Backspace', 8], Space: [' ', 32],
  F2: ['F2', 113], F5: ['F5', 116], F8: ['F8', 119], F9: ['F9', 120],
  Digit1: ['1', 49], Digit2: ['2', 50], Digit3: ['3', 51], Digit4: ['4', 52],
  Digit5: ['5', 53], Digit6: ['6', 54], Digit7: ['7', 55], Digit8: ['8', 56], Digit9: ['9', 57],
};

function dispatchKey(cdp, code, ch, vk) {
  const base = { code, key: ch, windowsVirtualKeyCode: vk, nativeVirtualKeyCode: vk };
  return cdp.send('Input.dispatchKeyEvent', { type: 'keyDown', ...base, text: ch.length === 1 ? ch : undefined })
    .then(() => cdp.send('Input.dispatchKeyEvent', { type: 'keyUp', ...base }));
}

async function waitReady(cdp, timeoutMs = 30000) {
  const t0 = Date.now();
  while (Date.now() - t0 < timeoutMs) {
    try {
      const st = await cdp.eval(`({ready: document.body && document.body.dataset.ready, err: window.__bloodMetrics && window.__bloodMetrics.error})`);
      if (st.ready === 'error') throw new Error(`boot error: ${st.err}`);
      if (st.ready === '1') return;
    } catch (e) { if (String(e).includes('boot error')) throw e; }
    await sleep(60);
  }
  throw new Error('timeout waiting for page ready');
}

async function main() {
  const server = spawn(process.execPath, [path.join(repo, 'blood', 'serve.mjs'), '--port', String(PORT)], { cwd: repo, stdio: ['ignore', 'pipe', 'pipe'] });
  await new Promise((res, rej) => {
    const t = setTimeout(() => rej(new Error('server start timeout')), 8000);
    server.stdout.on('data', (d) => { if (String(d).includes('http://')) { clearTimeout(t); res(); } });
    server.stderr.on('data', (d) => process.stderr.write(d));
  });
  const userDir = fs.mkdtempSync(path.join(os.tmpdir(), 'blood-integrate-chrome-'));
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
      if (wait) { await sleep(100); return waitReady(cdp); }
    };
    const raf = (n = 4) => cdp.eval(`new Promise(r => { let k=${n}; const f=()=>{ if(--k<=0) r(true); else requestAnimationFrame(f); }; requestAnimationFrame(f); })`);
    const shot = async (file) => {
      const res = await cdp.send('Page.captureScreenshot', { format: 'png' });
      fs.writeFileSync(file, Buffer.from(res.data, 'base64'));
    };
    const press = async (code, n = 2) => {
      const k = KEY[code];
      await dispatchKey(cdp, code, k[0], k[1]);
      await raf(n);
      await sleep(35);
    };
    const getState = () => cdp.eval(`(() => { const b = window.__blood; const f = (i) => b.state(i); return {
      screen: f(11), engineScreen: f(12), x: f(0), y: f(1), zone: f(2), day: f(3), minutes: f(4), gold: f(5), hp: f(6),
      maxHp: f(7), level: f(8), exp: f(9), stamina: f(10), sitting: f(13), hasSave: f(14), enemyHp: f(15),
      city: f(16), facing: f(17), classIdx: f(18), hunger: f(19),
      ui: window.__bloodMetrics.screen, lang: window.__bloodMetrics.lang, muted: window.__bloodMetrics.muted,
      track: window.__bloodMetrics.audio.currentTrack, nameEdit: !!window.__bloodMetrics.nameEdit,
      textInputs: window.__bloodMetrics.input.textInputs, keydowns: window.__bloodMetrics.input.keydowns
    }; })()`);

    const shots = [];
    const recordShot = async (name, meta = {}) => {
      const file = path.join(screensDir, `${name}.png`);
      await raf(3); await sleep(80);
      await shot(file);
      const st = await getState();
      shots.push({ name, file: path.relative(repo, file).replace(/\\/g, '/'), bytes: fs.statSync(file).size, state: st, ...meta });
    };

    // ------------------------------------------------------------------
    // Screenshots: 8 required screens x ko/en + extras + BALD variant
    // ------------------------------------------------------------------
    for (const lang of ['en', 'ko']) {
      await navigate(`${base}?screen=creation&lang=${lang}&embed=1`);
      await raf(8); await sleep(250);
      await recordShot(`creation_${lang}`, { screen: 'creation', lang });

      await navigate(`${base}?screen=explore&lang=${lang}&embed=1`);
      await raf(8); await sleep(450);
      await recordShot(`explore_town_${lang}`, { screen: 'explore_town', lang });

      await press('KeyI');
      await recordShot(`inventory_${lang}`, { screen: 'inventory', lang });
      await press('Escape');

      await press('KeyM');
      await recordShot(`market_${lang}`, { screen: 'market', lang });
      await press('Escape');

      await cdp.eval(`window.__blood.setScreen('board'); true`); await raf(3);
      await recordShot(`board_${lang}`, { screen: 'board', lang });
      await press('Escape');

      await press('KeyC');
      await recordShot(`chapel_${lang}`, { screen: 'chapel', lang });
      await press('Escape');

      await navigate(`${base}?screen=explore&lang=${lang}&embed=1`);
      await raf(6); await sleep(350);
      await press('KeyT');
      await recordShot(`tavern_${lang}`, { screen: 'tavern', lang });
      await press('Escape');
      // Real dialogue screen (engine active NPC = tavern keeper)
      await cdp.eval(`window.__blood.setScreen('dialogue'); true`); await raf(3);
      await recordShot(`dialogue_${lang}`, { screen: 'dialogue', lang });
      await press('Escape');

      await navigate(`${base}?screen=explore&lang=${lang}&embed=1`);
      await raf(6); await sleep(350);
      await press('KeyF');
      await recordShot(`combat_${lang}`, { screen: 'combat', lang });

      await navigate(`${base}?screen=explore&lang=${lang}&embed=1`);
      await raf(6); await sleep(350);
      await press('KeyG');
      await recordShot(`wilds_${lang}`, { screen: 'wilds', lang });

      await navigate(`${base}?screen=explore&lang=${lang}&embed=1`);
      await raf(6); await sleep(350);
      await press('Escape');
      await recordShot(`pause_${lang}`, { screen: 'pause', lang });

      // BALD variant: class 1 = base (bald, grey shorts, barefoot).
      await navigate(`${base}?screen=creation&lang=${lang}&embed=1`);
      await raf(5);
      await press('Digit1');
      await recordShot(`creation_bald_${lang}`, { screen: 'creation_bald', lang });
      await press('Enter');
      await sleep(250);
      await recordShot(`explore_bald_${lang}`, { screen: 'explore_bald', lang });
    }

    // ------------------------------------------------------------------
    // Input proof: real CDP keyboard events driving the playable loop
    // ------------------------------------------------------------------
    await navigate(`${base}?screen=creation&lang=en&embed=1`);
    await raf(4);
    const inputLog = [];
    const check = (label, cond, detail) => { inputLog.push({ step: label, ok: !!cond, detail }); return cond; };

    let st = await getState();
    check('creation boot: screen=creation en knight', st.screen === 0 && st.lang === 'en' && st.classIdx === 1, st);
    await press('KeyN');
    st = await getState();
    check('creation: N enters name edit', st.nameEdit === true, st);
    const ti0 = st.textInputs;
    await press('KeyZ');
    st = await getState();
    check('creation: typing z reaches bd_text_input', st.textInputs > ti0, st);
    await press('Backspace');
    await press('Enter');
    st = await getState();
    check('creation: Enter leaves name edit', st.nameEdit === false, st);
    await press('Digit1');
    st = await getState();
    check('creation: Digit1 selects bald base class', st.classIdx === 0, st);
    await press('Enter');
    st = await getState();
    check('creation: Enter starts game -> explore town spawn', st.screen === 1 && st.zone === 0 && st.x === 22 && st.y === 12 && st.classIdx === 0, st);
    check('explore: BGM switched to town', st.track === 'town', st);

    // walk to tavern door: U U L L L L L U L U
    for (const k of ['KeyW', 'KeyW', 'KeyA', 'KeyA', 'KeyA', 'KeyA', 'KeyA', 'KeyW', 'KeyA', 'KeyW']) await press(k, 1);
    st = await getState();
    check('explore: walked onto tavern door -> tavern zone', st.zone === 2 && st.x === 13 && st.y === 11 && st.screen === 1, st);
    check('audio: BGM switched to tavern by zone', st.track === 'tavern', st);
    // walk to keeper across counter: UUULULUUUL, then blocked U to face up, E to talk
    for (const k of ['KeyW', 'KeyW', 'KeyW', 'KeyA', 'KeyW', 'KeyA', 'KeyW', 'KeyW', 'KeyW', 'KeyA', 'KeyW', 'KeyE']) await press(k, 1);
    st = await getState();
    check('dialogue: E across counter opens keeper dialogue', st.screen === 9 && st.engineScreen === 1 && st.zone === 2, st);
    await press('KeyE', 1); await press('KeyE', 1);
    st = await getState();
    check('dialogue: advance pages still dialogue', st.screen === 9, st);
    await press('KeyE', 1);
    st = await getState();
    check('dialogue: last advance closes to explore', st.screen === 1 && st.engineScreen === 0, st);

    await press('KeyT');
    st = await getState();
    check('tavern: T opens tavern menu screen', st.screen === 4 && st.zone === 2, st);
    await press('Escape');
    st = await getState();
    check('tavern: Esc returns to explore interior', st.screen === 1 && st.zone === 2, st);

    await press('KeyG');
    st = await getState();
    check('wilds: G enters wilds zone + wilds BGM', st.zone === 1 && st.track === 'wilds', st);
    await press('KeyF');
    st = await getState();
    check('combat: F starts real slime combat + combat BGM', st.screen === 2 && st.engineScreen === 2 && st.enemyHp === 28 && st.track === 'combat', st);
    await press('Digit3');
    await press('Digit4');
    await press('Digit2');
    st = await getState();
    check('combat: defend/heal/skill resolve through core', st.screen === 2 && st.enemyHp < 28, st);
    let guard = 0;
    while (guard < 12) {
      st = await getState();
      if (st.enemyHp <= 0) break;
      await press('Digit1', 1);
      guard++;
    }
    st = await getState();
    check('combat: attacks defeat slime', st.enemyHp <= 0 && st.exp >= 18, st);
    await press('Enter');
    st = await getState();
    check('combat: Enter returns to explore with EXP', st.screen === 1 && st.exp >= 18, st);

    await press('KeyG');
    st = await getState();
    check('explore: G returns to town from wilds', st.zone === 0, st);
    await press('KeyM');
    st = await getState();
    check('market: M opens market screen', st.screen === 5, st);
    const g0 = st.gold;
    await press('KeyB');
    st = await getState();
    check('market: B buys (gold decreases)', st.gold < g0, { before: g0, after: st.gold });
    const g1 = st.gold;
    await press('KeyX');
    st = await getState();
    check('market: X sells (gold increases)', st.gold > g1, { before: g1, after: st.gold });
    await press('Escape');
    await press('KeyC');
    st = await getState();
    check('chapel: C opens chapel screen + chapel BGM', st.screen === 6 && st.track === 'chapel', st);
    const m0 = st.minutes;
    await press('Digit1');
    st = await getState();
    check('chapel: pray advances 15 minutes', st.minutes === m0 + 15, { before: m0, after: st.minutes });
    await press('Digit2');
    st = await getState();
    check('chapel: heal fully restores HP', st.hp === st.maxHp, st);
    await press('Escape');
    await press('KeyS'); // step onto '<' exit -> town
    st = await getState();
    check('chapel: exit door returns to town', st.zone === 0, st);
    await press('KeyB');
    st = await getState();
    check('board: B opens quest board', st.screen === 7, st);
    await press('Digit1');
    await press('Escape');
    await press('KeyI');
    st = await getState();
    check('inventory: I opens inventory', st.screen === 3, st);
    await press('Digit2');
    await press('Tab');
    await press('KeyU');
    await press('Escape');
    st = await getState();
    check('inventory: Esc closes', st.screen === 1, st);
    await press('Escape');
    st = await getState();
    check('pause: Esc opens pause menu', st.screen === 8, st);
    await press('Enter');
    st = await getState();
    check('pause: Enter saves (F5-equivalent path)', st.hasSave === 1, st);
    await press('Escape');
    const xBefore = (await getState()).x;
    await press('KeyD');
    st = await getState();
    check('explore: D moves player to a new tile', st.x !== xBefore, { before: xBefore, after: st.x });
    await press('F9');
    st = await getState();
    check('explore: F9 loads save and restores position', st.x === xBefore && st.hasSave === 1, { x: st.x, expected: xBefore });
    await press('F2');
    st = await getState();
    check('F2: language toggles KO', st.lang === 'ko' && st.screen === 1, st);
    await press('F2');
    st = await getState();
    check('F2: language toggles back EN', st.lang === 'en', st);
    await press('F8');
    st = await getState();
    check('F8: mute on', st.muted === true, st);
    await press('F8');
    st = await getState();
    check('F8: mute off', st.muted === false, st);
    await press('KeyH');
    const passed = inputLog.filter((s) => s.ok).length;
    const inputProof = { generatedAt: new Date().toISOString(), steps: inputLog, passed, total: inputLog.length };
    fs.writeFileSync(path.join(outDir, 'input_proof.json'), JSON.stringify(inputProof, null, 2));

    // ------------------------------------------------------------------
    // Audio proof: track switches + SFX + mute in one session
    // ------------------------------------------------------------------
    await navigate(`${base}?screen=creation&lang=en&embed=1`);
    await raf(4); await sleep(250);
    await press('KeyT'); await sleep(140);
    await press('KeyT'); await sleep(140);
    await press('Enter'); await sleep(280);
    await press('KeyG'); await sleep(160);
    await press('KeyG'); await sleep(160);
    await cdp.eval(`window.__blood.setScreen('tavern'); true`); await raf(3); await sleep(240);
    await press('Digit1'); await sleep(180);
    await cdp.eval(`window.__blood.setScreen('chapel'); true`); await raf(3); await sleep(240);
    await press('Digit1'); await sleep(160);
    await press('Digit2'); await sleep(160);
    await cdp.eval(`window.__blood.setScreen('market'); true`); await raf(3); await sleep(240);
    await press('KeyB'); await sleep(140);
    await press('KeyX'); await sleep(140);
    await cdp.eval(`window.__blood.setScreen('board'); true`); await raf(3); await sleep(200);
    await press('Digit1'); await sleep(120);
    await cdp.eval(`window.__blood.setScreen('combat'); true`); await raf(3); await sleep(240);
    await press('Digit1'); await sleep(140);
    await press('Digit2'); await sleep(140);
    await press('Digit3'); await sleep(140);
    await press('Digit4'); await sleep(140);
    await press('Digit5'); await sleep(180);
    await press('Escape'); await sleep(120);
    await cdp.eval(`window.__blood.setScreen('inventory'); true`); await raf(3); await sleep(160);
    await press('Escape'); await sleep(120);
    await cdp.eval(`window.__blood.setScreen('tavern'); true`); await raf(3); await sleep(160);
    await press('KeyR'); await sleep(120);
    await press('Digit5'); await sleep(120);
    const preMute = await cdp.eval(`({track: window.__bloodMetrics.audio.currentTrack, muted: window.__bloodMetrics.muted, events: window.__bloodMetrics.audio.events.slice(-4)})`);
    await press('F8'); await sleep(350);
    const duringMute = await cdp.eval(`({track: window.__bloodMetrics.audio.currentTrack, muted: window.__bloodMetrics.muted, audioMuted: window.__bloodMetrics.audio.muted, masterGain: window.__blood.audio.masterGain ? window.__blood.audio.masterGain.gain.value : null, hasSource: !!window.__blood.audio.currentBgmSource, events: window.__bloodMetrics.audio.events.slice(-3)})`);
    await press('F8'); await sleep(350);
    const afterUnmute = await cdp.eval(`({track: window.__bloodMetrics.audio.currentTrack, muted: window.__bloodMetrics.muted, audioMuted: window.__bloodMetrics.audio.muted, masterGain: window.__blood.audio.masterGain ? window.__blood.audio.masterGain.gain.value : null, hasSource: !!window.__blood.audio.currentBgmSource, events: window.__bloodMetrics.audio.events.slice(-3)})`);
    const audioData = await cdp.eval(`({available: window.__bloodMetrics.audio.available, contextState: window.__bloodMetrics.audio.contextState, currentTrack: window.__bloodMetrics.audio.currentTrack, files: window.__bloodMetrics.audio.files, events: window.__bloodMetrics.audio.events, rmsLog: window.__bloodMetrics.audio.rmsLog})`);
    const bgmEvents = audioData.events.filter((e) => e.type === 'bgm' && e.action === 'play');
    const sfxEvents = audioData.events.filter((e) => e.type === 'sfx' && e.action === 'play');
    const audioProof = {
      generatedAt: new Date().toISOString(),
      available: audioData.available,
      contextState: audioData.contextState,
      files: audioData.files,
      totalAssetBytes: audioData.files.reduce((a, f) => a + (f.bytes || 0), 0),
      bgmTracksPlayedInOrder: bgmEvents.map((e) => e.track),
      bgmSwitchCount: bgmEvents.length,
      sfxPlayed: sfxEvents.map((e) => e.name),
      sfxUnique: [...new Set(sfxEvents.map((e) => e.name))],
      muteTest: { preMute, duringMute, afterUnmute },
      events: audioData.events,
      rmsSamples: audioData.rmsLog.length,
      maxRms: audioData.rmsLog.reduce((m, r) => Math.max(m, r.rms), 0),
    };
    fs.writeFileSync(path.join(outDir, 'audio_proof.json'), JSON.stringify(audioProof, null, 2));

    // ------------------------------------------------------------------
    // Final metrics (fresh boot at ko explore)
    // ------------------------------------------------------------------
    await navigate(`${base}?screen=explore&lang=ko&embed=1`);
    await raf(24); await sleep(500);
    const finalMetrics = await cdp.eval(`window.__bloodMetrics`);
    const atlasManifest = JSON.parse(fs.readFileSync(path.join(repo, 'blood', 'web', 'ui', 'atlas_manifest.json'), 'utf8'));
    const report = {
      generatedAt: new Date().toISOString(),
      chrome: CHROME,
      wasmBytes: finalMetrics.wasmBytes,
      startup: finalMetrics.startup,
      atlas: finalMetrics.atlas,
      atlasManifest,
      fonts: finalMetrics.fonts,
      images: finalMetrics.images,
      tick: finalMetrics.tick,
      render: finalMetrics.render,
      audioSummary: {
        available: audioProof.available,
        contextState: audioProof.contextState,
        tracksPlayed: audioProof.bgmTracksPlayedInOrder,
        bgmSwitchCount: audioProof.bgmSwitchCount,
        sfxUnique: audioProof.sfxUnique,
        sfxCount: audioProof.sfxPlayed.length,
        decodedFiles: audioProof.files.length,
        totalAssetBytes: audioProof.totalAssetBytes,
        mapSfx: audioProof.sfxPlayed.reduce((acc, n) => { acc[n] = (acc[n] || 0) + 1; return acc; }, {}),
        muteTest: {
          preTrack: preMute.track,
          duringMuted: duringMute.muted, duringGain: duringMute.masterGain, duringSource: duringMute.hasSource,
          afterMuted: afterUnmute.muted, afterGain: afterUnmute.masterGain, afterSource: afterUnmute.hasSource,
        },
        rmsSamples: audioProof.rmsSamples, maxRms: audioProof.maxRms,
      },
      inputProof: { passed, total: inputLog.length },
      screenshots: shots,
      audioProofFile: 'audio_proof.json',
      inputProofFile: 'input_proof.json',
    };
    fs.writeFileSync(path.join(outDir, 'metrics.json'), JSON.stringify(report, null, 2));
    console.log(JSON.stringify({
      ok: true, outDir, wasmBytes: report.wasmBytes, startup: report.startup,
      tick: report.tick, audio: report.audioSummary, input: report.inputProof,
      screenshots: shots.length,
    }, null, 2));
    if (passed !== inputLog.length) process.exitCode = 1;
  } finally {
    try { cdp && cdp.ws.close(); } catch { /* ignore */ }
    try { chrome.kill(); } catch { /* ignore */ }
    try { server.kill(); } catch { /* ignore */ }
    await sleep(200);
    try { fs.rmSync(userDir, { recursive: true, force: true }); } catch { /* ignore */ }
  }
}
main().catch((e) => { console.error(e); process.exit(1); });
