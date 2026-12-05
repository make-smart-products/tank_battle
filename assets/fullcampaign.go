package assets

import (
	"embed"
	"fmt"
	"path"
	"strings"
)

//go:embed levels/*.json
var numbered embed.FS

// FullCampaign loads the five legacy maps followed by exactly 30 numbered maps.
func FullCampaign() ([][]byte, error) {
	out := Campaign()
	entries, e := numbered.ReadDir("levels")
	if e != nil {
		return nil, e
	}
	for i := 6; i <= 35; i++ {
		prefix := fmt.Sprintf("%02d-", i)
		name := ""
		for _, f := range entries {
			if strings.HasPrefix(f.Name(), prefix) {
				if name != "" {
					return nil, fmt.Errorf("duplicate map %d", i)
				}
				name = f.Name()
			}
		}
		if name == "" {
			return nil, fmt.Errorf("missing map %d", i)
		}
		b, e := numbered.ReadFile(path.Join("levels", name))
		if e != nil {
			return nil, e
		}
		out = append(out, b)
	}
	return out, nil
}
