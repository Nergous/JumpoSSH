package updateapi

import "jumpossh/internal/i18n"

func init() {
	i18n.Register(i18n.EN, map[string]string{
		"app.no_update":       "there is no update to install",
		"app.update_sessions": "%d connection(s) are open and the update restarts the program: close them or confirm the restart",
		"app.update_manual":   "this installation cannot update itself: update it with the package manager or download the new version",
		"app.update_bad_key":  "this build has an invalid update signing key: updates are disabled",
	})
	i18n.Register(i18n.RU, map[string]string{
		"app.no_update":       "нет обновления для установки",
		"app.update_sessions": "открыто подключений: %d, а обновление перезапускает программу: закройте их или подтвердите перезапуск",
		"app.update_manual":   "эта установка не может обновиться сама: обновите её через менеджер пакетов или скачайте новую версию",
		"app.update_bad_key":  "в этой сборке неверный ключ подписи обновлений: обновления отключены",
	})
}
