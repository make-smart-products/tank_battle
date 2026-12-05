package presentation

import (
	"encoding/binary"
	"math"
)

const Rate = 44100

type Cue uint8

const (
	Fire Cue = iota
	Impact
	Blast
	Bonus
)

func Viewport(width, height, w, h int) (float64, int, int) {
	s := math.Min(float64(width)/float64(w), float64(height)/float64(h))
	if s >= 1 {
		s = math.Floor(s)
	}
	return s, (width - int(float64(w)*s)) / 2, (height - int(float64(h)*s)) / 2
}
func PCM(seconds float64, sample func(int, float64) float64) []byte {
	frames := int(seconds * Rate)
	b := make([]byte, frames*4)
	for i := range frames {
		n := int16(math.Max(-1, math.Min(1, sample(i, float64(i)/Rate))) * 32767)
		binary.LittleEndian.PutUint16(b[i*4:], uint16(n))
		binary.LittleEndian.PutUint16(b[i*4+2:], uint16(n))
	}
	return b
}
func pulse(phase float64) float64 {
	if phase-math.Floor(phase) < 0.25 {
		return 1
	}
	return -0.5
}
func Effect(c Cue) []byte {
	duration := []float64{.09, .13, .29, .23}[c]
	return PCM(duration, func(i int, t float64) float64 {
		env := math.Min(t*350, 1) * (1 - t/duration)
		switch c {
		case Bonus:
			return env * .28 * pulse(t*[]float64{392, 494, 587, 784}[min(3, int(t*17))])
		case Fire:
			return env * .35 * pulse(t*(390-2200*t))
		default:
			noise := float64((uint32(i+1)*2654435761)>>23)/256 - 1
			if c == Impact {
				return env * .27 * noise
			}
			return env * (.34*noise + .18*pulse(t*(130-165*t)))
		}
	})
}
func Music() []byte {
	notes := []float64{261.63, 0, 329.63, 392, 293.66, 0, 349.23, 440, 246.94, 293.66, 392, 0, 220, 261.63, 329.63, 196}
	const beat = .25
	return PCM(float64(len(notes))*beat, func(_ int, t float64) float64 {
		i := min(len(notes)-1, int(t/beat))
		pos := t - float64(i)*beat
		env := math.Min(1, pos*100) * math.Max(0, 1-pos/beat)
		treble := 0.0
		if notes[i] > 0 {
			treble = .09 * pulse(pos*notes[i])
		}
		bass := .07 * math.Sin(2*math.Pi*pos*[]float64{130.81, 146.83, 123.47, 110}[i/4])
		return env * (treble + bass)
	})
}
