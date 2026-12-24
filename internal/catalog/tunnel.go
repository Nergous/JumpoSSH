package catalog

import (
	"errors"
	"net"
	"strings"

	"jumpossh/internal/config"
	"jumpossh/internal/i18n"
	"jumpossh/internal/transfer"
)

const (
	maxTunnels = 50 // per server
	loopback   = "127.0.0.1"
	localhost  = "localhost"
)

// Types of a tunnel; they are the ones of package tunnel, which does the forwarding.
const (
	TunnelLocal   = "local"
	TunnelRemote  = "remote"
	TunnelDynamic = "dynamic"
)

// Tunnel is a port forwarded over the connection to a server.
type Tunnel struct {
	// ID is unique among the tunnels of a server.
	ID   string `json:"id"`
	Name string `json:"name,omitempty"`
	Type string `json:"type"`
	// BindHost and BindPort are listened on: on this computer, or on the server for TunnelRemote.
	// An empty BindHost is 127.0.0.1: nobody else can use the port.
	BindHost string `json:"bindHost,omitempty"`
	BindPort int    `json:"bindPort"`
	// Host and Port are where the connections go, seen from the other end. An empty Host is localhost.
	Host string `json:"host,omitempty"`
	Port int    `json:"port,omitempty"`
	// Auto starts the tunnel when the server is connected.
	Auto bool `json:"auto,omitempty"`
}

// ListenHost is BindHost with its default.
func (t Tunnel) ListenHost() string {
	if t.BindHost == "" {
		return loopback
	}
	return t.BindHost
}

// TargetHost is Host with its default.
func (t Tunnel) TargetHost() string {
	if t.Host == "" {
		return localhost
	}
	return t.Host
}

func (t *Tunnel) normalize() {
	if t.ID == "" {
		t.ID = NewID()
	}
	t.Name = strings.TrimSpace(t.Name)
	t.BindHost = strings.Trim(strings.TrimSpace(t.BindHost), "[]")
	t.Host = strings.Trim(strings.TrimSpace(t.Host), "[]")
	if t.Type == TunnelDynamic {
		t.Host, t.Port = "", 0
	}
}

func (t Tunnel) validate() error {
	if t.Name != "" {
		if err := validName(t.Name); err != nil {
			return err
		}
	}
	switch t.Type {
	case TunnelLocal, TunnelRemote, TunnelDynamic:
	default:
		return errors.New(i18n.T("model.tunnel_type"))
	}
	if t.BindHost != "" && t.BindHost != localhost && net.ParseIP(t.BindHost) == nil {
		return errors.New(i18n.T("model.tunnel_bind"))
	}
	if err := config.ValidatePort(t.BindPort); err != nil {
		return err
	}
	if t.Type == TunnelDynamic {
		return nil
	}
	if t.Host != "" {
		if err := config.ValidateHost(t.Host); err != nil {
			return err
		}
	}
	return config.ValidatePort(t.Port)
}

func validTunnels(list []Tunnel) error {
	if len(list) > maxTunnels {
		return errors.New(i18n.T("model.tunnels_many", maxTunnels))
	}
	seen := map[string]bool{}
	for i, t := range list {
		err := t.validate()
		if err == nil && (t.ID == "" || seen[t.ID]) {
			err = errors.New(i18n.T("model.bad_id"))
		}
		if err != nil {
			return errors.New(i18n.T("model.tunnel_row", i+1, err))
		}
		seen[t.ID] = true
	}
	return nil
}

func tunnelItems(list []Tunnel) []transfer.TunnelItem {
	var out []transfer.TunnelItem
	for _, t := range list {
		out = append(out, transfer.TunnelItem{Name: t.Name, Type: t.Type, BindHost: t.BindHost, BindPort: t.BindPort, Host: t.Host, Port: t.Port, Auto: t.Auto})
	}
	return out
}

func fromTunnelItems(list []transfer.TunnelItem) []Tunnel {
	var out []Tunnel
	for _, t := range list {
		out = append(out, Tunnel{ID: NewID(), Name: t.Name, Type: t.Type, BindHost: t.BindHost, BindPort: t.BindPort, Host: t.Host, Port: t.Port, Auto: t.Auto})
	}
	return out
}
