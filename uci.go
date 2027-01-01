package gopasswall

import (
	"context"

	passwallapp "github.com/nomssc/go-passwall/tools/app"
)

// Configuerer is the subset of the Passwall2 UCI client used by [UCI].
type Configuerer interface {
	// Global returns a handle for the "global" section.
	Global() *passwallapp.Global
	// NodeList returns a handle for the "nodes" section.
	NodeList() *passwallapp.NodeList
	// SubscriptionList returns a handle for the "subscribe_list" section.
	SubscriptionList() *passwallapp.SubscriptionList
	// CommitContext persists pending changes below path.
	CommitContext(ctx context.Context, path ...string) error
	// RevertContext discards pending changes below path.
	RevertContext(ctx context.Context, path ...string) error
}

// UCI extends the Passwall2 UCI component with node and subscription
// capabilities.
type UCI struct {
	config      Configuerer
	measurement Measurer
	update      Updater
}

// UCI returns access to the Passwall2 UCI configuration.
func (p *Passwall) UCI() *UCI {
	return p.uci
}

// Global returns a handle for the Passwall2 "global" configuration section.
func (u *UCI) Global() *Global {
	return &Global{global: u.config.Global()}
}

// NodeList returns a handle for the Passwall2 "nodes" configuration section.
func (u *UCI) NodeList() *NodeList {
	return &NodeList{
		list: u.config.NodeList(),

		measurement: u.measurement,
	}
}

// SubscriptionList returns a handle for the Passwall2 "subscribe_list"
// configuration section.
func (u *UCI) SubscriptionList() *SubscriptionList {
	return &SubscriptionList{
		list: u.config.SubscriptionList(),

		update: u.update,
	}
}

// Commit persists pending changes below path.
func (u *UCI) Commit(path ...string) error {
	return u.CommitContext(context.Background(), path...)
}

// Revert discards pending changes below path.
func (u *UCI) Revert(path ...string) error {
	return u.RevertContext(context.Background(), path...)
}

// CommitContext persists pending changes below path.
func (u *UCI) CommitContext(ctx context.Context, path ...string) error {
	return u.config.CommitContext(ctx, path...)
}

// RevertContext discards pending changes below path.
func (u *UCI) RevertContext(ctx context.Context, path ...string) error {
	return u.config.RevertContext(ctx, path...)
}
