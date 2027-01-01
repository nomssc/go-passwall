package app

// Global provides access to the Passwall2 "global" configuration section.
type Global struct {
	config Configuerer
}

// Global returns a handle for the Passwall2 "global" configuration section.
func (u *UCI) Global() *Global {
	return &Global{config: u.config}
}

// Node returns the handle for the "node" option in the "global" section.
func (g *Global) Node() *Value {
	return &Value{
		config: g.config,

		path: []string{"@global[0]", "node"},
	}
}
