//go:build windows

package sshchain

import (
	"net"
	"time"

	"github.com/Microsoft/go-winio"
)

// dialAgent connects to the Windows OpenSSH agent service, if it is running.
func dialAgent() net.Conn {
	timeout := 2 * time.Second
	conn, err := winio.DialPipe(`\\.\pipe\openssh-ssh-agent`, &timeout)
	if err != nil {
		return nil
	}
	return conn
}
