package assets

import _ "embed"

//go:embed levels/depot.json
var depot []byte

//go:embed levels/crossroads.json
var crossroads []byte

//go:embed levels/signal.json
var signal []byte

//go:embed levels/citadel.json
var citadel []byte

// Campaign returns the original embedded level JSON in campaign order.
func Campaign() [][]byte {
	return [][]byte{Arena, depot, crossroads, signal, citadel}
}
