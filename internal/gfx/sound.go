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
	TrackTown       BGMTrack = "town"       // Alderbury pastoral 3/4 waltz
	TrackEisenberg  BGMTrack = "eisenberg"  // Mountain iron-mining march
	TrackBruges     BGMTrack = "bruges"     // North Sea 6/8 harbor shanty
	TrackWinchester BGMTrack = "winchester" // Royal court harpsichord & brass
	TrackTavern     BGMTrack = "tavern"     // Lively tavern fiddle & lute jig
	TrackChapel     BGMTrack = "chapel"     // Serene cathedral pipe-organ chorale
	TrackWilds      BGMTrack = "wilds"      // Dark Aeolian wilderness exploration
	TrackCombat     BGMTrack = "combat"     // Driving medieval battle theme
	TrackSelect     BGMTrack = "select"     // Calm harp-and-flute character selection theme
)

// SoundEngine synthesizes medieval lute/flute/organ/harpsichord BGM tracks and crisp 16-bit RPG SFX in pure Go.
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

	// Pre-synthesize 8 distinct looping medieval BGM tracks
	s.registerBGM(TrackTown, synthTownBGM(), 0.28)
	s.registerBGM(TrackEisenberg, synthEisenbergBGM(), 0.27)
	s.registerBGM(TrackBruges, synthBrugesBGM(), 0.27)
	s.registerBGM(TrackWinchester, synthWinchesterBGM(), 0.26)
	s.registerBGM(TrackTavern, synthTavernBGM(), 0.28)
	s.registerBGM(TrackChapel, synthChapelBGM(), 0.26)
	s.registerBGM(TrackWilds, synthWildsBGM(), 0.26)
	s.registerBGM(TrackCombat, synthCombatBGM(), 0.30)
	s.registerBGM(TrackSelect, synthSelectBGM(), 0.26)

	// Pre-synthesize medieval RPG SFX (including alternating left/right cobblestone & grass footsteps)
	s.sfxData["step_stone_l"] = synthFootstepSFX(true, false)
	s.sfxData["step_stone_r"] = synthFootstepSFX(true, true)
	s.sfxData["step_grass_l"] = synthFootstepSFX(false, false)
	s.sfxData["step_grass_r"] = synthFootstepSFX(false, true)
	s.sfxData["click"] = synthClickSFX()
	s.sfxData["coin"] = synthCoinSFX()
	s.sfxData["eat"] = synthEatSFX()
	s.sfxData["attack"] = synthAttackSFX()
	s.sfxData["skill"] = synthSkillSFX()
	s.sfxData["hit"] = synthHitSFX()
	s.sfxData["victory"] = synthVictorySFX()
	s.sfxData["door"] = synthDoorSFX()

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

func addOrganNote(buf []float64, startSec, durSec float64, midi int, amp float64) {
	if midi <= 0 {
		return
	}
	freq := midiFreq(midi)
	start := int(startSec * sampleRate)
	n := int(durSec * sampleRate)
	for i := 0; i < n && start+i < len(buf); i++ {
		t := float64(i) / sampleRate
		env := 1.0
		if t < 0.08 {
			env = t / 0.08
		} else if t > durSec-0.12 {
			env = math.Max(0, (durSec-t)/0.12)
		}
		w := 0.55*math.Sin(2*math.Pi*freq*t) +
			0.28*math.Sin(2*math.Pi*freq*2*t) +
			0.12*math.Sin(2*math.Pi*freq*3*t) +
			0.05*math.Sin(2*math.Pi*freq*4*t)
		buf[start+i] += w * env * amp
	}
}

func addHarpsichordNote(buf []float64, startSec, durSec float64, midi int, amp float64) {
	if midi <= 0 {
		return
	}
	freq := midiFreq(midi)
	start := int(startSec * sampleRate)
	n := int(durSec * sampleRate)
	for i := 0; i < n && start+i < len(buf); i++ {
		t := float64(i) / sampleRate
		env := math.Exp(-t * 6.2)
		w := 0.45*math.Sin(2*math.Pi*freq*t) +
			0.30*math.Sin(2*math.Pi*freq*2*t) +
			0.18*math.Sin(2*math.Pi*freq*3*t) +
			0.07*math.Sin(2*math.Pi*freq*5*t)
		buf[start+i] += w * env * amp
	}
}

func addAnvilClink(buf []float64, startSec, amp float64) {
	start := int(startSec * sampleRate)
	n := int(0.18 * sampleRate)
	for i := 0; i < n && start+i < len(buf); i++ {
		t := float64(i) / sampleRate
		env := math.Exp(-t * 24.0)
		w := 0.5*math.Sin(2*math.Pi*1480*t) + 0.35*math.Sin(2*math.Pi*2210*t) + 0.15*math.Sin(2*math.Pi*3320*t)
		buf[start+i] += w * env * amp
	}
}

// 2. Eisenberg BGM — Mountain Iron-Mining March (heavy drum, metallic anvil rhythm, minor harp)
func synthEisenbergBGM() []byte {
	const step = 0.26
	melody := []int{
		57, 60, 64, 64, 62, 60, 59, 57,
		55, 57, 60, 62, 64, 0, 60, 57,
		64, 67, 69, 67, 64, 62, 60, 59,
		57, 60, 59, 55, 57, 0, 57, 0,
	}
	bass := []int{
		45, 52, 45, 52, 48, 55, 43, 50,
		43, 50, 48, 55, 45, 52, 45, 52,
		48, 55, 50, 57, 45, 52, 43, 50,
		45, 52, 43, 50, 45, 52, 45, 52,
	}
	buf := make([]float64, int(float64(len(melody))*step*sampleRate))
	for i := range melody {
		t := float64(i) * step
		addLuteNote(buf, t, step*1.9, bass[i], 0.30)
		if i%4 == 0 {
			addDrumThump(buf, t, 0.38)
		} else if i%4 == 2 {
			addAnvilClink(buf, t, 0.16)
		}
		if melody[i] > 0 {
			addFluteNote(buf, t, step*0.92, melody[i], 0.21)
		}
	}
	return mixToPCM16Stereo(buf)
}

// 3. Bruges Harbor BGM — Lively 6/8 North Sea Shanty (bright whistle & rolling lute)
func synthBrugesBGM() []byte {
	const step = 0.20
	melody := []int{
		67, 71, 74, 74, 76, 74,
		71, 69, 67, 69, 71, 0,
		74, 76, 79, 78, 76, 74,
		71, 74, 71, 69, 67, 0,
		72, 74, 76, 74, 72, 71,
		69, 71, 72, 71, 69, 67,
		67, 71, 74, 71, 69, 66,
		67, 0, 74, 67, 0, 0,
	}
	bass := []int{
		55, 62, 67, 55, 62, 67,
		50, 57, 62, 50, 57, 62,
		55, 62, 67, 52, 59, 64,
		50, 57, 62, 55, 62, 67,
		48, 55, 60, 55, 62, 67,
		50, 57, 62, 55, 62, 67,
		48, 55, 60, 50, 57, 62,
		55, 62, 67, 55, 62, 67,
	}
	buf := make([]float64, int(float64(len(melody))*step*sampleRate))
	for i := range melody {
		t := float64(i) * step
		addLuteNote(buf, t, step*1.6, bass[i], 0.26)
		if i%6 == 0 || i%6 == 3 {
			addDrumThump(buf, t, 0.22)
		}
		if melody[i] > 0 {
			addFluteNote(buf, t, step*0.92, melody[i], 0.22)
		}
	}
	return mixToPCM16Stereo(buf)
}

// 4. Winchester Royal Capital BGM — Noble Baroque Court Theme (harpsichord + flute)
func synthWinchesterBGM() []byte {
	const step = 0.25
	melody := []int{
		69, 72, 76, 74, 72, 71, 69, 68,
		69, 71, 72, 76, 74, 0, 71, 0,
		76, 79, 81, 79, 76, 74, 72, 71,
		72, 74, 71, 68, 69, 0, 69, 0,
	}
	bass := []int{
		45, 57, 52, 57, 48, 60, 52, 56,
		45, 52, 48, 55, 50, 57, 52, 59,
		48, 55, 53, 60, 48, 55, 50, 57,
		48, 55, 52, 56, 45, 52, 45, 57,
	}
	buf := make([]float64, int(float64(len(melody))*step*sampleRate))
	for i := range melody {
		t := float64(i) * step
		addHarpsichordNote(buf, t, step*1.5, bass[i], 0.26)
		if melody[i] > 0 {
			addHarpsichordNote(buf, t, step*1.1, melody[i], 0.22)
			if i%2 == 0 {
				addFluteNote(buf, t, step*1.7, melody[i], 0.16)
			}
		}
	}
	return mixToPCM16Stereo(buf)
}

// 5. Tavern Interior BGM — Merry Medieval Pub Jig (bouncy lute + flute + rhythmic tap)
func synthTavernBGM() []byte {
	const step = 0.17
	melody := []int{
		62, 66, 69, 74, 71, 69,
		67, 69, 71, 69, 66, 62,
		64, 67, 71, 73, 71, 69,
		74, 73, 71, 69, 66, 0,
		74, 73, 71, 69, 67, 66,
		67, 69, 71, 69, 66, 62,
		64, 66, 67, 69, 66, 64,
		62, 69, 66, 62, 0, 0,
	}
	bass := []int{
		50, 57, 62, 50, 57, 62,
		55, 62, 67, 50, 57, 62,
		52, 59, 64, 57, 64, 69,
		50, 57, 62, 50, 57, 62,
		50, 57, 62, 55, 62, 67,
		55, 62, 67, 50, 57, 62,
		52, 59, 64, 57, 64, 69,
		50, 57, 62, 50, 57, 62,
	}
	buf := make([]float64, int(float64(len(melody))*step*sampleRate))
	for i := range melody {
		t := float64(i) * step
		addLuteNote(buf, t, step*1.4, bass[i], 0.25)
		if i%3 == 0 {
			addDrumThump(buf, t, 0.24)
		}
		if melody[i] > 0 {
			addFluteNote(buf, t, step*0.88, melody[i], 0.21)
			addHarpsichordNote(buf, t, step*0.8, melody[i]-12, 0.12)
		}
	}
	return mixToPCM16Stereo(buf)
}

// 6. Chapel Interior BGM — Serene Gothic Pipe-Organ Chorale (4-voice sustained harmony)
func synthChapelBGM() []byte {
	const chordDur = 1.6
	chords := [][4]int{
		{48, 55, 60, 64}, // C
		{45, 52, 60, 64}, // Am
		{41, 53, 57, 65}, // F
		{43, 55, 59, 62}, // G
		{45, 52, 57, 60}, // Am
		{41, 53, 57, 60}, // F
		{43, 55, 59, 62}, // G
		{48, 55, 60, 64}, // C
	}
	buf := make([]float64, int(float64(len(chords))*chordDur*sampleRate))
	for i, ch := range chords {
		t := float64(i) * chordDur
		addOrganNote(buf, t, chordDur*0.98, ch[0], 0.20)
		addOrganNote(buf, t, chordDur*0.98, ch[1], 0.16)
		addOrganNote(buf, t, chordDur*0.98, ch[2], 0.16)
		addOrganNote(buf, t, chordDur*0.98, ch[3], 0.18)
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

// Character-select BGM — Gentle D-major harp arpeggio & flute (calm, unhurried)
func synthSelectBGM() []byte {
	const step = 0.30
	melody := []int{
		69, 0, 66, 69, 71, 0,
		72, 71, 69, 66, 69, 0,
		74, 72, 71, 69, 66, 64,
		62, 0, 66, 69, 0, 0,
		69, 71, 74, 76, 74, 71,
		69, 66, 64, 62, 0, 0,
	}
	bass := []int{
		50, 57, 50, 45, 50, 57,
		48, 55, 48, 45, 43, 50,
		45, 52, 45, 43, 45, 50,
		50, 57, 50, 45, 50, 57,
		53, 57, 50, 48, 45, 43,
		45, 50, 55, 50, 45, 0,
	}
	buf := make([]float64, int(float64(len(melody))*step*sampleRate))
	for i := range melody {
		t := float64(i) * step
		addLuteNote(buf, t, step*2.0, bass[i], 0.26)
		if melody[i] > 0 {
			addFluteNote(buf, t, step*1.4, melody[i], 0.20)
			if i%3 == 0 {
				addHarpsichordNote(buf, t, step*1.1, melody[i]-12, 0.10)
			}
		}
	}
	return mixToPCM16Stereo(buf)
}

// PlayFootstep alternates left/right leather-boot footsteps matched to stone roads or grass/dirt wilds.
func (s *SoundEngine) PlayFootstep(onStone bool, stepCount int) {
	if onStone {
		if stepCount%2 == 0 {
			s.PlaySFX("step_stone_l")
		} else {
			s.PlaySFX("step_stone_r")
		}
		return
	}
	if stepCount%2 == 0 {
		s.PlaySFX("step_grass_l")
	} else {
		s.PlaySFX("step_grass_r")
	}
}

// --- SFX Generators ---

// synthFootstepSFX synthesizes a realistic medieval leather-boot footstep:
// 1. Low heel-strike resonance (65-115 Hz damped thud)
// 2. Low-pass filtered grit/grass scuff (removes harsh radio static)
// 3. Subtle secondary toe-roll tap ~32ms later
func synthFootstepSFX(onStone bool, rightFoot bool) []byte {
	n := int(math.Round(0.115 * sampleRate))
	buf := make([]float64, n)
	seed := int64(101)
	if onStone {
		seed += 17
	}
	if rightFoot {
		seed += 31
	}
	rng := rand.New(rand.NewSource(seed))

	// Slight natural pitch variation between left and right boot
	pitchMul := 1.0
	if rightFoot {
		pitchMul = 1.11
	}

	// One-pole low-pass filter state for soft natural scuff (no white-noise hiss)
	lp := 0.0
	lp2 := 0.0
	alpha := 0.14 // warm grass/earth brush
	if onStone {
		alpha = 0.24 // crisper cobblestone grit
	}

	toeStart := int(math.Round(0.032 * sampleRate))
	for i := 0; i < n; i++ {
		t := float64(i) / sampleRate

		// 1. Heel-strike low thud
		heelFreq := (82.0 * pitchMul) * math.Exp(-t*22.0)
		if onStone {
			heelFreq = (108.0 * pitchMul) * math.Exp(-t*26.0)
		}
		heelEnv := math.Exp(-t * 44.0)
		if i < 24 {
			heelEnv *= float64(i) / 24.0
		}
		heel := math.Sin(2*math.Pi*heelFreq*t) * heelEnv * 0.42

		// 2. Double low-pass filtered grit/leaf rustle
		raw := rng.Float64()*2 - 1
		lp += alpha * (raw - lp)
		lp2 += alpha * (lp - lp2)
		scuffEnv := math.Exp(-t * 36.0)
		if i < 40 {
			scuffEnv *= float64(i) / 40.0
		}
		scuffAmp := 0.26
		if !onStone {
			scuffAmp = 0.34 // softer rustle on grass/dirt
		}
		scuff := lp2 * scuffEnv * scuffAmp

		// 3. Secondary toe-roll tap (cobblestone click / soft earth press)
		toe := 0.0
		if i >= toeStart {
			tt := float64(i-toeStart) / sampleRate
			toeFreq := 145.0 * pitchMul
			if onStone {
				toeFreq = 215.0 * pitchMul
			}
			toeEnv := math.Exp(-tt * 65.0)
			if i-toeStart < 16 {
				toeEnv *= float64(i-toeStart) / 16.0
			}
			toe = math.Sin(2*math.Pi*toeFreq*tt) * toeEnv * 0.18
		}

		buf[i] = heel + scuff + toe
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

// synthDoorSFX synthesizes an authentic medieval oak door latch click + creak + soft wood thud.
func synthDoorSFX() []byte {
	n := int(0.32 * sampleRate)
	buf := make([]float64, n)
	rng := rand.New(rand.NewSource(42))
	for i := 0; i < n; i++ {
		t := float64(i) / sampleRate
		var v float64
		// Iron latch click (0.00 - 0.03s)
		if t < 0.03 {
			env := math.Exp(-t * 140.0)
			v += (math.Sin(2*math.Pi*1150*t)*0.5 + (rng.Float64()*2-1)*0.4) * env * 0.42
		}
		// Warm wooden hinge creak (0.04 - 0.24s)
		if t >= 0.04 && t < 0.24 {
			lt := t - 0.04
			env := math.Sin(math.Pi * lt / 0.20)
			freq := 165.0 + 95.0*math.Sin(lt*19.0) + 120.0*lt
			creak := 0.55*math.Sin(2*math.Pi*freq*lt) + 0.30*math.Sin(2*math.Pi*freq*2.02*lt) + 0.15*math.Sin(2*math.Pi*freq*3.05*lt)
			v += creak * env * 0.28
		}
		// Soft heavy timber stop thump (0.24 - 0.32s)
		if t >= 0.24 {
			lt := t - 0.24
			env := math.Exp(-lt * 42.0)
			v += math.Sin(2*math.Pi*(110-350*lt)*lt) * env * 0.45
		}
		buf[i] = v
	}
	return mixToPCM16Stereo(buf)
}
