package game

import "fmt"

// Campaign holds one local player's consecutive level attempts. Progress is
// in-memory for this MVP; a new campaign always starts at the first level.
type Campaign struct {
	levels                 []Level
	Index                  int
	World                  *World
	startLives, startScore int
	Finished               bool
	Coop                   bool
	startSecondLives       int
}

func NewCampaign(levels []Level) (*Campaign, error) {
	if len(levels) == 0 {
		return nil, fmt.Errorf("campaign has no levels")
	}
	c := &Campaign{levels: append([]Level(nil), levels...), startLives: 3}
	c.Retry()
	return c, nil
}
func NewCoopCampaign(levels []Level) (*Campaign, error) {
	c, err := NewCampaign(levels)
	if err != nil {
		return nil, err
	}
	c.Coop = true
	c.startSecondLives = 3
	c.Retry()
	return c, nil
}

func (c *Campaign) Count() int { return len(c.levels) }
func (c *Campaign) Retry() {
	c.World = New(c.levels[c.Index])
	c.World.Lives = c.startLives
	if c.Coop {
		c.World.EnableCoop()
		if c.World.Second.Lives > 0 {
			c.World.Second.Lives = c.startSecondLives
		}
	}
	c.World.Score = c.startScore
	c.Finished = false
}

// Advance acts only on a victory. It preserves score and surviving lives.
func (c *Campaign) Advance() bool {
	if c.World.Status != Won || c.Finished {
		return false
	}
	if c.Index+1 == len(c.levels) {
		c.Finished = true
		return true
	}
	c.startLives, c.startScore = c.World.Lives, c.World.Score
	c.startSecondLives = c.World.Second.Lives
	c.Index++
	c.Retry()
	return true
}
