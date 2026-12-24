package updater

import "jumpossh/internal/i18n"

// msgError is a sentinel error whose text follows the UI language. Values are compared by
// pointer, so errors.Is works on the exported variables however they are wrapped.
type msgError struct{ key string }

func (e *msgError) Error() string { return i18n.T(e.key) }

func init() {
	i18n.Register(i18n.EN, map[string]string{
		"upd.no_asset":        "the update has no build for this platform",
		"upd.bad_manifest":    "invalid update manifest",
		"upd.checksum":        "the downloaded file does not match its checksum",
		"upd.needs_installer": "the application folder is not writable: run the installer instead",
		"upd.insecure":        "insecure address: https is required",
		"upd.too_large":       "the update is larger than the allowed size",
		"upd.http_status":     "the update server answered with an error",
		"upd.redirects":       "too many redirects",
		"upd.stalled":         "the update server stopped sending data; try again",
		"upd.start":           "cannot start the program",
		"upd.signature":       "the update manifest has no valid signature: it will not be trusted",
	})
	i18n.Register(i18n.RU, map[string]string{
		"upd.no_asset":        "для этой платформы в обновлении нет сборки",
		"upd.bad_manifest":    "некорректный файл описания обновления",
		"upd.checksum":        "скачанный файл не совпадает с контрольной суммой",
		"upd.needs_installer": "папка приложения недоступна для записи: запустите установщик",
		"upd.insecure":        "небезопасный адрес: требуется https",
		"upd.too_large":       "обновление больше допустимого размера",
		"upd.http_status":     "сервер обновлений ответил ошибкой",
		"upd.redirects":       "слишком много перенаправлений",
		"upd.stalled":         "сервер обновлений перестал присылать данные, попробуйте ещё раз",
		"upd.start":           "не удалось запустить программу",
		"upd.signature":       "у файла описания обновления нет верной подписи: ему нельзя доверять",
	})
}
