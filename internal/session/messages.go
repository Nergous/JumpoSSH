package session

import "jumpossh/internal/i18n"

func init() {
	i18n.Register(i18n.EN, map[string]string{
		"session.not_connected": "the session is not connected yet",
		"app.bad_session":       "invalid session id",
		"app.cancelled":         "Connection cancelled",
		"app.closed":            "Session closed",
		"app.ended":             "Session ended",
		"app.exit_code":         "Session ended. Exit code: %d",
		"app.lost":              "Connection lost",
		"app.password_title":    "SSH: password",
	})
	i18n.Register(i18n.RU, map[string]string{
		"session.not_connected": "сеанс ещё не подключён",
		"app.bad_session":       "неверный идентификатор сеанса",
		"app.cancelled":         "Подключение отменено",
		"app.closed":            "Сеанс закрыт",
		"app.ended":             "Сеанс завершён",
		"app.exit_code":         "Сеанс завершён. Код выхода: %d",
		"app.lost":              "Соединение потеряно",
		"app.password_title":    "SSH: ввод пароля",
	})
}
