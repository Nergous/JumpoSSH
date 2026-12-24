package tunnel

import "jumpossh/internal/i18n"

func init() {
	i18n.Register(i18n.EN, map[string]string{
		"tunnel.port_busy":     "%s is already used by another program",
		"tunnel.port_denied":   "the system does not allow listening on %s",
		"tunnel.listen":        "cannot listen on %s: %v",
		"tunnel.remote_listen": "the server did not open %s: the port is in use there or forwarding is not allowed (%v)",
		"tunnel.target":        "no connection to %s: %v",
		"tunnel.forbidden":     "the server does not allow port forwarding (AllowTcpForwarding)",
		"tunnel.not_connected": "Connect to the server first: a tunnel uses its connection",
		"tunnel.unknown":       "This tunnel no longer exists",
	})
	i18n.Register(i18n.RU, map[string]string{
		"tunnel.port_busy":     "%s уже занят другой программой",
		"tunnel.port_denied":   "система не разрешает слушать %s",
		"tunnel.listen":        "не удалось слушать %s: %v",
		"tunnel.remote_listen": "сервер не открыл %s: порт там занят или проброс запрещён (%v)",
		"tunnel.target":        "нет соединения с %s: %v",
		"tunnel.forbidden":     "сервер не разрешает проброс портов (AllowTcpForwarding)",
		"tunnel.not_connected": "Сначала подключитесь к серверу: туннель использует его соединение",
		"tunnel.unknown":       "Этого туннеля больше нет",
	})
}
