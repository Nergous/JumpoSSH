package app

import (
	"path/filepath"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"jumpossh/internal/i18n"
	"jumpossh/internal/sftpx"
)

// SftpInfo is returned when the panel opens.
type SftpInfo struct {
	Home string `json:"home"`
}

// SftpOpen connects the file panel to a terminal session.
func (a *App) SftpOpen(sid string) (SftpInfo, error) {
	c, err := a.sf.Client(sid)
	if err != nil {
		return SftpInfo{}, err
	}
	home, err := c.Home()
	if err != nil {
		return SftpInfo{}, err
	}
	return SftpInfo{Home: home}, nil
}

// SftpList lists a remote directory.
func (a *App) SftpList(sid, dir string) ([]sftpx.Entry, error) {
	c, err := a.sf.Client(sid)
	if err != nil {
		return nil, err
	}
	list, err := c.List(dir)
	if list == nil {
		list = []sftpx.Entry{}
	}
	return list, err
}

// SftpMkdir creates a remote directory.
func (a *App) SftpMkdir(sid, path string) error {
	c, err := a.sf.Client(sid)
	if err != nil {
		return err
	}
	return c.Mkdir(path)
}

// SftpRename renames or moves a remote file.
func (a *App) SftpRename(sid, from, to string) error {
	c, err := a.sf.Client(sid)
	if err != nil {
		return err
	}
	return c.Rename(from, to)
}

// SftpRemove deletes a remote file or directory tree.
func (a *App) SftpRemove(sid, path string) error {
	c, err := a.sf.Client(sid)
	if err != nil {
		return err
	}
	return c.Remove(path)
}

// SftpExists tells which of the remote paths already exist (to ask before overwriting).
func (a *App) SftpExists(sid string, paths []string) ([]string, error) {
	c, err := a.sf.Client(sid)
	if err != nil {
		return nil, err
	}
	out := []string{}
	for _, p := range paths {
		if ok, err := c.Exists(p); err != nil {
			return nil, err
		} else if ok {
			out = append(out, p)
		}
	}
	return out, nil
}

// SftpPickDownload asks where to save a remote file or folder; "" when cancelled.
func (a *App) SftpPickDownload(name string, isDir bool) (string, error) {
	if isDir {
		dir, err := runtime.OpenDirectoryDialog(a.context(), runtime.OpenDialogOptions{Title: i18n.T("sftp.pick_download_dir")})
		if err != nil || dir == "" {
			return "", err
		}
		return filepath.Join(dir, name), nil
	}
	return runtime.SaveFileDialog(a.context(), runtime.SaveDialogOptions{Title: i18n.T("sftp.pick_download"), DefaultFilename: name})
}

// SftpPickUpload asks which local files (or one folder) to send; empty when cancelled.
func (a *App) SftpPickUpload(folder bool) ([]string, error) {
	if folder {
		dir, err := runtime.OpenDirectoryDialog(a.context(), runtime.OpenDialogOptions{Title: i18n.T("sftp.pick_upload_dir")})
		if err != nil || dir == "" {
			return []string{}, err
		}
		return []string{dir}, nil
	}
	files, err := runtime.OpenMultipleFilesDialog(a.context(), runtime.OpenDialogOptions{Title: i18n.T("sftp.pick_upload")})
	if files == nil {
		files = []string{}
	}
	return files, err
}

// SftpDownload copies a remote file or folder to localPath in the background and returns the
// transfer ID; progress arrives as "sftp:progress" events.
func (a *App) SftpDownload(sid, remote, localPath string) (string, error) {
	return a.sf.Download(sid, remote, localPath)
}

// SftpUpload sends local files or folders into the remote directory in the background.
func (a *App) SftpUpload(sid, remoteDir string, paths []string) (string, error) {
	return a.sf.Upload(sid, remoteDir, paths)
}

// SftpCancel stops a running transfer.
func (a *App) SftpCancel(id string) { a.sf.Cancel(id) }

// SftpEdit opens a remote file in the program the system associates with it and uploads it back
// whenever it is saved. It returns the ID of the watch; progress arrives as "sftp:edit" events.
func (a *App) SftpEdit(sid, remote string) (string, error) { return a.sf.EditRemote(sid, remote) }

// SftpEditStop ends the watch of an edited file.
func (a *App) SftpEditStop(id string) { a.sf.StopEdit(id) }
