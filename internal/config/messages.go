package config

import "jumpossh/internal/i18n"

func init() {
	i18n.Register(i18n.EN, map[string]string{
		"cfg.fields_required":  "fill in all required fields",
		"cfg.file_not_found":   "file not found: %s",
		"cfg.host_format":      "enter an IP address or DNS name without protocol and port (IPv6 without square brackets)",
		"cfg.line_error":       "%s, line %d: %v",
		"cfg.line_fields":      "%s, line %d: %d required fields and an optional password at the end are expected",
		"cfg.line_required":    "%s, line %d: fill in all required fields",
		"cfg.login_format":     "invalid login format",
		"cfg.name_chars":       "the name must not contain ; or line breaks",
		"cfg.row_error":        "line %d: %v",
		"cfg.name_required":    "fill in the name",
		"cfg.password_newline": "the password must not contain line breaks",
		"cfg.port_range":       "the port must be a number from 1 to 65535",
	})
	i18n.Register(i18n.RU, map[string]string{
		"cfg.fields_required":  "заполните все обязательные поля",
		"cfg.file_not_found":   "не найден файл: %s",
		"cfg.host_format":      "укажите IP-адрес или DNS-имя без протокола и порта (IPv6 без квадратных скобок)",
		"cfg.line_error":       "%s, строка %d: %v",
		"cfg.line_fields":      "%s, строка %d: нужно %d обязательных полей и необязательный пароль в конце",
		"cfg.line_required":    "%s, строка %d: заполните все обязательные поля",
		"cfg.login_format":     "недопустимый формат логина",
		"cfg.name_chars":       "название не должно содержать ; и переносов строк",
		"cfg.row_error":        "строка %d: %v",
		"cfg.name_required":    "заполните название",
		"cfg.password_newline": "пароль не может содержать переносы строк",
		"cfg.port_range":       "порт должен быть числом от 1 до 65535",
	})
}
