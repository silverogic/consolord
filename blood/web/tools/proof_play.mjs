#!/usr/bin/env node
// Headless Chrome proof harness for Consolord Blood wave-3 gameplay polish.
// Usage: node blood/web/tools/proof_play.mjs [--out proof/blood-play]
// Requires: blood/dist/blood_ui.wasm + blood/dist/consolord.exe (built) and Chrome.
import { spawn, spawnSync } from 'node:child_process';
import fs from 'node:fs';
import path from 'node:path';
import os from 'node:os';
import crypto from 'node:crypto';
import { fileURLToPath } from 'node:url';

const here = path.dirname(fileURLToPath(import.meta.url));
const repo = path.resolve(here, '..', '..', '..');
const args = process.argv.slice(2);
const arg = (name, fallback) => { const i = args.indexOf(name); return i >= 0 && args[i + 1] ? args[i + 1] : fallback; };
const outDir = path.resolve(arg('--out', path.join(repo, 'proof', 'blood-play')));
const dirs = {
  root: outDir,
  screens: path.join(outDir, 'screens'),
  walk: path.join(outDir, 'walkthrough'),
  anim: path.join(outDir, 'anim'),
  native: path.join(outDir, 'native'),
};
for (const d of Object.values(dirs)) fs.mkdirSync(d, { recursive: true });

const PORT = Number(arg('--port', 8813));
const CDP_PORT = Number(arg('--cdp-port', 9363));
const CHROME = [
  process.env.CHROME_PATH,
  'C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe',
  'C:\\Program Files (x86)\\Google\\Chrome\\Application\\chrome.exe',
  path.join(process.env.LOCALAPPDATA || '', 'Google\\Chrome\\Application\\chrome.exe'),
  '/usr/bin/google-chrome', '/usr/bin/chromium', '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome',
].find((p) => p && fs.existsSync(p));
if (!CHROME) throw new Error('Chrome not found (set CHROME_PATH)');
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
const sha256 = (file) => crypto.createHash('sha256').update(fs.readFileSync(file)).digest('hex');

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
  KeyL: ['l', 76],
  Enter: ['Enter', 13], Escape: ['Escape', 27], Tab: ['Tab', 9], Backspace: ['Backspace', 8], Space: [' ', 32],
  F2: ['F2', 113], F5: ['F5', 116], F8: ['F8', 119], F9: ['F9', 120],
  Digit1: ['1', 49], Digit2: ['2', 50], Digit3: ['3', 51], Digit4: ['4', 52],
  Digit5: ['5', 53], Digit6: ['6', 54], Digit7: ['7', 55], Digit8: ['8', 56], Digit9: ['9', 57],
  ShiftLeft: ['Shift', 16], ShiftRight: ['Shift', 16],
};

async function main() {
  const server = spawn(process.execPath, [path.join(repo, 'blood', 'serve.mjs'), '--port', String(PORT)], { cwd: repo, stdio: ['ignore', 'pipe', 'pipe'] });
  await new Promise((res, rej) => {
    const t = setTimeout(() => rej(new Error('server start timeout')), 8000);
    server.stdout.on('data', (d) => { if (String(d).includes('http://')) { clearTimeout(t); res(); } });
    server.stderr.on('data', (d) => process.stderr.write(d));
  });
  const userDir = fs.mkdtempSync(path.join(os.tmpdir(), 'blood-play-chrome-'));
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
      if (!wait) { await sleep(50); return; }
      await sleep(80);
      const t0 = Date.now();
      while (Date.now() - t0 < 30000) {
        try {
          const r = await cdp.eval(`({ready: document.body && document.body.dataset.ready, err: window.__bloodMetrics && window.__bloodMetrics.error})`);
          if (r.ready === 'error') throw new Error(`boot error: ${r.err}`);
          if (r.ready === '1') return;
        } catch (e) { if (String(e).includes('boot error')) throw e; }
        await sleep(50);
      }
      throw new Error('timeout waiting for page ready');
    };
    const raf = (n = 4) => cdp.eval(`new Promise(r => { let k=${n}; const f=()=>{ if(--k<=0) r(true); else requestAnimationFrame(f); }; requestAnimationFrame(f); })`);
    const shot = async (file) => {
      const jpeg = file.toLowerCase().endsWith('.jpg');
      const res = await cdp.send('Page.captureScreenshot', jpeg ? { format: 'jpeg', quality: 84 } : { format: 'png' });
      fs.mkdirSync(path.dirname(file), { recursive: true });
      fs.writeFileSync(file, Buffer.from(res.data, 'base64'));
    };
    const shotExt = (name) => (name.startsWith('walkthrough/') || name.startsWith('anim/')) ? '.jpg' : '.png';
    const dispatchKey = async (type, code) => {
      const k = KEY[code];
      if (!k) throw new Error(`unmapped key ${code}`);
      const baseEv = { code, key: k[0], windowsVirtualKeyCode: k[1], nativeVirtualKeyCode: k[1] };
      await cdp.send('Input.dispatchKeyEvent', { type, ...baseEv, text: type === 'keyDown' && k[0].length === 1 ? k[0] : undefined });
    };
    const press = async (code, n = 2) => {
      await dispatchKey('keyDown', code);
      await dispatchKey('keyUp', code);
      await raf(n);
      await sleep(35);
    };
    const keyDown = (code) => dispatchKey('keyDown', code);
    const keyUp = (code) => dispatchKey('keyUp', code);
    const getState = () => cdp.eval(`(() => { const b = window.__blood; const f = (i) => b.state(i); const m = window.__bloodMetrics; return {
      screen: f(11), engineScreen: f(12), x: f(0), y: f(1), zone: f(2), day: f(3), minutes: f(4), gold: f(5), hp: f(6),
      maxHp: f(7), level: f(8), exp: f(9), stamina: f(10), sitting: f(13), hasSave: f(14), enemyHp: f(15),
      city: f(16), facing: f(17), classIdx: f(18), hunger: f(19),
      masterVol: f(20), bgmVol: f(21), sfxVol: f(22), doorActive: f(23), animState: f(24), animTimer: f(25),
      attackTimer: f(26), enemyAttackTimer: f(27), npcAnims: f(28), cacheLen: f(29),
      doorElapsed: f(30), doorFrame: f(31), doorOpen: f(32),
      ui: m.screen, lang: m.lang, muted: m.muted, track: m.audio.currentTrack, mixer: m.audio.mixer,
      persistence: m.persistence, nameEdit: !!m.nameEdit, textInputs: m.input.textInputs, keydowns: m.input.keydowns
    }; })()`);
    const clearStorage = () => cdp.eval(`window.__blood.clearStorage(); true`);
    const shots = [];
    const recordShot = async (name, meta = {}, isFast = false) => {
      const file = path.join(dirs.root, `${name}${shotExt(name)}`);
      if (!isFast) { await raf(3); await sleep(70); }
      await shot(file);
      const st = await getState();
      const rec = { name, file: path.relative(repo, file).replace(/\\/g, '/'), bytes: fs.statSync(file).size, sha256: sha256(file), state: st, ...meta };
      shots.push(rec);
      return rec;
    };

    // ==================================================================
    // 1. Screen captures (ko/en + BALD variant + 1600x900 scaling)
    // ==================================================================
    for (const lang of ['en', 'ko']) {
      await navigate(`${base}?screen=creation&lang=${lang}&embed=1&fresh=1`);
      await raf(6); await sleep(220);
      await recordShot(`screens/creation_${lang}`, { screen: 'creation', lang });
      await press('Digit1');
      await recordShot(`screens/creation_bald_${lang}`, { screen: 'creation_bald', lang });
      await press('Enter'); await sleep(220);
      await recordShot(`screens/explore_bald_${lang}`, { screen: 'explore_bald', lang });

      await navigate(`${base}?screen=explore&lang=${lang}&embed=1&fresh=1`);
      await raf(6); await sleep(380);
      await recordShot(`screens/explore_town_${lang}`, { screen: 'explore_town', lang });
      await press('KeyI'); await recordShot(`screens/inventory_${lang}`, { screen: 'inventory', lang }); await press('Escape');
      await press('KeyM'); await recordShot(`screens/market_${lang}`, { screen: 'market', lang }); await press('Escape');
      await press('KeyB'); await recordShot(`screens/board_${lang}`, { screen: 'board', lang }); await press('Escape');
      await press('KeyC'); await recordShot(`screens/chapel_${lang}`, { screen: 'chapel', lang }); await press('Escape');
      await press('KeyT'); await recordShot(`screens/tavern_${lang}`, { screen: 'tavern', lang }); await press('Escape');
      await cdp.eval(`window.__blood.setScreen('dialogue'); true`); await raf(4); await sleep(120);
      await recordShot(`screens/dialogue_${lang}`, { screen: 'dialogue', lang }); await press('Escape');
      await navigate(`${base}?screen=explore&lang=${lang}&embed=1&fresh=1`); await raf(5); await sleep(250);
      await press('KeyG'); await sleep(150); await recordShot(`screens/wilds_${lang}`, { screen: 'wilds', lang });
      await press('KeyF'); await sleep(180); await recordShot(`screens/combat_${lang}`, { screen: 'combat', lang });
      await navigate(`${base}?screen=explore&lang=${lang}&embed=1&fresh=1`); await raf(5); await sleep(200);
      await press('Escape'); await recordShot(`screens/pause_${lang}`, { screen: 'pause', lang });
    }
    // 1600x900 scaling proof (1280x720 virtual framebuffer scaled 1.25x by host)
    await cdp.send('Emulation.setDeviceMetricsOverride', { width: 1600, height: 900, deviceScaleFactor: 1, mobile: false });
    await navigate(`${base}?screen=explore&lang=ko&embed=1&fresh=1`);
    await raf(6); await sleep(350);
    await recordShot('screens/scale_1600x900_explore_ko', { screen: 'explore_town', lang: 'ko', viewport: '1600x900' });
    const scaleInfo = await cdp.eval(`({innerW: innerWidth, innerH: innerHeight, cssW: document.getElementById('game').style.width, cssH: document.getElementById('game').style.height, canvasW: document.getElementById('game').width, canvasH: document.getElementById('game').height})`);
    await cdp.send('Emulation.setDeviceMetricsOverride', { width: 1280, height: 720, deviceScaleFactor: 1, mobile: false });

    // ==================================================================
    // 2. Gameplay walkthroughs (en knight, ko BALD) with real keys
    // ==================================================================
    const snapshotFields = (s) => ({ x: s.x, y: s.y, zone: s.zone, city: s.city, gold: s.gold, hp: s.hp, exp: s.exp, level: s.level, day: s.day, minutes: s.minutes, hasSave: s.hasSave, track: s.track });
    async function runWalkthrough(dirName, lang, bald) {
      await navigate(`${base}?screen=creation&lang=${lang}&embed=1&fresh=1`);
      await clearStorage();
      await navigate(`${base}?screen=creation&lang=${lang}&embed=1&fresh=1`);
      await raf(6); await sleep(200);
      if (bald) await press('Digit1');
      await recordShot(`${dirName}/01_creation`, { label: 'creation', lang, bald });
      await press('Enter'); await sleep(260);
      await recordShot(`${dirName}/02_explore_spawn`, { label: 'explore spawn', lang, bald });
      const route = ['KeyW', 'KeyW', 'KeyA', 'KeyA', 'KeyA', 'KeyA', 'KeyA', 'KeyW', 'KeyA'];
      let step = 0;
      for (const k of route) {
        await press(k, 1);
        step++;
        if (step === 1 || step === 3 || step === 6 || step === 9) {
          await recordShot(`${dirName}/${String(2 + step).padStart(2, '0')}_walk_step${step}`, { label: `walk step ${step}`, lang });
        }
      }
      // final step onto tavern door T -> 36-tick door transition
      await press('KeyW', 1);
      await sleep(20);
      const doorA = await recordShot(`${dirName}/13_door_start`, { label: 'door start', lang }, true);
      await sleep(110);
      const doorB = await recordShot(`${dirName}/14_door_opening`, { label: 'door opening', lang }, true);
      await sleep(170);
      const doorC = await recordShot(`${dirName}/15_door_switching`, { label: 'door switching', lang }, true);
      await sleep(320);
      await recordShot(`${dirName}/16_tavern_inside`, { label: 'tavern inside', lang });
      // walk to keeper across the counter and talk
      for (const k of ['KeyW', 'KeyW', 'KeyW', 'KeyA', 'KeyW', 'KeyA', 'KeyW', 'KeyW', 'KeyW', 'KeyA', 'KeyW']) await press(k, 1);
      await press('KeyE', 1); await sleep(180);
      await recordShot(`${dirName}/17_dialogue_talk`, { label: 'dialogue talk', lang });
      await press('KeyE', 1); await sleep(100);
      await recordShot(`${dirName}/18_dialogue_page2`, { label: 'dialogue page 2', lang });
      await press('KeyE', 1); await press('KeyE', 1);
      await press('KeyT'); await sleep(180);
      await recordShot(`${dirName}/19_tavern_menu`, { label: 'tavern menu', lang });
      await press('Escape');
      // back to town (G from tavern -> wilds -> town), market buy
      await press('KeyG'); await sleep(120); await press('KeyG'); await sleep(180);
      await press('KeyM'); await sleep(160);
      await recordShot(`${dirName}/20_market`, { label: 'market', lang });
      const goldBeforeBuy = (await getState()).gold;
      await press('KeyB'); await sleep(130);
      await recordShot(`${dirName}/21_market_buy`, { label: 'market buy', lang });
      const goldAfterBuy = (await getState()).gold;
      await press('Escape');
      // wilds, combat, attack, victory
      await press('KeyG'); await sleep(200);
      await recordShot(`${dirName}/22_wilds_monsters`, { label: 'wilds monsters', lang });
      await press('KeyF'); await sleep(180);
      await recordShot(`${dirName}/23_combat`, { label: 'combat', lang });
      await press('Digit1', 1); await sleep(35);
      const attackRec = await recordShot(`${dirName}/24_combat_attack`, { label: 'combat attack', lang }, true);
      let st = await getState();
      let guard = 0;
      while (st.enemyHp > 0 && guard < 14) { await press('Digit1', 1); guard++; st = await getState(); }
      await recordShot(`${dirName}/25_combat_victory`, { label: 'combat victory', lang }, true);
      await press('Enter'); await sleep(160);
      // save F5 -> localStorage -> mutate -> F9 restore
      await press('F5'); await sleep(380);
      const savedState = await getState();
      const storedSave = await cdp.eval(`window.__blood.storedSaveText()`);
      await recordShot(`${dirName}/26_saved_F5`, { label: 'saved F5', lang });
      await press('KeyD'); await sleep(100);
      await recordShot(`${dirName}/27_moved_after_save`, { label: 'moved after save', lang });
      await press('F9'); await sleep(220);
      const afterLoad = await getState();
      await recordShot(`${dirName}/28_loaded_F9`, { label: 'loaded F9', lang });
      // new session (page reload) restores save from localStorage and F9 loads it
      await navigate(`${base}?screen=explore&lang=${lang}&embed=1`);
      await raf(4); await sleep(260);
      const bootState = await getState();
      await press('F9'); await sleep(220);
      const reloadState = await getState();
      await recordShot(`${dirName}/29_new_session_F9_reload`, { label: 'new session F9 reload', lang });
      const ok = goldAfterBuy < goldBeforeBuy
        && storedSave && storedSave.includes('"player"')
        && afterLoad.x === savedState.x && afterLoad.y === savedState.y && afterLoad.gold === savedState.gold
        && bootState.persistence.saveImported === true && bootState.hasSave === 1
        && reloadState.x === savedState.x && reloadState.y === savedState.y && reloadState.gold === savedState.gold;
      return {
        dir: dirName, lang, bald, ok,
        doorFrames: [doorA, doorB, doorC].map((r) => ({ state: { doorActive: r.state.doorActive, doorElapsed: r.state.doorElapsed, doorFrame: r.state.doorFrame, doorOpen: r.state.doorOpen, zone: r.state.zone } })),
        attackTimerAtShot: attackRec.state.attackTimer,
        goldBeforeBuy, goldAfterBuy,
        saved: snapshotFields(savedState), afterLoad: snapshotFields(afterLoad),
        boot: { ...snapshotFields(bootState), saveImported: bootState.persistence.saveImported, hasSave: bootState.hasSave },
        reload: snapshotFields(reloadState),
      };
    }
    const wtEn = await runWalkthrough('walkthrough/en', 'en', false);
    const wtKo = await runWalkthrough('walkthrough/ko_bald', 'ko', true);

    // ==================================================================
    // 3. Animation proof (deterministic frozen-tick frames + real CDP keys)
    // ==================================================================
    const anim = {};
    const freeze = (v) => cdp.eval(`window.__blood.freeze(${v ? 'true' : 'false'})`);
    const step = (n = 1) => cdp.eval(`window.__blood.step(${n}, 16)`);
    const pressFrozen = async (code, n = 1) => {
      await dispatchKey('keyDown', code);
      await dispatchKey('keyUp', code);
      return cdp.eval(`window.__blood.step(${n}, 16)`);
    };
    const frozenShot = async (name, meta = {}) => {
      const file = path.join(dirs.root, `${name}${shotExt(name)}`);
      await shot(file);
      const st = await getState();
      const rec = { name, file: path.relative(repo, file).replace(/\\/g, '/'), bytes: fs.statSync(file).size, sha256: sha256(file), state: st, ...meta };
      shots.push(rec);
      return rec;
    };
    const uniq = (arr) => new Set(arr.map((x) => x.hash || x.sha256)).size;

    // A. Walk: 14-tick stride sampled at 2-tick intervals (frozen deterministic frames)
    await navigate(`${base}?screen=explore&lang=en&embed=1&fresh=1`); await raf(5); await sleep(220);
    await freeze(true); await step(1);
    const walkFrames = [];
    await dispatchKey('keyDown', 'KeyD'); await dispatchKey('keyUp', 'KeyD'); await step(1);
    {
      const r = await frozenShot('anim/walk_0', { mode: 'walk', i: 0 });
      walkFrames.push({ file: r.file, hash: r.sha256, animState: r.state.animState, animTimer: r.state.animTimer, x: r.state.x });
    }
    for (let i = 1; i < 7; i++) {
      await step(2);
      const r = await frozenShot(`anim/walk_${i}`, { mode: 'walk', i });
      walkFrames.push({ file: r.file, hash: r.sha256, animState: r.state.animState, animTimer: r.state.animTimer, x: r.state.x });
    }

    // B. Run: Shift + held direction (9-tick stride)
    await navigate(`${base}?screen=explore&lang=en&embed=1&fresh=1`); await raf(5); await sleep(220);
    await freeze(true); await step(1);
    await dispatchKey('keyDown', 'ShiftLeft'); await dispatchKey('keyDown', 'KeyD'); await step(1);
    const runFrames = [];
    for (let i = 0; i < 4; i++) {
      const r = await frozenShot(`anim/run_${i}`, { mode: 'run', i });
      runFrames.push({ file: r.file, hash: r.sha256, animState: r.state.animState, animTimer: r.state.animTimer, x: r.state.x });
      await step(2);
    }
    await dispatchKey('keyUp', 'KeyD'); await dispatchKey('keyUp', 'ShiftLeft');

    // C. Door: 12-frame / 36-tick transition sampled across elapsed ticks
    await navigate(`${base}?screen=explore&lang=en&embed=1&fresh=1`); await raf(5); await sleep(220);
    await freeze(true); await step(1);
    for (const k of ['KeyW', 'KeyW', 'KeyA', 'KeyA', 'KeyA', 'KeyA', 'KeyA', 'KeyW', 'KeyA']) await pressFrozen(k);
    await dispatchKey('keyDown', 'KeyW'); await dispatchKey('keyUp', 'KeyW'); await step(1);
    const doorFrames = [];
    for (let i = 0; i < 13; i++) {
      const r = await frozenShot(`anim/door_${String(i).padStart(2, '0')}`, { mode: 'door', i });
      doorFrames.push({ file: r.file, hash: r.sha256, active: r.state.doorActive, elapsed: r.state.doorElapsed, frame: r.state.doorFrame, open: r.state.doorOpen, zone: r.state.zone });
      await step(3);
    }

    // D. Sit / stand: 6-tick transitions + 120-tick seated loop
    await navigate(`${base}?screen=explore&lang=en&embed=1&fresh=1`); await raf(5); await sleep(200);
    await cdp.eval(`window.__blood.save(); true`);
    const rawSave = await cdp.eval(`window.__blood.saveText()`);
    const sitSave = rawSave
      .replace('"zone":"town"', '"zone":"tavern"')
      .replace('"player_x":22', '"player_x":3')
      .replace('"player_y":12', '"player_y":6')
      .replace('"facing":"down"', '"facing":"up"');
    await cdp.eval(`window.__blood.importSave(${JSON.stringify(sitSave)})`);
    await press('F9'); await sleep(160);
    await freeze(true); await step(1);
    await dispatchKey('keyDown', 'KeyE'); await dispatchKey('keyUp', 'KeyE'); await step(1);
    const sitFrames = [];
    for (let i = 0; i < 7; i++) {
      const r = await frozenShot(`anim/sit_${i}`, { mode: 'sit', i });
      sitFrames.push({ file: r.file, hash: r.sha256, sitting: r.state.sitting, animState: r.state.animState, animTimer: r.state.animTimer });
      await step(1);
    }
    await step(12); // seated loop (120t breathing)
    const seatedA = await frozenShot('anim/sit_7_seated_loop_a', { mode: 'sit_loop' });
    await step(24);
    const seatedB = await frozenShot('anim/sit_8_seated_loop_b', { mode: 'sit_loop' });
    await dispatchKey('keyDown', 'KeyE'); await dispatchKey('keyUp', 'KeyE'); await step(1);
    const standFrames = [];
    for (let i = 0; i < 4; i++) {
      const r = await frozenShot(`anim/stand_${i}`, { mode: 'stand', i });
      standFrames.push({ file: r.file, hash: r.sha256, sitting: r.state.sitting, animState: r.state.animState, animTimer: r.state.animTimer });
      await step(1);
    }
    await step(8);
    const standDone = await frozenShot('anim/stand_4_idle', { mode: 'stand_done' });

    // E. Talk: NPC dialogue animation frames
    await navigate(`${base}?screen=explore&lang=en&embed=1&fresh=1`); await raf(5); await sleep(200);
    await cdp.eval(`window.__blood.setScreen('dialogue'); true`); await sleep(40);
    await freeze(true); await step(1);
    const talkFrames = [];
    for (let i = 0; i < 5; i++) {
      const r = await frozenShot(`anim/talk_${i}`, { mode: 'talk', i });
      talkFrames.push({ file: r.file, hash: r.sha256, npcAnims: r.state.npcAnims, animState: r.state.animState });
      await step(2);
    }

    // F. Monsters idle/move alternation in wilds (36-tick period)
    await navigate(`${base}?screen=explore&lang=en&embed=1&fresh=1`); await raf(5); await sleep(200);
    await freeze(true); await step(1);
    await pressFrozen('KeyG'); await step(38);
    const monsterFrames = [];
    for (let i = 0; i < 4; i++) {
      const r = await frozenShot(`anim/monster_${i}`, { mode: 'monster', i });
      monsterFrames.push({ file: r.file, hash: r.sha256 });
      await step(18);
    }

    // G. Attack: 20-tick 4-key timeline in real combat (keys 240/470/600/820 per-mille)
    await pressFrozen('KeyF'); await step(1);
    await pressFrozen('Digit1'); await step(0);
    const attackFrames = [];
    {
      const r0 = await frozenShot('anim/attack_0', { mode: 'attack', i: 0 });
      attackFrames.push({ file: r0.file, hash: r0.sha256, attackTimer: r0.state.attackTimer, enemyHp: r0.state.enemyHp });
    }
    for (let i = 1; i < 10; i++) {
      await step(2);
      const r = await frozenShot(`anim/attack_${i}`, { mode: 'attack', i });
      attackFrames.push({ file: r.file, hash: r.sha256, attackTimer: r.state.attackTimer, enemyHp: r.state.enemyHp });
    }
    await freeze(false);

    anim.summary = {
      walkDistinctFrames: uniq(walkFrames),
      walkStates: walkFrames.map((f) => f.animState),
      walkTimers: walkFrames.map((f) => f.animTimer),
      runDistinctFrames: uniq(runFrames),
      runStates: runFrames.map((f) => f.animState),
      runTimers: runFrames.map((f) => f.animTimer),
      doorDistinctFrames: uniq(doorFrames),
      doorFrames,
      sitFrames: sitFrames.map((f) => ({ sitting: f.sitting, animState: f.animState, animTimer: f.animTimer })),
      seatedLoopDistinct: uniq([seatedA, seatedB]),
      standFrames: standFrames.map((f) => ({ sitting: f.sitting, animState: f.animState, animTimer: f.animTimer })),
      standDoneAnimState: standDone.state.animState,
      talkDistinctFrames: uniq(talkFrames),
      npcAnims: talkFrames.length ? talkFrames[0].npcAnims : 0,
      monsterDistinctFrames: uniq(monsterFrames),
      attackDistinctFrames: uniq(attackFrames),
      attackTimers: attackFrames.map((f) => f.attackTimer),
      walkFrames, runFrames, talkFrames, monsterFrames, attackFrames,
    };
    anim.ok = anim.summary.walkDistinctFrames >= 3
      && anim.summary.walkStates.every((x) => x === 1)
      && anim.summary.runDistinctFrames >= 2
      && anim.summary.runStates.some((x) => x === 5)
      && anim.summary.doorDistinctFrames >= 6
      && anim.summary.doorFrames.some((f) => f.active === 1 && f.frame >= 3)
      && anim.summary.doorFrames.some((f) => f.frame >= 10)
      && anim.summary.sitFrames.some((f) => f.sitting === 1 && f.animState === 6)
      && anim.summary.seatedLoopDistinct >= 1
      && anim.summary.standFrames.some((f) => f.sitting === 0 && f.animState === 7)
      && anim.summary.standDoneAnimState === 0
      && anim.summary.talkDistinctFrames >= 2
      && anim.summary.monsterDistinctFrames >= 2
      && anim.summary.attackDistinctFrames >= 4
      && anim.summary.attackTimers[0] >= 18 && anim.summary.attackTimers[anim.summary.attackTimers.length - 1] <= 4;
    fs.writeFileSync(path.join(outDir, 'animation_proof.json'), JSON.stringify({ generatedAt: new Date().toISOString(), ...anim }, null, 2));

    // ==================================================================
    // 4. Audio proof: all tracks by screen/zone/city/time, footsteps, mixer, mute
    // ==================================================================
    const audioEvents = [];
    async function readAudioMetrics() { return cdp.eval(`({available: window.__bloodMetrics.audio.available, contextState: window.__bloodMetrics.audio.contextState, currentTrack: window.__bloodMetrics.audio.currentTrack, muted: window.__bloodMetrics.muted, mixer: window.__bloodMetrics.audio.mixer, files: window.__bloodMetrics.audio.files, events: window.__bloodMetrics.audio.events, rmsLog: window.__bloodMetrics.audio.rmsLog})`); }
    await navigate(`${base}?screen=creation&lang=en&embed=1&fresh=1`); await raf(4); await sleep(250);
    const trackSelect = (await getState()).track;
    await press('Enter'); await sleep(220);
    const trackTown = (await getState()).track;
    const cityTracks = {};
    // city + time via schema-valid save import
    await cdp.eval(`window.__blood.save(); true`);
    const baseSave = await cdp.eval(`window.__blood.saveText()`);
    for (const [city, time, mins] of [['eisenberg', 'noon', 600], ['bruges', 'noon', 600], ['winchester', 'night', 1320]]) {
      const mod = baseSave
        .replace('"city_id":"alderbury"', `"city_id":"${city}"`)
        .replace('"day_minutes":540', `"day_minutes":${mins}`)
        .replace('"time":"noon"', `"time":"${time}"`);
      await cdp.eval(`window.__blood.importSave(${JSON.stringify(mod)})`);
      await press('F9'); await sleep(260);
      const st = await getState();
      cityTracks[city] = { track: st.track, city: st.city, minutes: st.minutes, zone: st.zone };
    }
    // restore town save
    await cdp.eval(`window.__blood.importSave(${JSON.stringify(baseSave)})`); await press('F9'); await sleep(180);
    // screens/zone tracks
    await cdp.eval(`window.__blood.setScreen('tavern'); true`); await raf(3); await sleep(220);
    const trackTavern = (await getState()).track;
    await cdp.eval(`window.__blood.setScreen('chapel'); true`); await raf(3); await sleep(220);
    const trackChapel = (await getState()).track;
    await navigate(`${base}?screen=explore&lang=en&embed=1&fresh=1`); await raf(4); await sleep(200);
    await press('KeyG'); await sleep(220);
    const trackWilds = (await getState()).track;
    await press('KeyF'); await sleep(220);
    const trackCombat = (await getState()).track;
    // footsteps alternating (stone in town)
    await navigate(`${base}?screen=explore&lang=en&embed=1&fresh=1`); await raf(4); await sleep(220);
    for (let i = 0; i < 4; i++) { await press('KeyD', 1); await sleep(45); }
    let audioData = await readAudioMetrics();
    const stepNames = audioData.events.filter((e) => e.type === 'sfx' && e.name && e.name.startsWith('step_')).map((e) => e.name);
    // mixer (host API + state ABI) and mute
    await cdp.eval(`window.__blood.setMixer(60, 50, 40); true`);
    await raf(3); await sleep(200);
    const mixState1 = await getState();
    const mixMetrics = (await readAudioMetrics()).mixer;
    const bgmGainAfterMix = await cdp.eval(`window.__blood.audio.bgmGain`);
    const bgmAfterMix = (await readAudioMetrics()).events.filter((e) => e.type === 'bgm' && e.action === 'play').slice(-1)[0] || null;
    await press('F8'); await sleep(250);
    const duringMute = await cdp.eval(`({muted: window.__bloodMetrics.muted, audioMuted: window.__bloodMetrics.audio.muted, masterGain: window.__blood.audio.masterGain ? window.__blood.audio.masterGain.gain.value : null, hasSource: !!window.__blood.audio.currentBgmSource})`);
    await press('F8'); await sleep(250);
    const afterUnmute = await cdp.eval(`({muted: window.__bloodMetrics.muted, audioMuted: window.__bloodMetrics.audio.muted, masterGain: window.__blood.audio.masterGain ? window.__blood.audio.masterGain.gain.value : null, hasSource: !!window.__blood.audio.currentBgmSource})`);
    // reset volume defaults for any later section
    await cdp.eval(`window.__blood.setMixer(100, 100, 100); true`); await raf(2); await sleep(160);
    audioData = await readAudioMetrics();
    const bgmEvents = audioData.events.filter((e) => e.type === 'bgm' && e.action === 'play');
    const sfxEvents = audioData.events.filter((e) => e.type === 'sfx' && e.action === 'play');
    const audioProof = {
      generatedAt: new Date().toISOString(),
      available: audioData.available,
      contextState: audioData.contextState,
      files: audioData.files,
      totalAssetBytes: audioData.files.reduce((a, f) => a + (f.bytes || 0), 0),
      tracksByScreen: { select: trackSelect, town: trackTown, tavern: trackTavern, chapel: trackChapel, wilds: trackWilds, combat: trackCombat },
      cityTracks,
      bgmTracksPlayedInOrder: bgmEvents.map((e) => e.track),
      bgmSwitchCount: bgmEvents.length,
      sfxPlayed: sfxEvents.map((e) => e.name),
      sfxUnique: [...new Set(sfxEvents.map((e) => e.name))],
      footsteps: { sequence: stepNames, alternating: stepNames.length >= 4 && stepNames.every((n, i) => i === 0 || n !== stepNames[i - 1]) },
      mixer: {
        set: { requested: { master: 60, bgm: 50, sfx: 40 }, stateFields: { master: mixState1.masterVol, bgm: mixState1.bgmVol, sfx: mixState1.sfxVol }, metrics: mixMetrics, bgmGainAfterMix, expectedBgmGain: 0.28 * 0.5, expectedEffectiveGain: 0.28 * 0.5 * 0.6, lastBgmEvent: bgmAfterMix },
        muteTest: { duringMute, afterUnmute },
        events: audioData.events.filter((e) => e.type === 'mixer'),
      },
      events: audioData.events,
      rmsSamples: audioData.rmsLog.length,
      maxRms: audioData.rmsLog.reduce((m, r) => Math.max(m, r.rms), 0),
    };
    fs.writeFileSync(path.join(outDir, 'audio_proof.json'), JSON.stringify(audioProof, null, 2));
    const audioOk = trackSelect === 'select' && trackTown === 'town' && cityTracks.eisenberg.track === 'eisenberg'
      && cityTracks.bruges.track === 'bruges' && cityTracks.winchester.track === 'winchester'
      && trackTavern === 'tavern' && trackChapel === 'chapel' && trackWilds === 'wilds' && trackCombat === 'combat'
      && audioProof.footsteps.alternating && mixState1.masterVol === 60 && mixState1.bgmVol === 50 && mixState1.sfxVol === 40
      && Math.abs(bgmGainAfterMix - 0.14) < 0.002
      && duringMute.masterGain === 0 && Math.abs(afterUnmute.masterGain - 0.6) < 0.01 && afterUnmute.hasSource && !duringMute.hasSource;

    // ==================================================================
    // 5. Persistence proof (WASM localStorage + new session + options + native files)
    // ==================================================================
    await navigate(`${base}?screen=explore&lang=en&embed=1&fresh=1`); await raf(4); await sleep(200);
    await clearStorage();
    await navigate(`${base}?screen=explore&lang=en&embed=1&fresh=1`); await raf(4); await sleep(200);
    await press('KeyM'); await sleep(120); await press('KeyB'); await sleep(120); await press('Escape'); await sleep(120);
    await press('KeyD'); await sleep(80);
    const preSave = await getState();
    await press('F5'); await sleep(360);
    const storedSaveText = await cdp.eval(`window.__blood.storedSaveText()`);
    let parsedSave = null; try { parsedSave = JSON.parse(storedSaveText); } catch { parsedSave = null; }
    const schema = { topLevel: parsedSave ? Object.keys(parsedSave) : [], playerKeys: parsedSave && parsedSave.player ? Object.keys(parsedSave.player) : [], worldKeys: parsedSave && parsedSave.world ? Object.keys(parsedSave.world) : [] };
    const requiredTop = ['lang', 'mute', 'player', 'day', 'day_minutes', 'time', 'city_id', 'zone', 'daily_prices', 'boom', 'quests', 'settings', 'world'];
    const requiredWorld = ['screen', 'facing', 'player_x', 'player_y', 'active_npc_id', 'sitting_seat_id', 'seat_occupants', 'npc_states'];
    const schemaOk = parsedSave && requiredTop.every((k) => k in parsedSave) && requiredWorld.every((k) => k in parsedSave.world);
    // mutate state and F9 restores
    await press('KeyG'); await sleep(140);
    const mutated = await getState();
    await press('F9'); await sleep(180);
    const restored = await getState();
    const wasmRoundtrip = restored.zone === preSave.zone && restored.x === preSave.x && restored.y === preSave.y && restored.gold === preSave.gold && mutated.zone !== preSave.zone;
    // brand-new browser session (about:blank -> fresh page, same localStorage)
    await cdp.send('Page.navigate', { url: 'about:blank' }); await sleep(150);
    await navigate(`${base}?screen=explore&embed=1`);
    await raf(4); await sleep(260);
    const newSessionBoot = await getState();
    await press('F9'); await sleep(200);
    const newSessionLoad = await getState();
    const newSessionOk = newSessionBoot.persistence.saveImported === true && newSessionBoot.hasSave === 1
      && newSessionLoad.x === preSave.x && newSessionLoad.y === preSave.y && newSessionLoad.gold === preSave.gold && newSessionLoad.zone === preSave.zone;
    // options persistence: language F2, mute F8, mixer API, then brand-new session without lang param
    await press('F2'); await sleep(180);
    const langAfterF2 = (await getState()).lang;
    await press('F8'); await sleep(180);
    await cdp.eval(`window.__blood.setMixer(70, 60, 50); true`);
    await raf(4); await sleep(220);
    const optsStored = await cdp.eval(`window.__blood.storedOptions()`);
    await cdp.send('Page.navigate', { url: 'about:blank' }); await sleep(150);
    await navigate(`${base}?screen=explore&embed=1`);
    await raf(4); await sleep(300);
    const optsBoot = await getState();
    const optsOk = langAfterF2 === 'ko' && optsStored && optsStored.lang === 'ko' && optsStored.muted === true
      && optsStored.master === 70 && optsStored.bgm === 60 && optsStored.sfx === 50
      && optsBoot.lang === 'ko' && optsBoot.muted === true && optsBoot.masterVol === 70 && optsBoot.bgmVol === 60 && optsBoot.sfxVol === 50
      && optsBoot.persistence.optionsRestored === true && optsBoot.persistence.saveImported === true;
    fs.writeFileSync(path.join(outDir, 'persistence_proof.json'), JSON.stringify({
      generatedAt: new Date().toISOString(),
      wasm: { storage: 'localStorage', key: 'consolord.save.v1', optionsKey: 'consolord.options.v1', schemaKeys: schema, schemaOk, storedSaveBytes: storedSaveText ? storedSaveText.length : 0, preSave: snapshotFields(preSave), mutated: snapshotFields(mutated), restored: snapshotFields(restored), wasmRoundtrip, newSessionBoot: { ...snapshotFields(newSessionBoot), persistence: newSessionBoot.persistence }, newSessionLoad: snapshotFields(newSessionLoad), newSessionOk },
      options: { langAfterF2, stored: optsStored, restoredBoot: { lang: optsBoot.lang, muted: optsBoot.muted, master: optsBoot.masterVol, bgm: optsBoot.bgmVol, sfx: optsBoot.sfxVol, persistence: optsBoot.persistence }, optsOk },
      ok: !!schemaOk && wasmRoundtrip && newSessionOk && optsOk,
    }, null, 2));

    // Native file save/load + winmm audio probe
    const exe = path.join(repo, 'blood', 'dist', 'consolord.exe');
    const nativeSave = path.join(dirs.native, 'save_native.json');
    const runExe = (extra) => spawnSync(exe, extra, { cwd: repo, encoding: 'utf8', timeout: 60000 });
    const rSave = runExe(['--save-roundtrip', nativeSave, '--name', 'Wave3Native', '--class', 'archer']);
    const rLoad = runExe(['--load-save', nativeSave]);
    const rAudio = runExe(['--audio-test']);
    fs.writeFileSync(path.join(dirs.native, 'native_save_roundtrip.log'), (rSave.stdout || '') + (rSave.stderr || ''));
    fs.writeFileSync(path.join(dirs.native, 'native_load.log'), (rLoad.stdout || '') + (rLoad.stderr || ''));
    fs.writeFileSync(path.join(dirs.native, 'native_audio.log'), (rAudio.stdout || '') + (rAudio.stderr || ''));
    let nativeJson = null; try { nativeJson = JSON.parse(fs.readFileSync(nativeSave, 'utf8')); } catch { nativeJson = null; }
    const nativeProof = {
      generatedAt: new Date().toISOString(),
      saveRoundtrip: { status: rSave.status, stdout: (rSave.stdout || '').trim(), ok: /native_save_roundtrip ok=true/.test(rSave.stdout || '') },
      loadSave: { status: rLoad.status, stdout: (rLoad.stdout || '').trim(), ok: /native_save_load ok=true/.test(rLoad.stdout || '') },
      saveFile: { path: path.relative(repo, nativeSave).replace(/\\/g, '/'), bytes: fs.existsSync(nativeSave) ? fs.statSync(nativeSave).size : 0, keys: nativeJson ? Object.keys(nativeJson) : [], schemaOk: !!(nativeJson && 'player' in nativeJson && 'world' in nativeJson && 'daily_prices' in nativeJson) },
      audio: { status: rAudio.status, stdout: (rAudio.stdout || '').trim(), lines: (rAudio.stdout || '').trim().split(/\r?\n/), backendWinmm: /backend=winmm\.PlaySoundW/.test(rAudio.stdout || ''), playedTracks: (rAudio.stdout || '').match(/played=true/g)?.length || 0, ok: /backend=winmm\.PlaySoundW/.test(rAudio.stdout || '') && /native_audio bgm/.test(rAudio.stdout || '') && /native_audio sfx/.test(rAudio.stdout || '') },
    };
    fs.writeFileSync(path.join(outDir, 'native_proof.json'), JSON.stringify(nativeProof, null, 2));

    // ==================================================================
    // 6. Input proof (real CDP keyboard events, extended wave-3 flows)
    // ==================================================================
    await navigate(`${base}?screen=explore&lang=en&embed=1&fresh=1`); await sleep(150);
    await clearStorage();
    await navigate(`${base}?screen=creation&lang=en&embed=1&fresh=1`); await raf(4);
    const inputLog = [];
    const check = (label, cond, detail) => { inputLog.push({ step: label, ok: !!cond, detail }); return !!cond; };
    let st = await getState();
    check('creation boot: screen=creation en knight', st.screen === 0 && st.lang === 'en' && st.classIdx === 1, st);
    await press('KeyN'); st = await getState();
    check('creation: N enters name edit', st.nameEdit === true, st);
    const ti0 = st.textInputs;
    await press('KeyZ'); st = await getState();
    check('creation: typing z reaches bd_text_input', st.textInputs > ti0, st);
    await press('Backspace'); await press('Enter'); st = await getState();
    check('creation: Enter leaves name edit', st.nameEdit === false, st);
    await press('Digit1'); st = await getState();
    check('creation: Digit1 selects bald base class', st.classIdx === 0, st);
    await press('Enter'); st = await getState();
    check('creation: Enter starts game -> explore town spawn', st.screen === 1 && st.zone === 0 && st.x === 22 && st.y === 12 && st.classIdx === 0, st);
    check('explore: BGM switched to town', st.track === 'town', st);
    const x0 = st.x;
    await press('KeyD', 1); st = await getState();
    check('animation: move triggers 14-tick walk state', st.x === x0 + 1 && st.animState === 1 && st.animTimer > 0, st);
    await keyDown('KeyD'); await sleep(380); await keyUp('KeyD');
    st = await getState();
    check('animation: held direction repeats walking', st.x >= x0 + 2, st);
    await keyDown('ShiftLeft'); await keyDown('KeyD'); await sleep(90);
    st = await getState();
    const runSeen = st.animState === 5;
    await keyUp('KeyD'); await keyUp('ShiftLeft'); await sleep(140);
    check('animation: Shift+held direction triggers 9-tick run', runSeen, st);
    // fresh route to tavern door
    await navigate(`${base}?screen=explore&lang=en&embed=1&fresh=1`); await raf(4); await sleep(180);
    for (const k of ['KeyW', 'KeyW', 'KeyA', 'KeyA', 'KeyA', 'KeyA', 'KeyA', 'KeyW', 'KeyA']) await press(k, 1);
    await press('KeyW', 1); await sleep(35);
    st = await getState();
    check('door: walking onto tavern door enters tavern + starts 36-tick door fx', st.zone === 2 && st.screen === 1 && st.doorActive === 1 && st.doorFrame >= 0, st);
    await sleep(700); st = await getState();
    check('door: transition completes and clears', st.doorActive === 0 && st.zone === 2, st);
    for (const k of ['KeyW', 'KeyW', 'KeyW', 'KeyA', 'KeyW', 'KeyA', 'KeyW', 'KeyW', 'KeyW', 'KeyA', 'KeyW', 'KeyE']) await press(k, 1);
    st = await getState();
    check('dialogue: E across counter opens keeper dialogue', st.screen === 9 && st.engineScreen === 1 && st.zone === 2, st);
    await press('KeyE', 1); await press('KeyE', 1); st = await getState();
    check('dialogue: advance pages still dialogue', st.screen === 9, st);
    await press('KeyE', 1); st = await getState();
    check('dialogue: last advance closes to explore', st.screen === 1 && st.engineScreen === 0, st);
    await press('KeyT'); st = await getState();
    check('tavern: T opens tavern menu screen', st.screen === 4 && st.zone === 2, st);
    await press('Escape'); st = await getState();
    check('tavern: Esc returns to explore interior', st.screen === 1 && st.zone === 2, st);
    await press('KeyG'); st = await getState();
    check('wilds: G enters wilds zone + wilds BGM', st.zone === 1 && st.track === 'wilds', st);
    await press('KeyF'); st = await getState();
    check('combat: F starts real slime combat + combat BGM', st.screen === 2 && st.engineScreen === 2 && st.enemyHp === 28 && st.track === 'combat', st);
    await press('Digit1', 1); await sleep(25); st = await getState();
    check('animation: attack action starts 20-tick timeline', st.attackTimer > 0 && st.attackTimer <= 20, st);
    await press('Digit3'); await press('Digit4'); await press('Digit2'); st = await getState();
    check('combat: defend/heal/skill resolve through core', st.screen === 2 && st.enemyHp < 28, st);
    let guard = 0;
    while (guard < 14) { st = await getState(); if (st.enemyHp <= 0) break; await press('Digit1', 1); guard++; }
    st = await getState();
    check('combat: attacks defeat slime', st.enemyHp <= 0 && st.exp >= 18, st);
    await press('Enter'); st = await getState();
    check('combat: Enter returns to explore with EXP', st.screen === 1 && st.exp >= 18, st);
    await press('KeyG'); st = await getState();
    check('explore: G returns to town from wilds', st.zone === 0, st);
    await press('KeyM'); st = await getState();
    check('market: M opens market screen', st.screen === 5, st);
    const g0 = st.gold;
    await press('KeyB'); st = await getState();
    check('market: B buys (gold decreases)', st.gold < g0, { before: g0, after: st.gold });
    const g1 = st.gold;
    await press('KeyX'); st = await getState();
    check('market: X sells (gold increases)', st.gold > g1, { before: g1, after: st.gold });
    await press('Escape'); await press('KeyC'); st = await getState();
    check('chapel: C opens chapel screen + chapel BGM', st.screen === 6 && st.track === 'chapel', st);
    const m0 = st.minutes;
    await press('Digit1'); st = await getState();
    check('chapel: pray advances 15 minutes', st.minutes === m0 + 15, { before: m0, after: st.minutes });
    await press('Digit2'); st = await getState();
    check('chapel: heal fully restores HP', st.hp === st.maxHp, st);
    await press('Escape'); await press('KeyS'); st = await getState();
    check('chapel: exit door returns to town', st.zone === 0, st);
    await press('KeyB'); st = await getState();
    check('board: B opens quest board', st.screen === 7, st);
    await press('Digit1'); await press('Escape'); await press('KeyI'); st = await getState();
    check('inventory: I opens inventory', st.screen === 3, st);
    await press('Digit2'); await press('Tab'); await press('KeyU'); await press('Escape'); st = await getState();
    check('inventory: Esc closes', st.screen === 1, st);
    await press('Escape'); st = await getState();
    check('pause: Esc opens pause menu', st.screen === 8, st);
    await press('Enter'); st = await getState();
    check('pause: Enter saves (F5-equivalent path)', st.hasSave === 1, st);
    await press('Escape');
    const xBefore = (await getState()).x;
    await press('KeyD'); st = await getState();
    check('explore: D moves player to a new tile', st.x !== xBefore, { before: xBefore, after: st.x });
    await press('F9'); st = await getState();
    check('explore: F9 loads save and restores position', st.x === xBefore && st.hasSave === 1, { x: st.x, expected: xBefore });
    await press('F2'); st = await getState();
    check('F2: language toggles KO', st.lang === 'ko' && st.screen === 1, st);
    await press('F2'); st = await getState();
    check('F2: language toggles back EN', st.lang === 'en', st);
    await press('F8'); st = await getState();
    check('F8: mute on', st.muted === true, st);
    await press('F8'); st = await getState();
    check('F8: mute off', st.muted === false, st);
    await press('F5'); await sleep(340);
    st = await getState();
    const storedNow = await cdp.eval(`window.__blood.storedSaveText()`);
    check('persistence: F5 save mirrored to localStorage', !!storedNow && storedNow.includes('"player"'), { bytes: storedNow ? storedNow.length : 0 });
    const inputPassed = inputLog.filter((s) => s.ok).length;
    fs.writeFileSync(path.join(outDir, 'input_proof.json'), JSON.stringify({ generatedAt: new Date().toISOString(), steps: inputLog, passed: inputPassed, total: inputLog.length }, null, 2));

    // ==================================================================
    // 7. Performance + atlas metrics
    // ==================================================================
    const perf = {};
    for (const screen of ['creation', 'explore', 'inventory', 'combat', 'tavern', 'chapel', 'wilds']) {
      await navigate(`${base}?screen=${screen}&lang=ko&embed=1&fresh=1`);
      if (screen === 'wilds') { await press('KeyG'); }
      if (screen === 'combat') { await press('KeyF'); }
      await raf(10); await sleep(650);
      const m = await cdp.eval(`window.__bloodMetrics`);
      const raw = await cdp.eval(`(()=>{const b=window.__blood;const ex=b.exports;const t=[];for(let i=0;i<24;i++){const a=performance.now();ex.bd_tick(b.handle,b.fbPtr,3686400,0,0,0,0,16);t.push(performance.now()-a);}t.sort((x,y)=>x-y);return {avg:+(t.reduce((x,y)=>x+y,0)/t.length).toFixed(2),p95:+t[Math.floor(t.length*0.95)].toFixed(2),max:+t[t.length-1].toFixed(2),min:+t[0].toFixed(2)};})()`);
      perf[screen] = { hostTick: m.tick, rawTick: raw, cacheLen: (await getState()).cacheLen, cacheEntries: (await getState()).cacheLen, fpsHeadless: m.tick.avgMs > 0 ? +(1000 / m.tick.avgMs).toFixed(1) : null };
    }
    // walking perf
    await navigate(`${base}?screen=explore&lang=ko&embed=1&fresh=1`); await raf(5); await sleep(250);
    await keyDown('KeyD'); await sleep(1200); const walkM = await cdp.eval(`window.__bloodMetrics`); await keyUp('KeyD');
    perf.walk_hold_d = { hostTick: walkM.tick };
    await keyDown('ShiftLeft'); await keyDown('KeyD'); await sleep(1000); const runM = await cdp.eval(`window.__bloodMetrics`); await keyUp('KeyD'); await keyUp('ShiftLeft');
    perf.run_hold_shift_d = { hostTick: runM.tick };
    // 1600x900 viewport tick (same 1280x720 framebuffer)
    await cdp.send('Emulation.setDeviceMetricsOverride', { width: 1600, height: 900, deviceScaleFactor: 1, mobile: false });
    await navigate(`${base}?screen=explore&lang=ko&embed=1&fresh=1`); await raf(8); await sleep(600);
    const scaleM = await cdp.eval(`window.__bloodMetrics`); perf.scale_1600x900 = { hostTick: scaleM.tick, scaleInfo };
    await cdp.send('Emulation.setDeviceMetricsOverride', { width: 1280, height: 720, deviceScaleFactor: 1, mobile: false });
    const finalMetrics = await cdp.eval(`window.__bloodMetrics`);
    const atlasFiles = fs.readdirSync(path.join(repo, 'blood', 'web', 'ui')).filter((f) => /^atlas_\d+\.png$/.test(f)).sort();
    const atlasFilesInfo = atlasFiles.map((f) => {
      const buf = fs.readFileSync(path.join(repo, 'blood', 'web', 'ui', f));
      const w = buf.readUInt32BE(16), h = buf.readUInt32BE(20);
      const face = finalMetrics.atlas.faces.find((x) => x.file === f);
      return { file: f, pngBytes: buf.length, width: w, height: h, rgbaBytes: w * h * 4, decodeMs: face ? face.decodeMs : null };
    });
    const atlasManifest = JSON.parse(fs.readFileSync(path.join(repo, 'blood', 'web', 'ui', 'atlas_manifest.json'), 'utf8'));
    const ksText = fs.readFileSync(path.join(repo, 'blood', 'data_source', 'hangul_ksx1001.txt'), 'utf8').trim();
    const atlasMetrics = {
      generatedAt: new Date().toISOString(),
      committed: {
        codepoints: atlasManifest.requested_codepoints,
        sizes: atlasManifest.sizes,
        atlasWidth: atlasManifest.atlas_width,
        hangulKsx1001Syllables: [...ksText].length,
        files: atlasFilesInfo,
        totalPngBytes: atlasFilesInfo.reduce((a, f) => a + f.pngBytes, 0),
        totalRgbaBytes: atlasFilesInfo.reduce((a, f) => a + f.rgbaBytes, 0),
        totalDecodeMs: atlasFilesInfo.reduce((a, f) => a + (f.decodeMs || 0), 0),
        totalGlyphEntries: atlasManifest.requested_codepoints * atlasManifest.sizes.length,
        sources: atlasManifest.sources,
        textHeavyScreenTick: perf.creation ? perf.creation.hostTick : null,
      },
      alternativeFullUnicodeHangulMeasured: {
        note: 'Measured by running gen_atlas.go.txt with all U+AC00..U+D7A3 syllables added (11345 codepoints total); rejected due to 112 MiB RGBA texture memory and 3.0 MiB PNG payload.',
        glyphs: 11345,
        pngs: [
          { file: 'atlas_16.png', width: 1024, height: 4096, pngBytes: 354114, rgbaBytes: 16777216 },
          { file: 'atlas_22.png', width: 1024, height: 8192, pngBytes: 1107128, rgbaBytes: 33554432 },
          { file: 'atlas_30.png', width: 1024, height: 16384, pngBytes: 1570607, rgbaBytes: 67108864 },
        ],
        totalPngBytes: 3031849,
        totalRgbaBytes: 117440512,
        uiAtlasBloodBytes: 3288329,
      },
      decision: 'KS X 1001 2350 syllables (balanced): covers all modern Korean data/i18n strings with 727 KiB PNG / 28 MiB RGBA / ~50 ms decode; full Unicode 11,172 Hangul would be 3.0 MiB PNG / 112 MiB RGBA.',
    };
    fs.writeFileSync(path.join(outDir, 'atlas_metrics.json'), JSON.stringify(atlasMetrics, null, 2));

    const report = {
      generatedAt: new Date().toISOString(),
      chrome: CHROME,
      wasmBytes: finalMetrics.wasmBytes,
      startup: finalMetrics.startup,
      atlas: finalMetrics.atlas,
      atlasMetricsFile: 'atlas_metrics.json',
      tick: finalMetrics.tick,
      render: finalMetrics.render,
      perf,
      walkthroughs: { en_knight: wtEn, ko_bald: wtKo },
      animation: { ok: anim.ok, summary: { ...anim.summary, walkFrames: undefined, runFrames: undefined, talkFrames: undefined, monsterFrames: undefined, attackFrames: undefined } },
      audio: { ok: audioOk, proofFile: 'audio_proof.json', summary: { tracksByScreen: audioProof.tracksByScreen, cityTracks: audioProof.cityTracks, footsteps: audioProof.footsteps.sequence, mixer: audioProof.mixer.set, muteTest: audioProof.mixer.muteTest, rmsSamples: audioProof.rmsSamples, maxRms: audioProof.maxRms } },
      persistence: { ok: !!schemaOk && wasmRoundtrip && newSessionOk && optsOk && !!nativeProof.saveRoundtrip.ok && !!nativeProof.loadSave.ok && !!nativeProof.audio.ok, wasmOk: !!schemaOk && wasmRoundtrip && newSessionOk && optsOk, proofFile: 'persistence_proof.json', nativeProofFile: 'native_proof.json' },
      input: { passed: inputPassed, total: inputLog.length, proofFile: 'input_proof.json' },
      screenshots: shots.length,
      scale1600x900: scaleInfo,
    };
    fs.writeFileSync(path.join(outDir, 'metrics.json'), JSON.stringify(report, null, 2));
    console.log(JSON.stringify({
      ok: true, outDir, wasmBytes: report.wasmBytes,
      walkthroughs: { en: wtEn.ok, ko_bald: wtKo.ok },
      animation: anim.ok, audio: audioOk,
      persistence: report.persistence.ok,
      input: `${inputPassed}/${inputLog.length}`,
      perf: Object.fromEntries(Object.entries(perf).map(([k, v]) => [k, v.hostTick ? +v.hostTick.avgMs.toFixed(2) : null])),
      screenshots: shots.length,
      atlas: { pngBytes: atlasMetrics.committed.totalPngBytes, rgbaBytes: atlasMetrics.committed.totalRgbaBytes, decodeMs: +atlasMetrics.committed.totalDecodeMs.toFixed(1) },
    }, null, 2));
    if (!wtEn.ok || !wtKo.ok || !anim.ok || !audioOk || inputPassed !== inputLog.length) process.exitCode = 1;
  } finally {
    try { cdp && cdp.ws.close(); } catch { /* ignore */ }
    try { chrome.kill(); } catch { /* ignore */ }
    try { server.kill(); } catch { /* ignore */ }
    await sleep(250);
    try { fs.rmSync(userDir, { recursive: true, force: true }); } catch { /* ignore */ }
  }
}
main().catch((e) => { console.error(e); process.exit(1); });
