package game

import (
	"github.com/make-smart-products/tank_battle/assets"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestFullCampaign(t *testing.T) {
	all, e := assets.FullCampaign()
	if e != nil {
		t.Fatal(e)
	}
	if len(all) != 35 {
		t.Fatal(len(all))
	}
	seen := map[string]bool{}
	names := map[string]bool{}
	for i, b := range all {
		l, e := Parse(b)
		if e != nil {
			t.Fatalf("%d: %v", i+1, e)
		}
		k := strings.Join(l.Rows, " ")
		if seen[k] || names[l.Name] {
			t.Fatal("duplicate", i+1)
		}
		seen[k] = true
		names[l.Name] = true
		if len(l.Rows) != 13 || len(l.Rows[0]) != 15 {
			t.Fatal("map dimensions", i+1)
		}
	}
}
func TestCampaignProfileRoundtrip(t *testing.T) {
	file := filepath.Join(t.TempDir(), "nested", "campaign.json")
	t.Setenv("TANK_BATTLE_PROGRESS", file)
	if p, e := ProgressPath(); p != file || e != nil {
		t.Fatal(p, e)
	}
	p, e := LoadProgress(file, 35)
	if e != nil || !reflect.DeepEqual(p, DefaultProfile()) {
		t.Fatal(p, e)
	}
	p.Language = "ru"
	p.Saves[0] = &Checkpoint{1, 2, 0, 100}
	p.Saves[1] = &Checkpoint{2, 0, 2, 200}
	for i := 0; i < 16; i++ {
		p.AddRecord(0, Record{2, i * 100, false})
	}
	p.AddRecord(1, Record{35, 27500, true})
	if len(p.Records[0]) != 10 || p.Records[0][0].Score != 1500 || p.Records[0][9].Score != 600 {
		t.Fatal(p.Records)
	}
	if e := SaveProgress(file, p, 35); e != nil {
		t.Fatal(e)
	}
	got, e := LoadProgress(file, 35)
	if e != nil || !reflect.DeepEqual(got, p) {
		t.Fatal(got, e)
	}
	c, e := ResumeCampaign(bundled(t), true, *got.Saves[1])
	if e != nil || c.Index != 2 || c.World.Lives != 0 || c.World.Second.Lives != 2 || c.World.Score != 200 {
		t.Fatal(c, e)
	}
	c.World.Score = 999
	c.Retry()
	if c.World.Score != 200 {
		t.Fatal("retry did not restore checkpoint")
	}
	p.Language = "en"
	if e := SaveProgress(file, p, 35); e != nil {
		t.Fatal(e)
	}
	got, e = LoadProgress(file, 35)
	if e != nil || got.Language != "en" {
		t.Fatal(got, e)
	}
}
func TestMalformedProfilePreserved(t *testing.T) {
	f := filepath.Join(t.TempDir(), "campaign.json")
	b := []byte(`{"Version":1,"Language":"ru","Saves":[{"Level":35,"Lives":3},null],"Records":[[],[]]}`)
	if e := os.WriteFile(f, b, 0600); e != nil {
		t.Fatal(e)
	}
	p, e := LoadProgress(f, 35)
	if e == nil || !reflect.DeepEqual(p, DefaultProfile()) {
		t.Fatal(p, e)
	}
	got, e := os.ReadFile(f)
	if e != nil || string(got) != string(b) {
		t.Fatal("file overwritten")
	}
	if _, e = ResumeCampaign(bundled(t), false, Checkpoint{5, 2, 0, 100}); e == nil {
		t.Fatal("accepted out-of-range")
	}
}
