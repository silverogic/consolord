// Minimal Chrome DevTools Protocol helper (no npm deps; Node 22 global WebSocket).
// Used by offline atlas generation and headless proof probes (screenshot/metrics).
import { spawn } from 'node:child_process';
import { mkdtempSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';

export const CHROME = process.env.CHROME_PATH || 'C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe';

export async function launchChrome({ port = 9333, extraArgs = [], userDataDir } = {}) {
  const dir = userDataDir || mkdtempSync(join(tmpdir(), 'blood-cdp-'));
  const args = [
    '--headless=new',
    '--disable-gpu',
    '--no-first-run',
    '--no-default-browser-check',
    '--disable-extensions',
    '--hide-scrollbars',
    '--autoplay-policy=no-user-gesture-required',
    `--remote-debugging-port=${port}`,
    `--user-data-dir=${dir}`,
    ...extraArgs,
    'about:blank',
  ];
  const proc = spawn(CHROME, args, { stdio: ['ignore', 'ignore', 'pipe'] });
  let stderr = '';
  proc.stderr.on('data', (d) => { stderr += d.toString(); });
  const deadline = Date.now() + 15000;
  let version = null;
  while (Date.now() < deadline) {
    try {
      const r = await fetch(`http://127.0.0.1:${port}/json/version`);
      if (r.ok) { version = await r.json(); break; }
    } catch {}
    await new Promise((r) => setTimeout(r, 100));
  }
  if (!version) {
    proc.kill();
    throw new Error(`Chrome DevTools endpoint did not start: ${stderr.slice(0, 500)}`);
  }
  // Find the initial page target.
  let page = null;
  const deadline2 = Date.now() + 8000;
  while (Date.now() < deadline2) {
    const list = await (await fetch(`http://127.0.0.1:${port}/json/list`)).json();
    page = list.find((t) => t.type === 'page');
    if (page) break;
    await new Promise((r) => setTimeout(r, 100));
  }
  if (!page) { proc.kill(); throw new Error('no page target'); }
  const ws = new WebSocket(page.webSocketDebuggerUrl);
  await new Promise((resolve, reject) => {
    ws.addEventListener('open', resolve, { once: true });
    ws.addEventListener('error', (e) => reject(new Error('ws error: ' + (e.message || 'unknown'))), { once: true });
  });
  let nextId = 1;
  const pending = new Map();
  const events = new Map();
  ws.addEventListener('message', (ev) => {
    const msg = JSON.parse(ev.data);
    if (msg.id && pending.has(msg.id)) {
      const { resolve, reject } = pending.get(msg.id);
      pending.delete(msg.id);
      if (msg.error) reject(new Error(`CDP ${msg.error.message || JSON.stringify(msg.error)}`));
      else resolve(msg.result);
    } else if (msg.method) {
      const list = events.get(msg.method) || [];
      events.set(msg.method, []);
      for (const fn of list) fn(msg.params);
    }
  });
  const send = (method, params = {}) => new Promise((resolve, reject) => {
    const id = nextId++;
    pending.set(id, { resolve, reject });
    ws.send(JSON.stringify({ id, method, params }));
  });
  const waitEvent = (method, timeoutMs = 15000) => new Promise((resolve, reject) => {
    const list = events.get(method) || [];
    const timer = setTimeout(() => reject(new Error(`timeout waiting for ${method}`)), timeoutMs);
    const fn = (params) => { clearTimeout(timer); resolve(params); };
    list.push(fn);
    events.set(method, list);
  });
  const evaluate = async (expression, { awaitPromise = true, returnByValue = true } = {}) => {
    const res = await send('Runtime.evaluate', { expression, awaitPromise, returnByValue });
    if (res.exceptionDetails) {
      throw new Error('evaluate exception: ' + (res.exceptionDetails.exception?.description || res.exceptionDetails.text));
    }
    return res.result?.value;
  };
  const close = async () => {
    try { ws.close(); } catch {}
    try { proc.kill(); } catch {}
    if (!userDataDir) { try { rmSync(dir, { recursive: true, force: true }); } catch {} }
  };
  return { proc, send, waitEvent, evaluate, close, version };
}
