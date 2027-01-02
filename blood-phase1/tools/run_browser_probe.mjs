// Headless-Chrome proof runner for the Blood Phase 1A Korean text + audio probe.
// Serves proof/blood-phase1/web, runs the demo, captures:
//   korean_text_screenshot.png (canvas 1600x900), demo_page.png (full page),
//   metrics.json, screenshot_metrics.json, audio_probe_log.txt, audio_probe.html
// Usage: node tools/run_browser_probe.mjs <proofDir> [audioSeconds]
import { spawn } from 'node:child_process';
import { readFileSync, writeFileSync, existsSync } from 'node:fs';
import { dirname, join, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import { launchChrome } from './chrome_cdp.mjs';

const here = dirname(fileURLToPath(import.meta.url));
const proofDir = resolve(process.argv[2] || join(here, '..', '..', 'proof', 'blood-phase1'));
const audioSeconds = Number(process.argv[3] || 9.2);
const webRoot = join(proofDir, 'web');
const port = 8771;

if (!existsSync(join(webRoot, 'blood_phase1.wasm'))) {
  console.error('missing proof web wasm; run build.ps1 first:', join(webRoot, 'blood_phase1.wasm'));
  process.exit(2);
}

const server = spawn(process.execPath, [join(here, '..', 'serve.mjs'), '--port', String(port), '--root', webRoot], {
  stdio: ['ignore', 'pipe', 'pipe'],
});
async function waitServer() {
  const deadline = Date.now() + 8000;
  while (Date.now() < deadline) {
    try {
      const r = await fetch(`http://127.0.0.1:${port}/`);
      if (r.ok) return;
    } catch {}
    await new Promise((r) => setTimeout(r, 100));
  }
  throw new Error('demo server did not start');
}

let chrome;
try {
  await waitServer();
  chrome = await launchChrome({ port: 9371, extraArgs: ['--window-size=1700,1300'] });
  await chrome.send('Page.enable');
  await chrome.send('Runtime.enable');
  const loaded = chrome.waitEvent('Page.loadEventFired');
  await chrome.send('Page.navigate', { url: `http://127.0.0.1:${port}/` });
  await loaded;

  // Wait for boot + first frames (or surface page error)
  const deadline = Date.now() + 20000;
  let ready = false;
  while (Date.now() < deadline) {
    const state = await chrome.evaluate(`({ready: !!window.__phase1Ready, err: window.__phase1Error || null})`);
    if (state.err) throw new Error('page error: ' + state.err);
    if (state.ready) { ready = true; break; }
    await new Promise((r) => setTimeout(r, 150));
  }
  if (!ready) throw new Error('page did not become ready');

  // Text metrics + screenshot (canvas pixels extracted directly = exact framebuffer)
  const metrics = await chrome.evaluate(`window.__collectMetrics()`);
  const canvasDataUrl = await chrome.evaluate(`document.getElementById('game').toDataURL('image/png')`);
  const png = Buffer.from(canvasDataUrl.split(',')[1], 'base64');
  writeFileSync(join(proofDir, 'korean_text_screenshot.png'), png);
  const shot = await chrome.send('Page.captureScreenshot', { format: 'png' });
  writeFileSync(join(proofDir, 'demo_page.png'), Buffer.from(shot.data, 'base64'));

  // Audio probe (BGM loop + SFX latency + mute toggle)
  const audioRes = await chrome.evaluate(`window.__runAudioProbe(${audioSeconds})`);
  // Final full metrics snapshot after audio probe
  const fullMetrics = await chrome.evaluate(`window.__phase1.metrics`);
  writeFileSync(join(proofDir, 'metrics.json'), JSON.stringify(fullMetrics, null, 2) + '\n', 'utf8');

  // WAV files produced by native harness (if present): verify headers
  const wavs = [];
  const audioDir = join(proofDir, 'audio');
  if (existsSync(audioDir)) {
    const { readdirSync } = await import('node:fs');
    for (const name of readdirSync(audioDir).filter((n) => n.endsWith('.wav')).sort()) {
      const b = readFileSync(join(audioDir, name));
      const riff = b.toString('ascii', 0, 4);
      const wave = b.toString('ascii', 8, 12);
      const channels = b.readUInt16LE(22);
      const sr = b.readUInt32LE(24);
      const bits = b.readUInt16LE(34);
      const dataLen = b.readUInt32LE(40);
      wavs.push({
        file: name,
        bytes: b.length,
        riff, wave, channels, sampleRate: sr, bitsPerSample: bits,
        dataBytes: dataLen,
        frames: dataLen / (channels * bits / 8),
        seconds: dataLen / (channels * bits / 8) / sr,
        valid: riff === 'RIFF' && wave === 'WAVE' && channels === 2 && sr === 22050 && bits === 16 && dataLen === b.length - 44,
      });
    }
  }

  const log = [];
  log.push('== Blood Phase 1A Korean text + audio probe (headless Chrome) ==');
  log.push(`timestamp: ${new Date().toISOString()}`);
  log.push(`reservedChrome: ${chrome.version && chrome.version.Browser ? chrome.version.Browser : 'unknown'}`);
  log.push('');
  log.push('-- text / atlas --');
  log.push(`wasmBytes: ${fullMetrics.wasmBytes}`);
  log.push(`startup: ${JSON.stringify(fullMetrics.startup)}`);
  for (const k of Object.keys(fullMetrics.atlases)) {
    const a = fullMetrics.atlases[k];
    log.push(`atlas ${k}px: glyphs=${a.glyphCount}/${a.expectedGlyphs} atlas=${a.atlasW}x${a.atlasH} cell=${a.cellW}x${a.cellH} lineHeight=${a.lineHeight} png=${a.pngBytes}B json=${a.jsonBytes}B decodeParse=${a.decodeParseMs.toFixed(2)}ms`);
  }
  log.push(`text bench: ${JSON.stringify(fullMetrics.text.bench)}`);
  log.push(`text tick: ${JSON.stringify(fullMetrics.text.tick)}`);
  log.push(`text blit: ${JSON.stringify(fullMetrics.text.blit)}`);
  log.push(`raf interval: ${JSON.stringify(fullMetrics.text.rafInterval)}`);
  log.push('');
  log.push('-- audio synth (Blood -> wasm memory) --');
  for (const [name, t] of Object.entries(fullMetrics.audio.tracks)) {
    log.push(`${name}: frames=${t.frames} seconds=${t.seconds.toFixed(3)} pcm=${t.pcmBytes}B peak=${t.peak} rms=${t.rms} synth=${t.synthMs.toFixed(2)}ms audioBuffer=${t.audioBufferMs !== undefined ? t.audioBufferMs.toFixed(2) + 'ms' : 'n/a'}`);
  }
  log.push('');
  log.push('-- audio playback / latency / loop --');
  log.push(JSON.stringify(audioRes.playback, null, 2));
  log.push(JSON.stringify(audioRes.loopProbe, null, 2));
  log.push(JSON.stringify({ mute: audioRes.mute }, null, 2));
  log.push('');
  log.push('-- native WAV verification --');
  for (const w of wavs) log.push(JSON.stringify(w));
  writeFileSync(join(proofDir, 'audio_probe_log.txt'), log.join('\n') + '\n', 'utf8');

  const html = `<!doctype html><html lang="ko"><meta charset="utf-8"><title>Blood Phase 1A Audio Probe</title>
<style>body{background:#14110f;color:#ece2cc;font:14px/1.5 system-ui,sans-serif;max-width:1100px;margin:24px auto;padding:0 20px}pre{background:#1d1713;border:1px solid #6e452a;border-radius:8px;padding:12px;overflow:auto}h1,h2{color:#f5c85a}table{border-collapse:collapse}td,th{border-bottom:1px solid #332b25;padding:4px 8px;text-align:left}</style>
<h1>Consolord Blood Phase 1A — 오디오 프로브 결과</h1>
<p>Blood 0.0.30 WASM(import 0)이 22050Hz 16-bit stereo PCM을 합성하고 JS 호스트가 WebAudio AudioBufferSourceNode(loop=true)로 재생한 실측 결과입니다.</p>
<h2>오디오 합성</h2><pre>${JSON.stringify(fullMetrics.audio.tracks, null, 2)}</pre>
<h2>재생 지연 · 루프 연속성 · 음소거</h2><pre>${JSON.stringify(audioRes, null, 2)}</pre>
<h2>네이티브 WAV 검증</h2><pre>${JSON.stringify(wavs, null, 2)}</pre>
<p>원본 로그: audio_probe_log.txt · 전체 지표: metrics.json · 한글 스크린샷: korean_text_screenshot.png</p></html>`;
  writeFileSync(join(proofDir, 'audio_probe.html'), html, 'utf8');

  console.log(`korean screenshot: ${join(proofDir, 'korean_text_screenshot.png')} (${png.length} B)`);
  console.log(`metrics: ${join(proofDir, 'metrics.json')}`);
  console.log(`audio log: ${join(proofDir, 'audio_probe_log.txt')}`);
  console.log('text bench:', JSON.stringify(fullMetrics.text.bench));
  console.log('audio playback:', JSON.stringify(audioRes.playback));
  console.log('loopProbe:', JSON.stringify(audioRes.loopProbe));
} finally {
  if (chrome) await chrome.close();
  try { server.kill(); } catch {}
}
