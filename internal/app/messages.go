package app

import "jumpossh/internal/i18n"

func init() {
	i18n.Register(i18n.EN, map[string]string{
		"app.export_short_pass":  "the passphrase must be at least %d characters long",
		"sftp.pick_download":     "Save file",
		"sftp.pick_download_dir": "Choose the folder to save into",
		"sftp.pick_upload":       "Choose files to upload",
		"sftp.pick_upload_dir":   "Choose a folder to upload",
		"app.no_update":          "there is no update to install",
		"app.update_sessions":    "%d connection(s) are open and the update restarts the program: close them or confirm the restart",
		"app.update_manual":      "this installation cannot update itself: update it with the package manager or download the new version",
		"app.update_bad_key":     "this build has an invalid update signing key: updates are disabled",
		"app.sshconfig_title":    "Import from an SSH config file",
		"app.sshconfig_none":     "no hosts found in %s",
		"app.sshconfig_read":     "cannot read %s: %v",
	})
	i18n.Register(i18n.RU, map[string]string{
		"app.export_short_pass":  "парольная фраза должна быть не короче %d символов",
		"sftp.pick_download":     "Сохранить файл",
		"sftp.pick_download_dir": "Выберите папку для сохранения",
		"sftp.pick_upload":       "Выберите файлы для отправки",
		"sftp.pick_upload_dir":   "Выберите папку для отправки",
		"app.no_update":          "нет обновления для установки",
		"app.update_sessions":    "открыто подключений: %d, а обновление перезапускает программу: закройте их или подтвердите перезапуск",
		"app.update_manual":      "эта установка не может обновиться сама: обновите её через менеджер пакетов или скачайте новую версию",
		"app.update_bad_key":     "в этой сборке неверный ключ подписи обновлений: обновления отключены",
		"app.sshconfig_title":    "Импорт из файла настроек SSH",
		"app.sshconfig_none":     "в %s не найдено ни одного узла",
		"app.sshconfig_read":     "не удалось прочитать %s: %v",
	})
}
