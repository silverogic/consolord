package gfx

import (
	"bytes"
	"encoding/binary"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2/audio"
)

const sampleRate = 22050

type BGMTrack string

const (
	TrackTown   BGMTrack = "town"
	TrackWilds  BGMTrack = "wilds"
	TrackCombat BGMTrack = "combat"
)

// SoundEngine synthesizes medieval lute/flute BGM tracks and crisp 16-bit RPG SFX in pure Go.
type SoundEngine struct {
	ctx        *audio.Context
	muted      bool
	bgmPlayers map[BGMTrack]*audio.Player
	currentBGM BGMTrack
	sfxData    map[string][]byte
}

func NewSoundEngine() *SoundEngine {
	ctx := audio.NewContext(sampleRate)
	s := &SoundEngine{
		ctx:        ctx,
		bgmPlayers: make(map[BGMTrack]*audio.Player),
		sfxData:    make(map[string][]byte),
	}

	// Pre-synthesize 3 looping medieval BGM tracks (Dorian / Aeolian modes)
	s.registerBGM(TrackTown, synthTownBGM(), 0.28)
	s.registerBGM(TrackWilds, synthWildsBGM(), 0.26)
	s.registerBGM(TrackCombat, synthCombatBGM(), 0.30)

	// Pre-synthesize 8 medieval RPG SFX
	s.sfxData["step"] = synthStepSFX()
	s.sfxData["click"] = synthClickSFX()
	s.sfxData["coin"] = synthCoinSFX()
	s.sfxData["eat"] = synthEatSFX()
	s.sfxData["attack"] = synthAttackSFX()
	s.sfxData["skill"] = synthSkillSFX()
	s.sfxData["hit"] = synthHitSFX()
	s.sfxData["victory"] = synthVictorySFX()

	return s
}

func (s *SoundEngine) registerBGM(track BGMTrack, pcm []byte, vol float64) {
	loop := audio.NewInfiniteLoop(bytes.NewReader(pcm), int64(len(pcm)))
	p, err := s.ctx.NewPlayer(loop)
	if err != nil {
		return
	}
	p.SetVolume(vol)
	s.bgmPlayers[track] = p
}

func (s *SoundEngine) PlayBGM(track BGMTrack) {
	if s == nil || s.currentBGM == track {
		return
	}
	if old, ok := s.bgmPlayers[s.currentBGM]; ok {
		old.Pause()
	}
	s.currentBGM = track
	if s.muted {
		return
	}
	if next, ok := s.bgmPlayers[track]; ok {
		_ = next.Rewind()
		next.Play()
	}
}

func (s *SoundEngine) ToggleMute() bool {
	if s == nil {
		return false
	}
	s.muted = !s.muted
	if p, ok := s.bgmPlayers[s.currentBGM]; ok {
		if s.muted {
			p.Pause()
		} else {
			p.Play()
		}
	}
	return s.muted
}

func (s *SoundEngine) IsMuted() bool {
	if s == nil {
		return true
	}
	return s.muted
}

func (s *SoundEngine) PlaySFX(name string) {
	if s == nil || s.muted {
		return
	}
	data, ok := s.sfxData[name]
	if !ok {
		return
	}
	p := s.ctx.NewPlayerFromBytes(data)
	p.SetVolume(0.45)
	p.Play()
}

// --- Synthesis Helpers (16-bit Stereo PCM) ---

func midiFreq(midi int) float64 {
	return 440.0 * math.Pow(2.0, float64(midi-69)/12.0)
}

func mixToPCM16Stereo(buf []float64) []byte {
	out := make([]byte, len(buf)*4)
	for i, v := range buf {
		if v > 0.95 {
			v = 0.95
		} else if v < -0.95 {
			v = -0.95
		}
		s := int16(v * 32000)
		binary.LittleEndian.PutUint16(out[i*4:], uint16(s))
		binary.LittleEndian.PutUint16(out[i*4+2:], uint16(s))
	}
	return out
}

// Plucked medieval lute / harp tone (warm harmonics + natural exponential decay)
func addLuteNote(buf []float64, startSec, durSec float64, midi int, amp float64) {
	if midi <= 0 {
		return
	}
	freq := midiFreq(midi)
	start := int(startSec * sampleRate)
	n := int(durSec * sampleRate)
	for i := 0; i < n && start+i < len(buf); i++ {
		t := float64(i) / sampleRate
		env := math.Exp(-t * 4.8)
		if i < 60 {
			env *= float64(i) / 60.0
		}
		w := 0.65*math.Sin(2*math.Pi*freq*t) +
			0.25*math.Sin(2*math.Pi*freq*2*t)*math.Exp(-t*6.0) +
			0.10*math.Sin(2*math.Pi*freq*3*t)*math.Exp(-t*9.0)
		buf[start+i] += w * env * amp
	}
}

// Soft medieval wooden flute / recorder tone (gentle attack + subtle vibrato)
func addFluteNote(buf []float64, startSec, durSec float64, midi int, amp float64) {
	if midi <= 0 {
		return
	}
	freq := midiFreq(midi)
	start := int(startSec * sampleRate)
	n := int(durSec * sampleRate)
	for i := 0; i < n && start+i < len(buf); i++ {
		t := float64(i) / sampleRate
		env := 1.0
		if t < 0.04 {
			env = t / 0.04
		} else if t > durSec-0.06 {
			env = math.Max(0, (durSec-t)/0.06)
		}
		vib := 1.0 + 0.004*math.Sin(2*math.Pi*5.2*t)
		w := 0.80*math.Sin(2*math.Pi*freq*vib*t) + 0.16*math.Sin(2*math.Pi*freq*2*t)
		buf[start+i] += w * env * amp
	}
}

// Low medieval bowed drone / percussion thump
func addDrumThump(buf []float64, startSec, amp float64) {
	start := int(startSec * sampleRate)
	n := int(0.14 * sampleRate)
	for i := 0; i < n && start+i < len(buf); i++ {
		t := float64(i) / sampleRate
		freq := 115.0 * math.Exp(-t*18.0)
		env := math.Exp(-t * 22.0)
		buf[start+i] += math.Sin(2*math.Pi*freq*t) * env * amp
	}
}

// 1. Town / Tavern BGM — Warm D Dorian medieval 3/4 waltz (lute + flute)
func synthTownBGM() []byte {
	const step = 0.28 // ~107 BPM eighth/quarter feel
	melody := []int{
		62, 65, 69, 67, 65, 64,
		62, 0, 60, 62, 64, 65,
		69, 72, 74, 72, 69, 67,
		69, 0, 65, 64, 62, 0,
		69, 67, 65, 64, 62, 60,
		62, 65, 69, 67, 65, 64,
		62, 64, 65, 67, 65, 64,
		62, 0, 57, 62, 0, 0,
	}
	bass := []int{
		50, 57, 62, 50, 57, 62,
		48, 55, 60, 50, 57, 62,
		53, 60, 65, 48, 55, 60,
		50, 57, 62, 45, 52, 57,
		50, 57, 62, 48, 55, 60,
		53, 60, 65, 55, 62, 67,
		50, 57, 62, 48, 55, 60,
		50, 57, 62, 50, 57, 62,
	}
	totalSec := float64(len(melody)) * step
	buf := make([]float64, int(totalSec*sampleRate))
	for i := range melody {
		t := float64(i) * step
		addLuteNote(buf, t, step*1.8, bass[i], 0.28)
		if melody[i] > 0 {
			addFluteNote(buf, t, step*0.95, melody[i], 0.22)
			if i%3 == 0 {
				addLuteNote(buf, t, step*1.2, melody[i]-12, 0.14)
			}
		}
	}
	return mixToPCM16Stereo(buf)
}

// 2. Wilds / Dungeon BGM — Mysterious A Aeolian harp & flute
func synthWildsBGM() []byte {
	const step = 0.34
	melody := []int{
		57, 0, 60, 64, 62, 0, 60, 59,
		57, 0, 55, 57, 60, 0, 59, 0,
		64, 0, 67, 65, 64, 62, 60, 59,
		57, 0, 52, 57, 0, 0, 55, 0,
	}
	bass := []int{
		45, 52, 57, 52, 43, 50, 55, 50,
		41, 48, 53, 48, 40, 47, 52, 47,
		45, 52, 57, 52, 43, 50, 55, 50,
		41, 48, 53, 48, 45, 52, 45, 0,
	}
	totalSec := float64(len(melody)) * step
	buf := make([]float64, int(totalSec*sampleRate))
	for i := range melody {
		t := float64(i) * step
		addLuteNote(buf, t, step*2.2, bass[i], 0.30)
		if melody[i] > 0 {
			addFluteNote(buf, t, step*1.3, melody[i], 0.19)
		}
	}
	return mixToPCM16Stereo(buf)
}

// 3. Combat BGM — Driving medieval D Dorian skirmish with war drum
func synthCombatBGM() []byte {
	const step = 0.17
	melody := []int{
		62, 62, 65, 69, 67, 65, 64, 62,
		65, 65, 69, 72, 70, 69, 67, 65,
		69, 67, 65, 64, 62, 64, 65, 67,
		69, 0, 64, 62, 60, 62, 62, 0,
	}
	bass := []int{
		50, 50, 57, 50, 48, 48, 55, 48,
		53, 53, 60, 53, 50, 50, 57, 50,
		50, 57, 53, 57, 48, 55, 50, 57,
		45, 52, 48, 55, 50, 50, 50, 0,
	}
	totalSec := float64(len(melody)) * step
	buf := make([]float64, int(totalSec*sampleRate))
	for i := range melody {
		t := float64(i) * step
		addLuteNote(buf, t, step*1.4, bass[i], 0.30)
		if melody[i] > 0 {
			addLuteNote(buf, t, step*1.1, melody[i], 0.28)
		}
		if i%4 == 0 || i%4 == 2 {
			addDrumThump(buf, t, 0.34)
		}
	}
	return mixToPCM16Stereo(buf)
}

// --- SFX Generators ---

func synthStepSFX() []byte {
	n := int(math.Round(0.055 * sampleRate))
	buf := make([]float64, n)
	rng := rand.New(rand.NewSource(1))
	for i := 0; i < n; i++ {
		t := float64(i) / sampleRate
		env := math.Exp(-t * 55.0)
		buf[i] = (rng.Float64()*2 - 1) * 0.22 * env
	}
	return mixToPCM16Stereo(buf)
}

func synthClickSFX() []byte {
	buf := make([]float64, int(math.Round(0.07*sampleRate)))
	addLuteNote(buf, 0, 0.06, 74, 0.45)
	return mixToPCM16Stereo(buf)
}

func synthCoinSFX() []byte {
	buf := make([]float64, int(0.28*sampleRate))
	addLuteNote(buf, 0.0, 0.14, 83, 0.42)
	addLuteNote(buf, 0.07, 0.20, 88, 0.48)
	return mixToPCM16Stereo(buf)
}

func synthEatSFX() []byte {
	buf := make([]float64, int(0.36*sampleRate))
	addLuteNote(buf, 0.0, 0.18, 62, 0.38)
	addLuteNote(buf, 0.08, 0.18, 66, 0.38)
	addLuteNote(buf, 0.16, 0.20, 69, 0.42)
	return mixToPCM16Stereo(buf)
}

func synthAttackSFX() []byte {
	n := int(0.14 * sampleRate)
	buf := make([]float64, n)
	rng := rand.New(rand.NewSource(7))
	for i := 0; i < n; i++ {
		t := float64(i) / sampleRate
		env := math.Exp(-t * 28.0)
		sweep := math.Sin(2 * math.Pi * (520 - 2400*t) * t)
		noise := (rng.Float64()*2 - 1) * 0.45
		buf[i] = (sweep*0.55 + noise) * env * 0.55
	}
	return mixToPCM16Stereo(buf)
}

func synthSkillSFX() []byte {
	n := int(0.32 * sampleRate)
	buf := make([]float64, n)
	for i := 0; i < n; i++ {
		t := float64(i) / sampleRate
		env := math.Exp(-t * 6.5)
		f := 260.0 + 780.0*t
		buf[i] = (0.6*math.Sin(2*math.Pi*f*t) + 0.3*math.Sin(2*math.Pi*f*1.5*t)) * env * 0.48
	}
	return mixToPCM16Stereo(buf)
}

func synthHitSFX() []byte {
	buf := make([]float64, int(0.16*sampleRate))
	addDrumThump(buf, 0, 0.75)
	return mixToPCM16Stereo(buf)
}

func synthVictorySFX() []byte {
	buf := make([]float64, int(0.68*sampleRate))
	addLuteNote(buf, 0.00, 0.20, 62, 0.45)
	addLuteNote(buf, 0.11, 0.20, 66, 0.45)
	addLuteNote(buf, 0.22, 0.20, 69, 0.45)
	addLuteNote(buf, 0.34, 0.32, 74, 0.55)
	addFluteNote(buf, 0.34, 0.32, 74, 0.32)
	return mixToPCM16Stereo(buf)
}
