#!/usr/bin/env node
// Self-contained Node generator for Blood web audio assets.
// Ports the pure synthesis recipes of internal/gfx/sound.go (sampleRate 22050,
// 16-bit PCM). The Go engine duplicates the same mono sample into both stereo
// channels, so these WAVs are written mono (acoustically identical when played
// centered) to halve asset size. Output: blood/web/audio/*.wav
//
// Usage: node blood/web/tools/gen_audio.mjs
import { mkdirSync, writeFileSync, statSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';

const here = dirname(fileURLToPath(import.meta.url));
const outDir = join(here, '..', 'audio');
mkdirSync(outDir, { recursive: true });

const SR = 22050;
const midiFreq = (midi) => 440.0 * Math.pow(2.0, (midi - 69) / 12.0);
const clamp = (v, lo, hi) => (v < lo ? lo : v > hi ? hi : v);

function toPCM(buf) {
  const out = Buffer.alloc(buf.length * 2);
  for (let i = 0; i < buf.length; i++) {
    let v = buf[i];
    if (v > 0.95) v = 0.95;
    else if (v < -0.95) v = -0.95;
    out.writeInt16LE(Math.trunc(v * 32000), i * 2);
  }
  return out;
}

function writeWav(name, pcm, channels = 1, sr = SR) {
  const header = Buffer.alloc(44);
  header.write('RIFF', 0);
  header.writeUInt32LE(36 + pcm.length, 4);
  header.write('WAVE', 8);
  header.write('fmt ', 12);
  header.writeUInt32LE(16, 16);
  header.writeUInt16LE(1, 20);
  header.writeUInt16LE(channels, 22);
  header.writeUInt32LE(sr, 24);
  header.writeUInt32LE(sr * channels * 2, 28);
  header.writeUInt16LE(channels * 2, 32);
  header.writeUInt16LE(16, 34);
  header.write('data', 36);
  header.writeUInt32LE(pcm.length, 40);
  const file = join(outDir, name);
  writeFileSync(file, Buffer.concat([header, pcm]));
  return { name, pcmBytes: pcm.length, bytes: statSync(file).size, seconds: pcm.length / (2 * channels * sr) };
}

// Deterministic noise source standing in for Go math/rand (same statistical role).
function noiseGen(seed) {
  let s = (seed >>> 0) || 1;
  return () => {
    s ^= s << 13; s >>>= 0;
    s ^= s >>> 17;
    s ^= s << 5; s >>>= 0;
    return (s >>> 0) / 4294967296;
  };
}

function addLuteNote(buf, startSec, durSec, midi, amp) {
  if (midi <= 0) return;
  const freq = midiFreq(midi);
  const start = Math.trunc(startSec * SR);
  const n = Math.trunc(durSec * SR);
  for (let i = 0; i < n && start + i < buf.length; i++) {
    const t = i / SR;
    let env = Math.exp(-t * 4.8);
    if (i < 60) env *= i / 60.0;
    const w = 0.65 * Math.sin(2 * Math.PI * freq * t) +
      0.25 * Math.sin(2 * Math.PI * freq * 2 * t) * Math.exp(-t * 6.0) +
      0.10 * Math.sin(2 * Math.PI * freq * 3 * t) * Math.exp(-t * 9.0);
    buf[start + i] += w * env * amp;
  }
}

function addFluteNote(buf, startSec, durSec, midi, amp) {
  if (midi <= 0) return;
  const freq = midiFreq(midi);
  const start = Math.trunc(startSec * SR);
  const n = Math.trunc(durSec * SR);
  for (let i = 0; i < n && start + i < buf.length; i++) {
    const t = i / SR;
    let env = 1.0;
    if (t < 0.04) env = t / 0.04;
    else if (t > durSec - 0.06) env = Math.max(0, (durSec - t) / 0.06);
    const vib = 1.0 + 0.004 * Math.sin(2 * Math.PI * 5.2 * t);
    const w = 0.80 * Math.sin(2 * Math.PI * freq * vib * t) + 0.16 * Math.sin(2 * Math.PI * freq * 2 * t);
    buf[start + i] += w * env * amp;
  }
}

function addDrumThump(buf, startSec, amp) {
  const start = Math.trunc(startSec * SR);
  const n = Math.trunc(0.14 * SR);
  for (let i = 0; i < n && start + i < buf.length; i++) {
    const t = i / SR;
    const freq = 115.0 * Math.exp(-t * 18.0);
    const env = Math.exp(-t * 22.0);
    buf[start + i] += Math.sin(2 * Math.PI * freq * t) * env * amp;
  }
}

function addOrganNote(buf, startSec, durSec, midi, amp) {
  if (midi <= 0) return;
  const freq = midiFreq(midi);
  const start = Math.trunc(startSec * SR);
  const n = Math.trunc(durSec * SR);
  for (let i = 0; i < n && start + i < buf.length; i++) {
    const t = i / SR;
    let env = 1.0;
    if (t < 0.08) env = t / 0.08;
    else if (t > durSec - 0.12) env = Math.max(0, (durSec - t) / 0.12);
    const w = 0.55 * Math.sin(2 * Math.PI * freq * t) +
      0.28 * Math.sin(2 * Math.PI * freq * 2 * t) +
      0.12 * Math.sin(2 * Math.PI * freq * 3 * t) +
      0.05 * Math.sin(2 * Math.PI * freq * 4 * t);
    buf[start + i] += w * env * amp;
  }
}

function addHarpsichordNote(buf, startSec, durSec, midi, amp) {
  if (midi <= 0) return;
  const freq = midiFreq(midi);
  const start = Math.trunc(startSec * SR);
  const n = Math.trunc(durSec * SR);
  for (let i = 0; i < n && start + i < buf.length; i++) {
    const t = i / SR;
    const env = Math.exp(-t * 6.2);
    const w = 0.45 * Math.sin(2 * Math.PI * freq * t) +
      0.30 * Math.sin(2 * Math.PI * freq * 2 * t) +
      0.18 * Math.sin(2 * Math.PI * freq * 3 * t) +
      0.07 * Math.sin(2 * Math.PI * freq * 5 * t);
    buf[start + i] += w * env * amp;
  }
}

function addAnvilClink(buf, startSec, amp) {
  const start = Math.trunc(startSec * SR);
  const n = Math.trunc(0.18 * SR);
  for (let i = 0; i < n && start + i < buf.length; i++) {
    const t = i / SR;
    const env = Math.exp(-t * 24.0);
    const w = 0.5 * Math.sin(2 * Math.PI * 1480 * t) + 0.35 * Math.sin(2 * Math.PI * 2210 * t) + 0.15 * Math.sin(2 * Math.PI * 3320 * t);
    buf[start + i] += w * env * amp;
  }
}

// --- BGM tracks (verbatim note tables from internal/gfx/sound.go) ---
function synthTownBGM() {
  const step = 0.28;
  const melody = [62, 65, 69, 67, 65, 64, 62, 0, 60, 62, 64, 65, 69, 72, 74, 72, 69, 67, 69, 0, 65, 64, 62, 0, 69, 67, 65, 64, 62, 60, 62, 65, 69, 67, 65, 64, 62, 64, 65, 67, 65, 64, 62, 0, 57, 62, 0, 0];
  const bass = [50, 57, 62, 50, 57, 62, 48, 55, 60, 50, 57, 62, 53, 60, 65, 48, 55, 60, 50, 57, 62, 45, 52, 57, 50, 57, 62, 48, 55, 60, 53, 60, 65, 55, 62, 67, 50, 57, 62, 48, 55, 60, 50, 57, 62, 50, 57, 62];
  const buf = new Float64Array(Math.trunc(melody.length * step * SR));
  for (let i = 0; i < melody.length; i++) {
    const t = i * step;
    addLuteNote(buf, t, step * 1.8, bass[i], 0.28);
    if (melody[i] > 0) {
      addFluteNote(buf, t, step * 0.95, melody[i], 0.22);
      if (i % 3 === 0) addLuteNote(buf, t, step * 1.2, melody[i] - 12, 0.14);
    }
  }
  return buf;
}

function synthEisenbergBGM() {
  const step = 0.26;
  const melody = [57, 60, 64, 64, 62, 60, 59, 57, 55, 57, 60, 62, 64, 0, 60, 57, 64, 67, 69, 67, 64, 62, 60, 59, 57, 60, 59, 55, 57, 0, 57, 0];
  const bass = [45, 52, 45, 52, 48, 55, 43, 50, 43, 50, 48, 55, 45, 52, 45, 52, 48, 55, 50, 57, 45, 52, 43, 50, 45, 52, 43, 50, 45, 52, 45, 52];
  const buf = new Float64Array(Math.trunc(melody.length * step * SR));
  for (let i = 0; i < melody.length; i++) {
    const t = i * step;
    addLuteNote(buf, t, step * 1.9, bass[i], 0.30);
    if (i % 4 === 0) addDrumThump(buf, t, 0.38);
    else if (i % 4 === 2) addAnvilClink(buf, t, 0.16);
    if (melody[i] > 0) addFluteNote(buf, t, step * 0.92, melody[i], 0.21);
  }
  return buf;
}

function synthBrugesBGM() {
  const step = 0.20;
  const melody = [67, 71, 74, 74, 76, 74, 71, 69, 67, 69, 71, 0, 74, 76, 79, 78, 76, 74, 71, 74, 71, 69, 67, 0, 72, 74, 76, 74, 72, 71, 69, 71, 72, 71, 69, 67, 67, 71, 74, 71, 69, 66, 67, 0, 74, 67, 0, 0];
  const bass = [55, 62, 67, 55, 62, 67, 50, 57, 62, 50, 57, 62, 55, 62, 67, 52, 59, 64, 50, 57, 62, 55, 62, 67, 48, 55, 60, 55, 62, 67, 50, 57, 62, 55, 62, 67, 48, 55, 60, 50, 57, 62, 55, 62, 67, 55, 62, 67];
  const buf = new Float64Array(Math.trunc(melody.length * step * SR));
  for (let i = 0; i < melody.length; i++) {
    const t = i * step;
    addLuteNote(buf, t, step * 1.6, bass[i], 0.26);
    if (i % 6 === 0 || i % 6 === 3) addDrumThump(buf, t, 0.22);
    if (melody[i] > 0) addFluteNote(buf, t, step * 0.92, melody[i], 0.22);
  }
  return buf;
}

function synthWinchesterBGM() {
  const step = 0.25;
  const melody = [69, 72, 76, 74, 72, 71, 69, 68, 69, 71, 72, 76, 74, 0, 71, 0, 76, 79, 81, 79, 76, 74, 72, 71, 72, 74, 71, 68, 69, 0, 69, 0];
  const bass = [45, 57, 52, 57, 48, 60, 52, 56, 45, 52, 48, 55, 50, 57, 52, 59, 48, 55, 53, 60, 48, 55, 50, 57, 48, 55, 52, 56, 45, 52, 45, 57];
  const buf = new Float64Array(Math.trunc(melody.length * step * SR));
  for (let i = 0; i < melody.length; i++) {
    const t = i * step;
    addHarpsichordNote(buf, t, step * 1.5, bass[i], 0.26);
    if (melody[i] > 0) {
      addHarpsichordNote(buf, t, step * 1.1, melody[i], 0.22);
      if (i % 2 === 0) addFluteNote(buf, t, step * 1.7, melody[i], 0.16);
    }
  }
  return buf;
}

function synthTavernBGM() {
  const step = 0.17;
  const melody = [62, 66, 69, 74, 71, 69, 67, 69, 71, 69, 66, 62, 64, 67, 71, 73, 71, 69, 74, 73, 71, 69, 66, 0, 74, 73, 71, 69, 67, 66, 67, 69, 71, 69, 66, 62, 64, 66, 67, 69, 66, 64, 62, 69, 66, 62, 0, 0];
  const bass = [50, 57, 62, 50, 57, 62, 55, 62, 67, 50, 57, 62, 52, 59, 64, 57, 64, 69, 50, 57, 62, 50, 57, 62, 50, 57, 62, 55, 62, 67, 55, 62, 67, 50, 57, 62, 52, 59, 64, 57, 64, 69, 50, 57, 62, 50, 57, 62];
  const buf = new Float64Array(Math.trunc(melody.length * step * SR));
  for (let i = 0; i < melody.length; i++) {
    const t = i * step;
    addLuteNote(buf, t, step * 1.4, bass[i], 0.25);
    if (i % 3 === 0) addDrumThump(buf, t, 0.24);
    if (melody[i] > 0) {
      addFluteNote(buf, t, step * 0.88, melody[i], 0.21);
      addHarpsichordNote(buf, t, step * 0.8, melody[i] - 12, 0.12);
    }
  }
  return buf;
}

function synthChapelBGM() {
  const chordDur = 1.6;
  const chords = [[48, 55, 60, 64], [45, 52, 60, 64], [41, 53, 57, 65], [43, 55, 59, 62], [45, 52, 57, 60], [41, 53, 57, 60], [43, 55, 59, 62], [48, 55, 60, 64]];
  const buf = new Float64Array(Math.trunc(chords.length * chordDur * SR));
  for (let i = 0; i < chords.length; i++) {
    const t = i * chordDur;
    const ch = chords[i];
    addOrganNote(buf, t, chordDur * 0.98, ch[0], 0.20);
    addOrganNote(buf, t, chordDur * 0.98, ch[1], 0.16);
    addOrganNote(buf, t, chordDur * 0.98, ch[2], 0.16);
    addOrganNote(buf, t, chordDur * 0.98, ch[3], 0.18);
  }
  return buf;
}

function synthWildsBGM() {
  const step = 0.34;
  const melody = [57, 0, 60, 64, 62, 0, 60, 59, 57, 0, 55, 57, 60, 0, 59, 0, 64, 0, 67, 65, 64, 62, 60, 59, 57, 0, 52, 57, 0, 0, 55, 0];
  const bass = [45, 52, 57, 52, 43, 50, 55, 50, 41, 48, 53, 48, 40, 47, 52, 47, 45, 52, 57, 52, 43, 50, 55, 50, 41, 48, 53, 48, 45, 52, 45, 0];
  const buf = new Float64Array(Math.trunc(melody.length * step * SR));
  for (let i = 0; i < melody.length; i++) {
    const t = i * step;
    addLuteNote(buf, t, step * 2.2, bass[i], 0.30);
    if (melody[i] > 0) addFluteNote(buf, t, step * 1.3, melody[i], 0.19);
  }
  return buf;
}

function synthCombatBGM() {
  const step = 0.17;
  const melody = [62, 62, 65, 69, 67, 65, 64, 62, 65, 65, 69, 72, 70, 69, 67, 65, 69, 67, 65, 64, 62, 64, 65, 67, 69, 0, 64, 62, 60, 62, 62, 0];
  const bass = [50, 50, 57, 50, 48, 48, 55, 48, 53, 53, 60, 53, 50, 50, 57, 50, 50, 57, 53, 57, 48, 55, 50, 57, 45, 52, 48, 55, 50, 50, 50, 0];
  const buf = new Float64Array(Math.trunc(melody.length * step * SR));
  for (let i = 0; i < melody.length; i++) {
    const t = i * step;
    addLuteNote(buf, t, step * 1.4, bass[i], 0.30);
    if (melody[i] > 0) addLuteNote(buf, t, step * 1.1, melody[i], 0.28);
    if (i % 4 === 0 || i % 4 === 2) addDrumThump(buf, t, 0.34);
  }
  return buf;
}

function synthSelectBGM() {
  const step = 0.30;
  const melody = [69, 0, 66, 69, 71, 0, 72, 71, 69, 66, 69, 0, 74, 72, 71, 69, 66, 64, 62, 0, 66, 69, 0, 0, 69, 71, 74, 76, 74, 71, 69, 66, 64, 62, 0, 0];
  const bass = [50, 57, 50, 45, 50, 57, 48, 55, 48, 45, 43, 50, 45, 52, 45, 43, 45, 50, 50, 57, 50, 45, 50, 57, 53, 57, 50, 48, 45, 43, 45, 50, 55, 50, 45, 0];
  const buf = new Float64Array(Math.trunc(melody.length * step * SR));
  for (let i = 0; i < melody.length; i++) {
    const t = i * step;
    addLuteNote(buf, t, step * 2.0, bass[i], 0.26);
    if (melody[i] > 0) {
      addFluteNote(buf, t, step * 1.4, melody[i], 0.20);
      if (i % 3 === 0) addHarpsichordNote(buf, t, step * 1.1, melody[i] - 12, 0.10);
    }
  }
  return buf;
}

// --- SFX ---
function synthFootstepSFX(onStone, rightFoot) {
  const n = Math.trunc(Math.round(0.115 * SR));
  const buf = new Float64Array(n);
  const rng = noiseGen(101 + (onStone ? 17 : 0) + (rightFoot ? 31 : 0));
  const pitchMul = rightFoot ? 1.11 : 1.0;
  let lp = 0.0, lp2 = 0.0;
  const alpha = onStone ? 0.24 : 0.14;
  const toeStart = Math.trunc(Math.round(0.032 * SR));
  for (let i = 0; i < n; i++) {
    const t = i / SR;
    let heelFreq = onStone ? 108.0 * pitchMul * Math.exp(-t * 26.0) : 82.0 * pitchMul * Math.exp(-t * 22.0);
    let heelEnv = Math.exp(-t * 44.0);
    if (i < 24) heelEnv *= i / 24.0;
    const heel = Math.sin(2 * Math.PI * heelFreq * t) * heelEnv * 0.42;
    const raw = rng() * 2 - 1;
    lp += alpha * (raw - lp);
    lp2 += alpha * (lp - lp2);
    let scuffEnv = Math.exp(-t * 36.0);
    if (i < 40) scuffEnv *= i / 40.0;
    const scuff = lp2 * scuffEnv * (onStone ? 0.26 : 0.34);
    let toe = 0.0;
    if (i >= toeStart) {
      const tt = (i - toeStart) / SR;
      const toeFreq = (onStone ? 215.0 : 145.0) * pitchMul;
      let toeEnv = Math.exp(-tt * 65.0);
      if (i - toeStart < 16) toeEnv *= (i - toeStart) / 16.0;
      toe = Math.sin(2 * Math.PI * toeFreq * tt) * toeEnv * 0.18;
    }
    buf[i] = heel + scuff + toe;
  }
  return buf;
}

function bufOf(seconds) { return new Float64Array(Math.trunc(seconds * SR)); }

function synthClickSFX() { const b = bufOf(0.07); addLuteNote(b, 0, 0.06, 74, 0.45); return b; }
function synthCoinSFX() { const b = bufOf(0.28); addLuteNote(b, 0.0, 0.14, 83, 0.42); addLuteNote(b, 0.07, 0.20, 88, 0.48); return b; }
function synthEatSFX() { const b = bufOf(0.36); addLuteNote(b, 0.0, 0.18, 62, 0.38); addLuteNote(b, 0.08, 0.18, 66, 0.38); addLuteNote(b, 0.16, 0.20, 69, 0.42); return b; }
function synthAttackSFX() {
  const n = Math.trunc(0.14 * SR); const b = new Float64Array(n); const rng = noiseGen(7);
  for (let i = 0; i < n; i++) {
    const t = i / SR;
    const env = Math.exp(-t * 28.0);
    const sweep = Math.sin(2 * Math.PI * (520 - 2400 * t) * t);
    const noise = (rng() * 2 - 1) * 0.45;
    b[i] = (sweep * 0.55 + noise) * env * 0.55;
  }
  return b;
}
function synthSkillSFX() {
  const n = Math.trunc(0.32 * SR); const b = new Float64Array(n);
  for (let i = 0; i < n; i++) {
    const t = i / SR;
    const env = Math.exp(-t * 6.5);
    const f = 260.0 + 780.0 * t;
    b[i] = (0.6 * Math.sin(2 * Math.PI * f * t) + 0.3 * Math.sin(2 * Math.PI * f * 1.5 * t)) * env * 0.48;
  }
  return b;
}
function synthHitSFX() { const b = bufOf(0.16); addDrumThump(b, 0, 0.75); return b; }
function synthVictorySFX() {
  const b = bufOf(0.68);
  addLuteNote(b, 0.00, 0.20, 62, 0.45);
  addLuteNote(b, 0.11, 0.20, 66, 0.45);
  addLuteNote(b, 0.22, 0.20, 69, 0.45);
  addLuteNote(b, 0.34, 0.32, 74, 0.55);
  addFluteNote(b, 0.34, 0.32, 74, 0.32);
  return b;
}
function synthDoorSFX() {
  const n = Math.trunc(0.32 * SR); const b = new Float64Array(n); const rng = noiseGen(42);
  for (let i = 0; i < n; i++) {
    const t = i / SR; let v = 0;
    if (t < 0.03) {
      const env = Math.exp(-t * 140.0);
      v += (Math.sin(2 * Math.PI * 1150 * t) * 0.5 + (rng() * 2 - 1) * 0.4) * env * 0.42;
    }
    if (t >= 0.04 && t < 0.24) {
      const lt = t - 0.04;
      const env = Math.sin(Math.PI * lt / 0.20);
      const freq = 165.0 + 95.0 * Math.sin(lt * 19.0) + 120.0 * lt;
      const creak = 0.55 * Math.sin(2 * Math.PI * freq * lt) + 0.30 * Math.sin(2 * Math.PI * freq * 2.02 * lt) + 0.15 * Math.sin(2 * Math.PI * freq * 3.05 * lt);
      v += creak * env * 0.28;
    }
    if (t >= 0.24) {
      const lt = t - 0.24;
      const env = Math.exp(-lt * 42.0);
      v += Math.sin(2 * Math.PI * (110 - 350 * lt) * lt) * env * 0.45;
    }
    b[i] = v;
  }
  return b;
}

const results = [];
const bgm = [
  ['bgm_town.wav', synthTownBGM], ['bgm_eisenberg.wav', synthEisenbergBGM], ['bgm_bruges.wav', synthBrugesBGM],
  ['bgm_winchester.wav', synthWinchesterBGM], ['bgm_tavern.wav', synthTavernBGM], ['bgm_chapel.wav', synthChapelBGM],
  ['bgm_wilds.wav', synthWildsBGM], ['bgm_combat.wav', synthCombatBGM], ['bgm_select.wav', synthSelectBGM],
];
for (const [name, fn] of bgm) results.push(writeWav(name, toPCM(fn())));
const sfx = [
  ['sfx_step_stone_l.wav', () => synthFootstepSFX(true, false)],
  ['sfx_step_stone_r.wav', () => synthFootstepSFX(true, true)],
  ['sfx_step_grass_l.wav', () => synthFootstepSFX(false, false)],
  ['sfx_step_grass_r.wav', () => synthFootstepSFX(false, true)],
  ['sfx_click.wav', synthClickSFX], ['sfx_coin.wav', synthCoinSFX], ['sfx_eat.wav', synthEatSFX],
  ['sfx_attack.wav', synthAttackSFX], ['sfx_skill.wav', synthSkillSFX], ['sfx_hit.wav', synthHitSFX],
  ['sfx_victory.wav', synthVictorySFX], ['sfx_door.wav', synthDoorSFX],
];
for (const [name, fn] of sfx) results.push(writeWav(name, toPCM(fn())));

let bgmBytes = 0, sfxBytes = 0;
for (const r of results) {
  if (r.name.startsWith('bgm_')) bgmBytes += r.bytes; else sfxBytes += r.bytes;
  console.log(`${r.name.padEnd(24)} ${r.seconds.toFixed(2)}s ${r.bytes} bytes`);
}
console.log(`TOTAL bgm=${bgmBytes} bytes (${(bgmBytes / 1048576).toFixed(2)} MiB) sfx=${sfxBytes} bytes (${(sfxBytes / 1024).toFixed(1)} KiB) files=${results.length}`);
writeFileSync(join(outDir, 'audio_manifest.json'), JSON.stringify({
  sample_rate: SR, channels: 1, bits: 16, source: 'internal/gfx/sound.go synthesis recipes (Node port)',
  bgm_bytes: bgmBytes, sfx_bytes: sfxBytes, tracks: results.filter(r => r.name.startsWith('bgm_')).map(r => ({ file: r.name, seconds: +r.seconds.toFixed(3), bytes: r.bytes })),
  sfx: results.filter(r => !r.name.startsWith('bgm_')).map(r => ({ file: r.name, seconds: +r.seconds.toFixed(3), bytes: r.bytes })),
}, null, 2));
