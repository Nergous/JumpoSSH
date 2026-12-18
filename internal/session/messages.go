package session

import "jumpossh/internal/i18n"

func init() {
	i18n.Register(i18n.EN, map[string]string{
		"session.not_connected": "the session is not connected yet",
	})
	i18n.Register(i18n.RU, map[string]string{
		"session.not_connected": "сеанс ещё не подключён",
	})
}
