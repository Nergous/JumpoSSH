package sshchain

import "jumpossh/internal/i18n"

func init() {
	i18n.Register(i18n.EN, map[string]string{
		"ssh.handshake_timeout":   "the server did not complete the SSH handshake in time",
		"ssh.dial_timeout":        "the connection through the previous jump host timed out",
		"hostkey.confirm_timeout": "the host key was not confirmed in time and was rejected",
		"auth.passphrase_retry":   "Wrong passphrase. Enter the passphrase for key %s again:",
		"auth.key_unreadable":     "cannot read the key file %s: %v",
		"auth.key_bad_passphrase": "the passphrase for the key file %s was not accepted",
		"auth.key_path_relative":  "the key file path must be absolute or start with ~/: %s",
		"auth.unknown_mode":       "unknown authentication method %q (expected auto, password or key)",
		"auth.no_keys":            "no private key is available for public key authentication",
		"err.interaction_needed":  "this connection needs your input (a password, a code or a host key): press Enter to reconnect and answer",
		"hostkey.replace_none":    "no entry for %s in %s",
		"auth.answers_count":      "wrong number of answers",
		"auth.passphrase":         "Enter the passphrase for key %s:",
		"err.cancelled":           "cancelled by the user",
		"hostkey.changed":         "HOST KEY OF %s HAS CHANGED (received %s). The server may be spoofed; if the change is expected, remove the old entry from %s",
		"hostkey.confirm_text":    "The authenticity of server %s cannot be established.\nFingerprint %s:\n%s\n\nAdd to known_hosts and continue?",
		"hostkey.confirm_title":   "Confirm the server key",
		"hostkey.no_path":         "cannot determine the known_hosts path",
		"hostkey.rejected":        "the server key was not accepted",
	})
	i18n.Register(i18n.RU, map[string]string{
		"ssh.handshake_timeout":   "сервер не завершил SSH-рукопожатие вовремя",
		"ssh.dial_timeout":        "соединение через предыдущий промежуточный сервер не установилось вовремя",
		"hostkey.confirm_timeout": "ключ хоста не подтверждён вовремя и отклонён",
		"auth.passphrase_retry":   "Неверная парольная фраза. Введите парольную фразу ключа %s ещё раз:",
		"auth.key_unreadable":     "не удалось прочитать файл ключа %s: %v",
		"auth.key_bad_passphrase": "парольная фраза файла ключа %s не подошла",
		"auth.key_path_relative":  "путь к файлу ключа должен быть абсолютным или начинаться с ~/: %s",
		"auth.unknown_mode":       "неизвестный способ аутентификации %q (допустимо: auto, password или key)",
		"auth.no_keys":            "нет приватного ключа для аутентификации по ключу",
		"err.interaction_needed":  "для этого подключения нужен ваш ввод (пароль, код или ключ хоста): нажмите Enter, чтобы переподключиться и ответить",
		"hostkey.replace_none":    "в %[2]s нет записи для %[1]s",
		"auth.answers_count":      "неверное число ответов",
		"auth.passphrase":         "Введите passphrase для ключа %s:",
		"err.cancelled":           "отменено пользователем",
		"hostkey.changed":         "КЛЮЧ ХОСТА %s ИЗМЕНИЛСЯ (получен %s). Возможна подмена сервера; если смена ожидаема, удалите старую запись из %s",
		"hostkey.confirm_text":    "Подлинность сервера %s не установлена.\nОтпечаток %s:\n%s\n\nДобавить в known_hosts и продолжить?",
		"hostkey.confirm_title":   "Подтверждение ключа сервера",
		"hostkey.no_path":         "не удалось определить путь known_hosts",
		"hostkey.rejected":        "ключ сервера не принят",
	})
}
