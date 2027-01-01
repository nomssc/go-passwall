package gopasswall

import "context"

// Controller is the subset of the init.d client used to control the Passwall2
// service.
type Controller interface {
	// StartContext starts the service.
	StartContext(ctx context.Context) error
	// StopContext stops the service.
	StopContext(ctx context.Context) error
	// RestartContext restarts the service.
	RestartContext(ctx context.Context) error
	// EnableContext enables the service to run on startup.
	EnableContext(ctx context.Context) error
	// DisableContext prevents the service from running on startup.
	DisableContext(ctx context.Context) error
}

// InitD provides lifecycle control for the Passwall2 service.
type InitD struct {
	control Controller
}

// InitD returns lifecycle control for the Passwall2 service.
func (p *Passwall) InitD() *InitD {
	return p.initd
}

// Start starts the Passwall2 service.
func (i *InitD) Start() error {
	return i.StartContext(context.Background())
}

// Stop stops the Passwall2 service.
func (i *InitD) Stop() error {
	return i.StopContext(context.Background())
}

// Restart restarts the Passwall2 service.
func (i *InitD) Restart() error {
	return i.RestartContext(context.Background())
}

// Enable enables the Passwall2 service to run on startup.
func (i *InitD) Enable() error {
	return i.EnableContext(context.Background())
}

// Disable prevents the Passwall2 service from running on startup.
func (i *InitD) Disable() error {
	return i.DisableContext(context.Background())
}

// StartContext starts the Passwall2 service.
func (i *InitD) StartContext(ctx context.Context) error {
	return i.control.StartContext(ctx)
}

// StopContext stops the Passwall2 service.
func (i *InitD) StopContext(ctx context.Context) error {
	return i.control.StopContext(ctx)
}

// RestartContext restarts the Passwall2 service.
func (i *InitD) RestartContext(ctx context.Context) error {
	return i.control.RestartContext(ctx)
}

// EnableContext enables the Passwall2 service to run on startup.
func (i *InitD) EnableContext(ctx context.Context) error {
	return i.control.EnableContext(ctx)
}

// DisableContext prevents the Passwall2 service from running on startup.
func (i *InitD) DisableContext(ctx context.Context) error {
	return i.control.DisableContext(ctx)
}
