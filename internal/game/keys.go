package game

import (
	"fmt"
	"strings"
)

type Action int

const (
	Up Action = iota
	Right
	Down
	Left
	Fire
	ActionCount
)

var actionNames = [...]string{"UP", "RIGHT", "DOWN", "LEFT", "FIRE"}

func (a Action) Label() string {
	if a < 0 || a >= ActionCount {
		return "?"
	}
	return actionNames[a]
}

// Keys are local simultaneous-combat bindings. Menu commands are reserved.
type Keys [2][ActionCount]string

func DefaultKeys() Keys {
	return Keys{{"W", "D", "S", "A", "SPACE"}, {"UP", "RIGHT", "DOWN", "LEFT", "ENTER"}}
}

func KeyAssignable(key string) bool {
	if len(key) == 1 && strings.Contains("ABCDEFGHIJKLMNOPQRSTUVWXYZ", key) {
		return key != "M" && key != "R"
	}
	switch key {
	case "UP", "RIGHT", "DOWN", "LEFT", "SPACE", "ENTER":
		return true
	}
	return false
}
func (k *Keys) Bind(player int, action Action, key string) error {
	if player < 0 || player >= len(k) || action < 0 || action >= ActionCount {
		return fmt.Errorf("INVALID ACTION")
	}
	if !KeyAssignable(key) {
		return fmt.Errorf("RESERVED OR UNSUPPORTED")
	}
	for i, actions := range k {
		for j, bound := range actions {
			if key == bound && (i != player || j != int(action)) {
				return fmt.Errorf("ALREADY ASSIGNED")
			}
		}
	}
	k[player][action] = key
	return nil
}
