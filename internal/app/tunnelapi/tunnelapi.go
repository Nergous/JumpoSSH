package tunnelapi

import (
	"jumpossh/internal/catalog"
	"jumpossh/internal/tunnel"
)

// Service serves the tunnels.
type Service struct {
	hub *tunnel.Hub
}

// New creates the service.
func New(hub *tunnel.Hub) *Service { return &Service{hub: hub} }

// Rules returns what tunnel.Hub.Rules needs: the saved tunnels of a server, none for a server that is not
// in the list (a quick connection, a deleted server).
func Rules(cat *catalog.Catalog) func(serverID string) ([]tunnel.Rule, error) {
	return func(serverID string) ([]tunnel.Rule, error) {
		cfg, err := cat.Load()
		if err != nil {
			return nil, err
		}
		s, _ := cfg.ServerByID(serverID)
		var out []tunnel.Rule
		for _, t := range s.Tunnels {
			out = append(out, tunnel.Rule{
				ID: t.ID, Type: t.Type, BindHost: t.ListenHost(), BindPort: t.BindPort, Host: t.TargetHost(), Port: t.Port, Auto: t.Auto,
			})
		}
		return out, nil
	}
}

// TunnelStates returns the tunnels of a server that are not off; changes come as "tunnel:state" events.
func (s *Service) TunnelStates(serverID string) []tunnel.Status { return s.hub.List(serverID) }

// SwitchTunnel turns a tunnel of a connected server on or off.
func (s *Service) SwitchTunnel(serverID, tunnelID string, on bool) error {
	return s.hub.Switch(serverID, tunnelID, on)
}
