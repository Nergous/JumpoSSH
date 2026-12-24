package app

import "jumpossh/internal/i18n"

func init() {
	i18n.Register(i18n.EN, map[string]string{
		"app.export_short_pass": "the passphrase must be at least %d characters long",
		"app.sshconfig_title":   "Import from an SSH config file",
		"app.sshconfig_none":    "no hosts found in %s",
		"app.sshconfig_read":    "cannot read %s: %v",
	})
	i18n.Register(i18n.RU, map[string]string{
		"app.export_short_pass": "парольная фраза должна быть не короче %d символов",
		"app.sshconfig_title":   "Импорт из файла настроек SSH",
		"app.sshconfig_none":    "в %s не найдено ни одного узла",
		"app.sshconfig_read":    "не удалось прочитать %s: %v",
	})
}
