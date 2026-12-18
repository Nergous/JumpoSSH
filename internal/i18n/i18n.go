// Package i18n holds the texts produced on the Go side (errors, SSH prompts, file
// headers) in the languages of the UI. The frontend picks the language and passes it
// with App.SetLanguage; everything else is looked up here at the moment a message is made.
package i18n

import (
	"fmt"
	"sync/atomic"
)

const (
	EN = "en"
	RU = "ru"
)

var current atomic.Value // string

func init() { current.Store(EN) }

// Supported reports whether lang has a catalogue.
func Supported(lang string) bool {
	_, ok := catalogues[lang]
	return ok
}

// Set selects the language of messages created from now on; unknown values are ignored.
func Set(lang string) {
	if Supported(lang) {
		current.Store(lang)
	}
}

// Current returns the selected language code.
func Current() string { return current.Load().(string) }

// T returns the message for key in the current language (English when missing there,
// the key itself when missing everywhere), formatted with fmt.Sprintf when args are given.
func T(key string, args ...any) string {
	msg, ok := catalogues[Current()][key]
	if !ok {
		if msg, ok = catalogues[EN][key]; !ok {
			return key
		}
	}
	if len(args) == 0 {
		return msg
	}
	return fmt.Sprintf(msg, args...)
}

// Register adds messages to the catalogue of lang. Packages call it from init() in their own
// files (see messages_*.go) so that texts live next to the code that uses them.
// A key that already exists is kept: the base catalogue below wins.
func Register(lang string, msgs map[string]string) {
	cat, ok := catalogues[lang]
	if !ok {
		return
	}
	for k, v := range msgs {
		if _, exists := cat[k]; !exists {
			cat[k] = v
		}
	}
}

var catalogues = map[string]map[string]string{
	EN: {
		"cfg.name_required":     "fill in the name",
		"cfg.name_chars":        "the name must not contain ; or line breaks",
		"cfg.fields_required":   "fill in all required fields",
		"cfg.port_range":        "the port must be a number from 1 to 65535",
		"cfg.host_format":       "enter an IP address or DNS name without protocol and port (IPv6 without square brackets)",
		"cfg.login_format":      "invalid login format",
		"cfg.password_newline":  "the password must not contain line breaks",
		"cfg.file_not_found":    "file not found: %s",
		"cfg.line_fields":       "%s, line %d: %d required fields and an optional password at the end are expected",
		"cfg.line_required":     "%s, line %d: fill in all required fields",
		"cfg.line_error":        "%s, line %d: %v",
		"cfg.row_error":         "line %d: %v",
		"app.password_conflict": "different passwords for the same login %s: use one password",
		"app.store_error":       "could not save the password to the system credential store: %v",
		"app.export_title":      "Export servers",
		"app.import_title":      "Import servers",
		"app.filter_json":       "JumpoSSH export (*.json)",
		"app.editor_title":      "Choose the editor program",
		"app.filter_programs":   "Programs",
		"app.import_bad_format": "this is not a JumpoSSH export file",
		"app.import_bad_pass":   "wrong passphrase or damaged file",
		"app.import_too_big":    "the file is too large",
		"app.import_row":        "%s, row %d: %v",
		"app.export_need_pass":  "enter a passphrase to export passwords",
		"app.title":             "JumpoSSH",
		"app.jumps_row":         "Jump hosts, row %d: %v",
		"app.servers_row":       "Servers, row %d: %v",
		"app.server_not_found":  "server not found: reload the list",
		"app.bad_session":       "invalid session id",
		"app.cancelled":         "Connection cancelled",
		"app.exit_code":         "Session ended. Exit code: %d",
		"app.ended":             "Session ended",
		"app.closed":            "Session closed",
		"app.lost":              "Connection lost",
		"app.password_title":    "SSH: password",
		"app.servers_header":    "# Format: Name;Host;User;Port\n# Passwords are kept in the system credential store when there is one. A password written\n# after the port (Name;Host;User;Port;Password) is moved there on the next start.\n",
		"app.jumps_header":      "# Jump hosts in connection order.\n# Format: Host;User;Port (passwords are kept in the system credential store)\n",
		"auth.answers_count":    "wrong number of answers",
		"auth.passphrase":       "Enter the passphrase for key %s:",
		"err.cancelled":         "cancelled by the user",
		"hostkey.no_path":       "cannot determine the known_hosts path",
		"hostkey.changed":       "HOST KEY OF %s HAS CHANGED (received %s). The server may be spoofed; if the change is expected, remove the old entry from %s",
		"hostkey.confirm_text":  "The authenticity of server %s cannot be established.\nFingerprint %s:\n%s\n\nAdd to known_hosts and continue?",
		"hostkey.confirm_title": "Confirm the server key",
		"hostkey.rejected":      "the server key was not accepted",
	},
	RU: {
		"cfg.name_required":     "заполните название",
		"cfg.name_chars":        "название не должно содержать ; и переносов строк",
		"cfg.fields_required":   "заполните все обязательные поля",
		"cfg.port_range":        "порт должен быть числом от 1 до 65535",
		"cfg.host_format":       "укажите IP-адрес или DNS-имя без протокола и порта (IPv6 без квадратных скобок)",
		"cfg.login_format":      "недопустимый формат логина",
		"cfg.password_newline":  "пароль не может содержать переносы строк",
		"cfg.file_not_found":    "не найден файл: %s",
		"cfg.line_fields":       "%s, строка %d: нужно %d обязательных полей и необязательный пароль в конце",
		"cfg.line_required":     "%s, строка %d: заполните все обязательные поля",
		"cfg.line_error":        "%s, строка %d: %v",
		"cfg.row_error":         "строка %d: %v",
		"app.password_conflict": "разные пароли для одного логина %s: укажите один пароль",
		"app.store_error":       "не удалось сохранить пароль в системное хранилище: %v",
		"app.export_title":      "Экспорт серверов",
		"app.import_title":      "Импорт серверов",
		"app.filter_json":       "Экспорт JumpoSSH (*.json)",
		"app.editor_title":      "Выберите программу-редактор",
		"app.filter_programs":   "Программы",
		"app.import_bad_format": "это не файл экспорта JumpoSSH",
		"app.import_bad_pass":   "неверная парольная фраза или файл повреждён",
		"app.import_too_big":    "файл слишком большой",
		"app.import_row":        "%s, строка %d: %v",
		"app.export_need_pass":  "введите парольную фразу, чтобы экспортировать пароли",
		"app.title":             "JumpoSSH",
		"app.jumps_row":         "Промежуточные серверы, строка %d: %v",
		"app.servers_row":       "Серверы, строка %d: %v",
		"app.server_not_found":  "сервер не найден: обновите список",
		"app.bad_session":       "неверный идентификатор сеанса",
		"app.cancelled":         "Подключение отменено",
		"app.exit_code":         "Сеанс завершён. Код выхода: %d",
		"app.ended":             "Сеанс завершён",
		"app.closed":            "Сеанс закрыт",
		"app.lost":              "Соединение потеряно",
		"app.password_title":    "SSH: ввод пароля",
		"app.servers_header":    "# Формат: Название;Адрес;Пользователь;Порт\n# Пароли хранятся в системном хранилище, если оно есть. Пароль, дописанный после порта\n# (Название;Адрес;Пользователь;Порт;Пароль), при следующем запуске переносится туда.\n",
		"app.jumps_header":      "# Промежуточные серверы в порядке подключения.\n# Формат: Адрес;Пользователь;Порт (пароли хранятся в системном хранилище)\n",
		"auth.answers_count":    "неверное число ответов",
		"auth.passphrase":       "Введите passphrase для ключа %s:",
		"err.cancelled":         "отменено пользователем",
		"hostkey.no_path":       "не удалось определить путь known_hosts",
		"hostkey.changed":       "КЛЮЧ ХОСТА %s ИЗМЕНИЛСЯ (получен %s). Возможна подмена сервера; если смена ожидаема, удалите старую запись из %s",
		"hostkey.confirm_text":  "Подлинность сервера %s не установлена.\nОтпечаток %s:\n%s\n\nДобавить в known_hosts и продолжить?",
		"hostkey.confirm_title": "Подтверждение ключа сервера",
		"hostkey.rejected":      "ключ сервера не принят",
	},
}
