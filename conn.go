package gopasswall

import "fmt"

type ConnDefault struct{}

func NewConnDefault() *ConnDefault {
	return &ConnDefault{}
}

func (c *ConnDefault) Credentials() []string {
	return []string{}
}

type ConnSSH struct {
	user    string
	address string
	port    int
	key     string
	options []string

	handler string
}

func NewConnSSH(user, address string, port int, key string) *ConnSSH {
	return &ConnSSH{
		user:    user,
		address: address,
		port:    port,
		key:     key,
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

		handler: "ssh",
	}
}

func (c *ConnSSH) Credentials() []string {
	proto := []string{c.handler}
	proto = append(proto, c.options...)
	proto = append(proto, "-i", c.key, "-p", fmt.Sprintf("%v", c.port), fmt.Sprintf("%s@%s", c.user, c.address))

	return proto
}
