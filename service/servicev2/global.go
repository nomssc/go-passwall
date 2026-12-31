package servicev2

// Global provides access to the Passwall2 "global" configuration section.
type Global struct {
	gouci Configuerer
}

// Global returns a handle for the Passwall2 "global" configuration section.
func (u *UCI) Global() *Global {
	return &Global{gouci: u.gouci}
}

// Node returns the handle for the "node" option in the "global" section.
func (g *Global) Node() *Value {
	return &Value{
		gouci: g.gouci,

		path: []string{"@global[0]", "node"},
	}
}
