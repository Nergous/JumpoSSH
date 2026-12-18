package sftpx

import "jumpossh/internal/i18n"

// Texts of this package that are not in the base catalogue.
func init() {
	i18n.Register("en", map[string]string{
		"sftp.name_collision":     "cannot download %s: the names %q and %q would be the same file on a case-insensitive file system",
		"sftp.symlink_in_target":  "the download target contains a symbolic link (%s); remove it or choose another folder",
		"sftp.unsafe_target":      "unsafe download target path %s",
		"sftp.chmod_refused":      "the server refused to set the permissions %[2]s on %[1]s; not uploading the file to avoid exposing it",
		"sftp.panic":              "internal error during the transfer: %v",
		"sftp.item_error":         "%s: %v",
		"sftp.edit_not_file":      "%s is not a regular file",
		"sftp.edit_too_big":       "%s is too large to edit this way (limit %d MB)",
		"sftp.edit_blocked":       "%s is a kind of file the system would run; it is not opened from a server",
		"sftp.edit_no_editor":     "the editor %q was not found; choose another one in Settings",
		"sftp.edit_editor_failed": "could not start the editor %q: %v",
		"sftp.edit_conflict":      "%s was changed on the server after it was opened; your copy was not uploaded",
	})
	i18n.Register("ru", map[string]string{
		"sftp.name_collision":     "нельзя скачать %s: имена %q и %q совпадут в файловой системе без учёта регистра",
		"sftp.symlink_in_target":  "папка назначения содержит символическую ссылку (%s); удалите её или выберите другую папку",
		"sftp.unsafe_target":      "небезопасный путь назначения %s",
		"sftp.chmod_refused":      "сервер отказался установить права %[2]s на %[1]s; файл не загружен, чтобы не открыть его другим пользователям",
		"sftp.panic":              "внутренняя ошибка при передаче: %v",
		"sftp.item_error":         "%s: %v",
		"sftp.edit_not_file":      "%s не является обычным файлом",
		"sftp.edit_too_big":       "%s слишком большой для такого редактирования (предел %d МБ)",
		"sftp.edit_blocked":       "%s — файл, который система может запустить; с сервера такие файлы не открываются",
		"sftp.edit_no_editor":     "редактор %q не найден; выберите другой в настройках",
		"sftp.edit_editor_failed": "не удалось запустить редактор %q: %v",
		"sftp.edit_conflict":      "%s изменён на сервере после открытия; ваша копия не загружена",
	})
}
