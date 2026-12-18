// Package config reads and writes the plain-text list files servers.txt and jumps.txt
// (the format of the original prototype, kept for migration): fields are separated by ';',
// everything after the last required field is the literal password.
package config

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"jumpossh/internal/i18n"
)

// Entry is one line of servers.txt or jumps.txt.
type Entry struct {
	Name     string
	Host     string
	User     string
	Port     int
	Password string
	Line     int // 1-based line number in the source file (0 for new entries)
}

var (
	// Underscores are allowed in DNS names: they are common in internal zones and docker/compose hosts.
	hostRe = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.-]*$`)
	userRe = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.\\$-]*$`)
)

// ValidateHost checks an IP address or DNS name (no protocol and no port).
func ValidateHost(host string) error {
	if strings.TrimSpace(host) == "" {
		return errors.New(i18n.T("cfg.fields_required"))
	}
	if net.ParseIP(host) == nil && !hostRe.MatchString(host) {
		return errors.New(i18n.T("cfg.host_format"))
	}
	return nil
}

// ValidateUser checks a login name.
func ValidateUser(user string) error {
	if strings.TrimSpace(user) == "" {
		return errors.New(i18n.T("cfg.fields_required"))
	}
	if !userRe.MatchString(user) {
		return errors.New(i18n.T("cfg.login_format"))
	}
	return nil
}

// ValidatePort checks a TCP port number.
func ValidatePort(port int) error {
	if port < 1 || port > 65535 {
		return errors.New(i18n.T("cfg.port_range"))
	}
	return nil
}

// Validate checks the entry; hasName selects the servers.txt rules (a name is required).
func (e Entry) Validate(hasName bool) error {
	if hasName {
		switch {
		case strings.TrimSpace(e.Name) == "":
			return errors.New(i18n.T("cfg.name_required"))
		case strings.ContainsAny(e.Name, ";\r\n"):
			return errors.New(i18n.T("cfg.name_chars"))
		}
	}
	if strings.TrimSpace(e.Host) == "" || strings.TrimSpace(e.User) == "" {
		return errors.New(i18n.T("cfg.fields_required"))
	}
	if e.Port < 1 || e.Port > 65535 {
		return errors.New(i18n.T("cfg.port_range"))
	}
	if net.ParseIP(e.Host) == nil && !hostRe.MatchString(e.Host) {
		return errors.New(i18n.T("cfg.host_format"))
	}
	if !userRe.MatchString(e.User) {
		return errors.New(i18n.T("cfg.login_format"))
	}
	if strings.ContainsAny(e.Password, "\r\n") {
		return errors.New(i18n.T("cfg.password_newline"))
	}
	return nil
}

// ParseFile reads a list file. hasName selects the servers.txt layout
// (Name;Host;User;Port[;Password]) instead of jumps.txt (Host;User;Port[;Password]).
func ParseFile(path string, hasName bool) ([]Entry, error) {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, errors.New(i18n.T("cfg.file_not_found", path))
		}
		return nil, err
	}
	defer f.Close()
	return Parse(f, path, hasName)
}

// Parse reads a list from r; name is used only in error messages.
func Parse(r io.Reader, name string, hasName bool) ([]Entry, error) {
	expected, offset := 3, 0
	if hasName {
		expected, offset = 4, 1
	}

	var entries []Entry
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	lineNo := 0
	for sc.Scan() {
		lineNo++
		line := sc.Text()
		if lineNo == 1 {
			line = strings.TrimPrefix(line, "\uFEFF")
		}
		line = strings.TrimSuffix(line, "\r")
		if strings.TrimSpace(line) == "" || strings.HasPrefix(strings.TrimLeft(line, " \t"), "#") {
			continue
		}

		// Split only the required fields: the rest is the password and may
		// contain ';' and leading/trailing spaces.
		parts := strings.SplitN(line, ";", expected+1)
		if len(parts) < expected {
			return nil, errors.New(i18n.T("cfg.line_fields", name, lineNo, expected))
		}
		for i := 0; i < expected; i++ {
			parts[i] = strings.TrimSpace(parts[i])
			if parts[i] == "" {
				return nil, errors.New(i18n.T("cfg.line_required", name, lineNo))
			}
		}
		port, err := strconv.Atoi(parts[offset+2])
		if err != nil {
			port = 0
		}
		e := Entry{
			Name: parts[offset], Host: parts[offset], User: parts[offset+1],
			Port: port, Line: lineNo,
		}
		if hasName {
			e.Name, e.Host = parts[0], parts[1]
		}
		if len(parts) > expected {
			e.Password = parts[expected]
		}
		if err := e.Validate(hasName); err != nil {
			return nil, errors.New(i18n.T("cfg.line_error", name, lineNo, err))
		}
		entries = append(entries, e)
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return entries, nil
}

// Format renders entries in the file format. The leading comment block of
// header is written first.
func Format(header string, entries []Entry, hasName bool) []byte {
	var b bytes.Buffer
	b.WriteString(header)
	for _, e := range entries {
		if hasName {
			b.WriteString(e.Name)
			b.WriteByte(';')
		}
		fmt.Fprintf(&b, "%s;%s;%d", e.Host, e.User, e.Port)
		if e.Password != "" {
			b.WriteByte(';')
			b.WriteString(e.Password)
		}
		b.WriteByte('\n')
	}
	return b.Bytes()
}

// Header returns the leading comment/blank block of an existing file (so that
// user comments at the top survive a rewrite), or def when there is none.
func Header(path, def string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return def
	}
	var b strings.Builder
	sc := bufio.NewScanner(bytes.NewReader(bytes.TrimPrefix(data, []byte("\uFEFF"))))
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		line := strings.TrimSuffix(sc.Text(), "\r")
		if strings.TrimSpace(line) != "" && !strings.HasPrefix(strings.TrimLeft(line, " \t"), "#") {
			break
		}
		b.WriteString(line)
		b.WriteByte('\n')
	}
	if strings.TrimSpace(b.String()) == "" {
		return def
	}
	return b.String()
}

// WriteFile validates entries and replaces path atomically (UTF-8, no BOM).
func WriteFile(path string, entries []Entry, hasName bool, defaultHeader string) error {
	for i, e := range entries {
		if err := e.Validate(hasName); err != nil {
			return errors.New(i18n.T("cfg.row_error", i+1, err))
		}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data := Format(Header(path, defaultHeader), entries, hasName)

	tmp, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, path)
}
