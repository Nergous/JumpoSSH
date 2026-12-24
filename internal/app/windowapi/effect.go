package windowapi

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"jumpossh/internal/catalog"
)

// Effects that Windows 11 can draw behind a window. "" is an ordinary, opaque one.
const (
	EffectMica    = "mica"
	EffectAcrylic = "acrylic"
)

// effectFile keeps the choice. It is not part of the server list: it belongs to this computer and is needed
// before the first window exists, when nothing else has been read yet.
const effectFile = "window.json"

type effectChoice struct {
	Effect string `json:"effect"`
}

func effectOK(e string) bool { return e == "" || e == EffectMica || e == EffectAcrylic }

// LoadEffect returns the effect the windows are created with; "" for a missing or broken file.
func LoadEffect(dir string) string {
	var c effectChoice
	data, err := os.ReadFile(filepath.Join(dir, effectFile))
	if err != nil || json.Unmarshal(data, &c) != nil || !effectOK(c.Effect) {
		return ""
	}
	return c.Effect
}

// EffectView is what the page knows about the effect of the windows.
type EffectView struct {
	// Supported tells whether this system can draw one.
	Supported bool `json:"supported"`
	// Active is what the windows were created with, Chosen what they get at the next start.
	Active string `json:"active"`
	Chosen string `json:"chosen"`
}

// WindowEffect returns the effect behind the windows.
func (a *Service) WindowEffect() EffectView {
	return EffectView{Supported: a.effects.Supported, Active: a.effects.Active, Chosen: LoadEffect(a.effects.Dir)}
}

// SetWindowEffect chooses the effect for the next start: a window cannot change it while it is open.
func (a *Service) SetWindowEffect(effect string) error {
	if !effectOK(effect) {
		return errors.New("unknown window effect: " + effect)
	}
	path := filepath.Join(a.effects.Dir, effectFile)
	if effect == "" {
		if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return nil
	}
	data, err := json.Marshal(effectChoice{effect})
	if err != nil {
		return err
	}
	return catalog.WriteFileAtomic(path, data)
}

// SetWindowDark makes the effect behind a window dark or light, as the color theme of its page is.
func (a *Service) SetWindowDark(window string, dark bool) {
	if h := a.ui.Host(); h != nil {
		h.SetDark(window, dark)
	}
}
