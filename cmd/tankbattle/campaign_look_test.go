package main

import (
	"bytes"
	"testing"
)

func TestCampaignLooks(t *testing.T) {
	if len(campaignLooks) != 35 || mapLook(3) != yardNight || mapLook(13) != winter {
		t.Fatal(campaignLooks)
	}
	used := map[landscape]bool{}
	var rasters [][]byte
	for _, look := range campaignLooks {
		used[look] = true
	}
	if len(used) != 6 {
		t.Fatal("missing palettes", used)
	}
	for i := range landColors {
		k := yardKey{material: '.', seed: 0, look: landscape(i)}
		p := paintNightYard(k).Pix
		for _, q := range rasters {
			if bytes.Equal(p, q) {
				t.Fatal("reused floor palette", i)
			}
		}
		rasters = append(rasters, p)
	}
}
