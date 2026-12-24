// Package sftpapi is the file panel's part of the frontend API: listing and changing remote folders,
// transfers and editing remote files. The work is done by internal/sftpx over the connection of a
// terminal session.
package sftpapi

import (
	"path/filepath"

	"jumpossh/internal/app/desktop"
	"jumpossh/internal/i18n"
	"jumpossh/internal/sftpx"
)

// Service is the SFTP part of the API bound to the frontend: its exported methods are callable from there.
type Service struct {
	ui *desktop.Link
	sf *sftpx.Hub
}

// New makes the service over the application's transfer hub.
func New(ui *desktop.Link, hub *sftpx.Hub) *Service {
	return &Service{ui: ui, sf: hub}
}

// SftpInfo is returned when the panel opens.
type SftpInfo struct {
	Home string `json:"home"`
}

// SftpOpen connects the file panel to a terminal session.
func (a *Service) SftpOpen(sid string) (SftpInfo, error) {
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
func (a *Service) SftpList(sid, dir string) ([]sftpx.Entry, error) {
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
func (a *Service) SftpMkdir(sid, path string) error {
	c, err := a.sf.Client(sid)
	if err != nil {
		return err
	}
	return c.Mkdir(path)
}

// SftpRename renames or moves a remote file.
func (a *Service) SftpRename(sid, from, to string) error {
	c, err := a.sf.Client(sid)
	if err != nil {
		return err
	}
	return c.Rename(from, to)
}

// SftpRemove deletes a remote file or directory tree.
func (a *Service) SftpRemove(sid, path string) error {
	c, err := a.sf.Client(sid)
	if err != nil {
		return err
	}
	return c.Remove(path)
}

// SftpExists tells which of the remote paths already exist (to ask before overwriting).
func (a *Service) SftpExists(sid string, paths []string) ([]string, error) {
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
func (a *Service) SftpPickDownload(name string, isDir bool) (string, error) {
	if isDir {
		dir, err := desktop.Pick(a.ui, func(h desktop.Host) (string, error) {
			return h.OpenDir(desktop.DialogOptions{Title: i18n.T("sftp.pick_download_dir")})
		})
		if err != nil || dir == "" {
			return "", err
		}
		return filepath.Join(dir, name), nil
	}
	return desktop.Pick(a.ui, func(h desktop.Host) (string, error) {
		return h.SaveFile(desktop.DialogOptions{Title: i18n.T("sftp.pick_download"), Filename: name})
	})
}

// SftpPickUpload asks which local files (or one folder) to send; empty when cancelled.
func (a *Service) SftpPickUpload(folder bool) ([]string, error) {
	if folder {
		dir, err := desktop.Pick(a.ui, func(h desktop.Host) (string, error) {
			return h.OpenDir(desktop.DialogOptions{Title: i18n.T("sftp.pick_upload_dir")})
		})
		if err != nil || dir == "" {
			return []string{}, err
		}
		return []string{dir}, nil
	}
	files, err := desktop.Pick(a.ui, func(h desktop.Host) ([]string, error) {
		return h.OpenFiles(desktop.DialogOptions{Title: i18n.T("sftp.pick_upload")})
	})
	if files == nil {
		files = []string{}
	}
	return files, err
}

// SftpDownload copies a remote file or folder to localPath in the background and returns the
// transfer ID; progress arrives as "sftp:progress" events.
func (a *Service) SftpDownload(sid, remote, localPath string) (string, error) {
	return a.sf.Download(sid, remote, localPath)
}

// SftpUpload sends local files or folders into the remote directory in the background.
func (a *Service) SftpUpload(sid, remoteDir string, paths []string) (string, error) {
	return a.sf.Upload(sid, remoteDir, paths)
}

// SftpCancel stops a running transfer.
func (a *Service) SftpCancel(id string) { a.sf.Cancel(id) }

// SftpEdit opens a remote file in the program the system associates with it and uploads it back
// whenever it is saved. It returns the ID of the watch; progress arrives as "sftp:edit" events.
func (a *Service) SftpEdit(sid, remote string) (string, error) { return a.sf.EditRemote(sid, remote) }

// SftpEditStop ends the watch of an edited file.
func (a *Service) SftpEditStop(id string) { a.sf.StopEdit(id) }
