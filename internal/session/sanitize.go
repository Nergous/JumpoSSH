package session

import (
	"strings"
	"unicode"
)

// Text that comes from the server (login banner, keyboard-interactive challenge) is untrusted:
// escape sequences in it could rewrite the terminal or fake a dialog. Everything that is
// not plain text is dropped.

// cleanText removes ESC, the other C0 controls, DEL and the C1 controls, keeping the line
// break and the tab. Bytes that are not valid UTF-8 are dropped too (a lone 0x9b is CSI to
// some terminals).
func cleanText(s string) string {
	s = strings.ToValidUTF8(s, "")
	return strings.Map(func(r rune) rune {
		switch {
		case r == '\n' || r == '\t':
			return r
		case r < 0x20, r == 0x7f, r >= 0x80 && r <= 0x9f, unicode.Is(unicode.Cf, r) && r != '\u200d':
			return -1
		}
		return r
	}, s)
}

// bannerText prepares a server banner for the terminal: control characters are removed, a
// lone carriage return (which would overwrite the line) goes away, line breaks become CRLF.
func bannerText(msg string) string {
	msg = strings.ReplaceAll(msg, "\r\n", "\n")
	msg = strings.ReplaceAll(msg, "\r", "")
	return strings.ReplaceAll(cleanText(msg), "\n", "\r\n")
}
