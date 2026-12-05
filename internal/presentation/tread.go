package presentation

import "math"

// Tread generates one seamless, low-amplitude loop of an original arcade tread.
func Tread() []byte {
	const seconds = .5
	return PCM(seconds, func(_ int, t float64) float64 {
		p := 2 * math.Pi * t / seconds
		return (0.66 + .34*math.Cos(8*p)) * (.09*math.Sin(29*p) + .04*math.Sin(43*p) + .026*math.Sin(71*p))
	})
}
func TreadTarget(moving, volume int) float64 {
	if moving <= 0 || volume <= 0 {
		return 0
	}
	gain := .31
	if moving > 1 {
		gain = .43
	}
	return gain * float64(min(volume, 100)) / 100
}
func TreadFade(current, target float64) float64 {
	if current < target {
		return math.Min(target, current+.09)
	}
	return math.Max(target, current-.11)
}
