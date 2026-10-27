package gopasswall

import (
	"bytes"
	"context"
	"errors"
	gouci "fastswitch/internal/pkg/go-uci"
	"fmt"
	"os/exec"
	"strings"
)

var (
	ErrFaultyUCI = errors.New("go-passwall: quering uci resulted in failure")
	ErrNoNodes   = errors.New("go-passwall: no nodes to present")
)

type Carrier interface {
	Carry() []string
}

type runner interface {
	RunContext(ctx context.Context, command string, arguments []string) (string, error)
}

type fetcher interface {
	ShowContext(ctx context.Context, path []string) ([][]gouci.Option, error)
	GetContext(ctx context.Context, path []string) (string, error)
}

type pusher interface {
	CommitContext(ctx context.Context, path []string) error
	SetContext(ctx context.Context, path []string, value string) error
	RevertContext(ctx context.Context, path []string) error
}

type test struct {
	handler  string
	strategy string
	rate     int
}

type skala struct {
	proto Carrier
	exe   runner

	options fetcher
	changes pusher

	test *test

	name string
}

func (s *skala) AllNodesContext(ctx context.Context) ([][]gouci.Option, error) {
	sections, err := s.options.ShowContext(ctx, []string{s.name})
	if err != nil {
		return nil, fmt.Errorf("%w. %w", ErrFaultyUCI, err)
	}

	return sections, nil
}

type ProtoDefault struct{}

func NewProtoDefault() *ProtoDefault {
	return &ProtoDefault{}
}

func (p *ProtoDefault) Carry() []string {
	return []string{}
}

type ProtoSSH struct {
	username string
	address  string
	port     int
	key      string

	options []string

	name string
}

func NewProtoSSH(username, address string, port int, key string) *ProtoSSH {
	return &ProtoSSH{
		username: username,
		address:  address,
		port:     port,
		key:      key,

		options: []string{
			"-o", "BatchMode=yes",
			"-o", "IdentitiesOnly=yes",
			"-o", "PasswordAuthentication=no",
			"-o", "KbdInteractiveAuthentication=no",
			"-o", "StrictHostKeyChecking=accept-new",
			"-o", "ConnectTimeout=5",
			"-o", "ServerAliveInterval=5",
			"-o", "ServerAliveCountMax=2",
			"-o", "LogLevel=ERROR",
			"-T",
		},

		name: "ssh",
	}
}

func (p *ProtoSSH) Carry() []string {
	proto := []string{p.name}
	proto = append(proto, p.options...)
	proto = append(proto, "-i", p.key, "-p", fmt.Sprintf("%v", p.port), fmt.Sprintf("%s@%s", p.username, p.address))

	return proto
}

var (
	errExecutionFall = errors.New("exe: unexpected execution fall")
)

type exe struct{}

func (e *exe) RunContext(ctx context.Context, command string, arguments []string) (string, error) {
	var stdout, stderr bytes.Buffer

	c := exec.CommandContext(ctx, command, arguments...)
	c.Stdout = &stdout
	c.Stderr = &stderr

	err := c.Run()
	if err != nil {
		return "", fmt.Errorf("%w. %s", errExecutionFall, strings.TrimSpace(stderr.String()))
	}

	return stdout.String(), nil
}
