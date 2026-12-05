package main

import (
	"bytes"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/make-smart-products/tank_battle/internal/game"
	"github.com/make-smart-products/tank_battle/internal/presentation"
	"log"
)

type treadVoice struct {
	player *audio.Player
	gain   float64
	failed bool
}
type motionFrame struct {
	world        *game.World
	p1, p2       game.Point
	l1, l2, tick int
	playable     bool
}

func (a *app) motionBefore() motionFrame {
	if a.campaign == nil || a.campaign.World == nil {
		return motionFrame{}
	}
	w := a.campaign.World
	return motionFrame{w, w.Player.Pos, w.Second.Tank.Pos, w.Lives, w.Second.Lives, w.Tick, !a.menu && !a.campaign.Finished && w.Status == game.Playing}
}
func motionCount(before, after motionFrame) int {
	if !before.playable || !after.playable || before.world == nil || before.world != after.world || after.tick != before.tick+1 {
		return 0
	}
	n := 0
	if after.l1 > 0 && before.l1 == after.l1 && before.p1 != after.p1 {
		n++
	}
	if after.world.Coop && after.l2 > 0 && before.l2 == after.l2 && before.p2 != after.p2 {
		n++
	}
	return n
}
func (s *soundboard) updateTread(moving int) {
	if s.ctx == nil || !s.enabled || s.tread.failed {
		return
	}
	v := &s.tread
	target := presentation.TreadTarget(moving, s.sfxVol)
	if s.sfxVol == 0 {
		v.gain = 0
	} else {
		v.gain = presentation.TreadFade(v.gain, target)
	}
	if v.gain == 0 {
		if v.player != nil && v.player.IsPlaying() {
			v.player.Pause()
		}
		return
	}
	if v.player == nil {
		b := presentation.Tread()
		p, e := s.ctx.NewPlayer(audio.NewInfiniteLoop(bytes.NewReader(b), int64(len(b))))
		if e != nil {
			v.failed = true
			log.Printf("tread audio: %v", e)
			return
		}
		v.player = p
	}
	v.player.SetVolume(v.gain)
	if !v.player.IsPlaying() {
		v.player.Play()
	}
}
