package sshchain

import "jumpossh/internal/i18n"

// Texts of this package that are not in the base catalogue.
func init() {
	i18n.Register("en", map[string]string{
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
	})
	i18n.Register("ru", map[string]string{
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
	})
}
