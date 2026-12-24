package sftpapi

import "jumpossh/internal/i18n"

func init() {
	i18n.Register(i18n.EN, map[string]string{
		"sftp.pick_download":     "Save file",
		"sftp.pick_download_dir": "Choose the folder to save into",
		"sftp.pick_upload":       "Choose files to upload",
		"sftp.pick_upload_dir":   "Choose a folder to upload",
	})
	i18n.Register(i18n.RU, map[string]string{
		"sftp.pick_download":     "Сохранить файл",
		"sftp.pick_download_dir": "Выберите папку для сохранения",
		"sftp.pick_upload":       "Выберите файлы для отправки",
		"sftp.pick_upload_dir":   "Выберите папку для отправки",
	})
}
