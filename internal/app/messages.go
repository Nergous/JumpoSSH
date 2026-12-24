package app

import "jumpossh/internal/i18n"

func init() {
	i18n.Register(i18n.EN, map[string]string{
		"app.export_short_pass": "the passphrase must be at least %d characters long",
		"app.sshconfig_title":   "Import from an SSH config file",
		"app.sshconfig_none":    "no hosts found in %s",
		"app.sshconfig_read":    "cannot read %s: %v",
		"app.editor_title":      "Choose the editor program",
		"app.export_need_pass":  "enter a passphrase to export passwords",
		"app.export_title":      "Export servers",
		"app.filter_json":       "JumpoSSH export (*.json)",
		"app.filter_programs":   "Programs",
		"app.import_bad_format": "this is not a JumpoSSH export file",
		"app.import_bad_pass":   "wrong passphrase or damaged file",
		"app.import_title":      "Import servers",
		"app.import_too_big":    "the file is too large",
		"app.server_not_found":  "server not found: reload the list",
	})
	i18n.Register(i18n.RU, map[string]string{
		"app.export_short_pass": "парольная фраза должна быть не короче %d символов",
		"app.sshconfig_title":   "Импорт из файла настроек SSH",
		"app.sshconfig_none":    "в %s не найдено ни одного узла",
		"app.sshconfig_read":    "не удалось прочитать %s: %v",
		"app.editor_title":      "Выберите программу-редактор",
		"app.export_need_pass":  "введите парольную фразу, чтобы экспортировать пароли",
		"app.export_title":      "Экспорт серверов",
		"app.filter_json":       "Экспорт JumpoSSH (*.json)",
		"app.filter_programs":   "Программы",
		"app.import_bad_format": "это не файл экспорта JumpoSSH",
		"app.import_bad_pass":   "неверная парольная фраза или файл повреждён",
		"app.import_title":      "Импорт серверов",
		"app.import_too_big":    "файл слишком большой",
		"app.server_not_found":  "сервер не найден: обновите список",
	})
}
