package gopasswall

import passwallapp "github.com/nomssc/go-passwall/tools/app"

// Global provides access to the Passwall2 "global" configuration section.
type Global struct {
	global *passwallapp.Global
}

// Node returns the handle for the "node" option in the "global" section.
func (g *Global) Node() *Value {
	return &Value{value: g.global.Node()}
}
