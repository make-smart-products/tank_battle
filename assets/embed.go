// Package assets contains the original bundled game content.
package assets

import _ "embed"

// Arena is the source JSON for the prototype level.
//
//go:embed levels/foundry.json
var Arena []byte
