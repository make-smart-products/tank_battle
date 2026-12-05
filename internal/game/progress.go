package game

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
)

type Checkpoint struct {
	Level   int
	Lives   int
	Partner int
	Score   int
}
type Record struct {
	Level     int
	Score     int
	Completed bool
}
type Profile struct {
	Version  int
	Language string
	Saves    [2]*Checkpoint
	Records  [2][]Record
}

func DefaultProfile() Profile { return Profile{Version: 1, Language: "en"} }
func ProgressPath() (string, error) {
	if p := os.Getenv("TANK_BATTLE_PROGRESS"); p != "" {
		return p, nil
	}
	d, e := os.UserConfigDir()
	if e != nil {
		return "", e
	}
	return filepath.Join(d, "TankBattle8Bit", "campaign.json"), nil
}
func (p Profile) validate(count int) error {
	if p.Version != 1 || (p.Language != "en" && p.Language != "ru") {
		return fmt.Errorf("invalid campaign profile version or language")
	}
	for i, s := range p.Saves {
		if s != nil && (s.Level < 0 || s.Level >= count || s.Lives < 0 || s.Lives > 100 || s.Partner < 0 || s.Partner > 100 ||
			s.Lives+s.Partner < 1 || (i == 0 && s.Partner != 0) || s.Score < 0 || s.Score > 1_000_000) {
			return fmt.Errorf("invalid checkpoint")
		}
		if len(p.Records[i]) > 10 {
			return fmt.Errorf("too many records")
		}
		for _, r := range p.Records[i] {
			if r.Level < 1 || r.Level > count || r.Score < 0 || r.Score > 1_000_000 || (r.Completed && r.Level != count) {
				return fmt.Errorf("invalid record")
			}
		}
	}
	return nil
}
func LoadProgress(path string, count int) (Profile, error) {
	if path == "" {
		return DefaultProfile(), nil
	}
	f, e := os.Open(path)
	if os.IsNotExist(e) {
		return DefaultProfile(), nil
	}
	if e != nil {
		return DefaultProfile(), e
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, 32769))
	if e != nil {
		return DefaultProfile(), e
	}
	if len(b) > 32768 {
		return DefaultProfile(), fmt.Errorf("oversized profile")
	}
	p := Profile{}
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if e = d.Decode(&p); e != nil {
		return DefaultProfile(), e
	}
	if e = d.Decode(new(any)); e != io.EOF {
		return DefaultProfile(), fmt.Errorf("trailing profile data")
	}
	if e = p.validate(count); e != nil {
		return DefaultProfile(), e
	}
	return p, nil
}
func SaveProgress(path string, p Profile, count int) error {
	if path == "" {
		return fmt.Errorf("no storage path")
	}
	if e := p.validate(count); e != nil {
		return e
	}
	b, e := json.MarshalIndent(p, "", "  ")
	if e != nil {
		return e
	}
	dir := filepath.Dir(path)
	if e = os.MkdirAll(dir, 0700); e != nil {
		return e
	}
	f, e := os.CreateTemp(dir, ".campaign-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	if _, e = f.Write(append(b, '\n')); e == nil {
		e = f.Sync()
	}
	closeErr := f.Close()
	if e != nil {
		return e
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}
func (p *Profile) AddRecord(mode int, r Record) {
	p.Records[mode] = append(p.Records[mode], r)
	sort.SliceStable(p.Records[mode], func(i, j int) bool {
		a, b := p.Records[mode][i], p.Records[mode][j]
		if a.Score != b.Score {
			return a.Score > b.Score
		}
		if a.Completed != b.Completed {
			return a.Completed
		}
		return a.Level > b.Level
	})
	if len(p.Records[mode]) > 10 {
		p.Records[mode] = p.Records[mode][:10]
	}
}
func (c *Campaign) Checkpoint() Checkpoint {
	return Checkpoint{c.Index, c.startLives, c.startSecondLives, c.startScore}
}
func ResumeCampaign(levels []Level, coop bool, s Checkpoint) (*Campaign, error) {
	p := DefaultProfile()
	mode := 0
	if coop {
		mode = 1
	}
	p.Saves[mode] = &s
	if e := p.validate(len(levels)); e != nil {
		return nil, e
	}
	c, e := NewCampaign(levels)
	if e != nil {
		return nil, e
	}
	c.Index, c.Coop, c.startLives, c.startSecondLives, c.startScore = s.Level, coop, s.Lives, s.Partner, s.Score
	c.Retry()
	return c, nil
}
