package catalog

import (
	"errors"
	"slices"
	"strings"
	"unicode"

	"jumpossh/internal/i18n"
	"jumpossh/internal/transfer"
)

const (
	maxSnippets    = 1000
	maxSnippetText = 16 << 10
	maxBindings    = 500

	maxSteps       = 100
	maxStepText    = 4 << 10
	maxStepSeconds = 3600
	expectSeconds  = 30 // how long to wait for a text when nothing was said
)

// Kinds of the steps of a macro.
const (
	StepSend   = "send"   // type Text; Run presses Enter after it
	StepWait   = "wait"   // do nothing for Seconds
	StepExpect = "expect" // wait until Text appears in the output, at most Seconds; then the macro stops
)

// Step is one step of a macro. It is comparable on purpose.
type Step struct {
	Kind    string `json:"kind"`
	Text    string `json:"text,omitempty"`
	Run     bool   `json:"run,omitempty"`
	Seconds int    `json:"seconds,omitempty"`
}

func (s *Step) normalize() {
	switch s.Kind {
	case StepSend:
		s.Seconds = 0
	case StepWait:
		s.Text, s.Run = "", false
		if s.Seconds == 0 {
			s.Seconds = 1
		}
	case StepExpect:
		s.Run = false
		if s.Seconds == 0 {
			s.Seconds = expectSeconds
		}
	}
}

func (s Step) validate() error {
	switch s.Kind {
	case StepSend:
		if s.Text == "" && !s.Run {
			return errors.New(i18n.T("model.step_empty"))
		}
	case StepWait, StepExpect:
		if s.Seconds < 1 || s.Seconds > maxStepSeconds {
			return errors.New(i18n.T("model.step_seconds", maxStepSeconds))
		}
		if s.Kind == StepExpect && strings.TrimSpace(s.Text) == "" {
			return errors.New(i18n.T("model.step_empty"))
		}
	default:
		return errors.New(i18n.T("model.step_kind", s.Kind))
	}
	// One line each: the steps are the lines.
	if hasControl(s.Text) || len(s.Text) > maxStepText {
		return errors.New(i18n.T("model.step_text"))
	}
	return nil
}

// Snippet is a saved command that can be sent to a terminal. Its text may have variables ({{name}}), which
// the interface fills in. It must not hold passwords: the file is not encrypted.
type Snippet struct {
	ID   string   `json:"id"`
	Name string   `json:"name"`
	Text string   `json:"text"` // lines are separated by "\n"; no line break at the end
	Tags []string `json:"tags,omitempty"`
	// Steps make the snippet a macro: they are done one after another. Text and Run are then unused.
	Steps []Step `json:"steps,omitempty"`
	// Run presses Enter after the text; without it the text is only put on the command line.
	Run bool `json:"run,omitempty"`
	// Confirm asks before every use.
	Confirm bool `json:"confirm,omitempty"`
	// Servers and Groups (IDs) say where the snippet is offered; both empty: everywhere. An ID that no longer
	// exists stays: without it a snippet made for one server would suddenly be offered for all of them.
	Servers []string `json:"servers,omitempty"`
	Groups  []string `json:"groups,omitempty"`
}

func (s Snippet) clone() Snippet {
	s.Tags = append([]string(nil), s.Tags...)
	s.Steps = append([]Step(nil), s.Steps...)
	s.Servers = append([]string(nil), s.Servers...)
	s.Groups = append([]string(nil), s.Groups...)
	return s
}

func (s *Snippet) normalize() {
	if s.ID == "" {
		s.ID = NewID()
	}
	s.Name = strings.TrimSpace(s.Name)
	s.Text = strings.ReplaceAll(strings.ReplaceAll(s.Text, "\r\n", "\n"), "\r", "\n")
	s.Text = strings.TrimRight(s.Text, "\n")
	if len(s.Steps) > 0 {
		s.Text, s.Run = "", false
		for i := range s.Steps {
			s.Steps[i].normalize()
		}
	}
	s.Tags = cleanTags(s.Tags)
	s.Servers, s.Groups = cleanIDs(s.Servers), cleanIDs(s.Groups)
}

func cleanIDs(in []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, id := range in {
		if id != "" && !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}

func (s Snippet) validate() error {
	if err := validName(s.Name); err != nil {
		return err
	}
	if err := s.validateSteps(); err != nil {
		return err
	}
	switch {
	case len(s.Steps) == 0 && strings.TrimSpace(s.Text) == "":
		return errors.New(i18n.T("model.snippet_empty"))
	case len(s.Text) > maxSnippetText:
		return errors.New(i18n.T("model.snippet_long", maxSnippetText>>10))
	case strings.IndexFunc(s.Text, func(r rune) bool { return unicode.IsControl(r) && r != '\n' && r != '\t' }) >= 0:
		// An escape sequence or a Ctrl+C in a text would press keys nobody sees.
		return errors.New(i18n.T("model.snippet_control"))
	case len(s.Tags) > maxTags:
		return errors.New(i18n.T("model.tags_many", maxTags))
	case len(s.Servers)+len(s.Groups) > maxBindings:
		return errors.New(i18n.T("model.snippet_bindings", maxBindings))
	}
	for _, t := range s.Tags {
		if !validTag(t) {
			return errors.New(i18n.T("model.tag_bad", maxTagRunes))
		}
	}
	return nil
}

func (s Snippet) validateSteps() error {
	if len(s.Steps) == 0 {
		return nil
	}
	if len(s.Steps) > maxSteps {
		return errors.New(i18n.T("model.steps_many", maxSteps))
	}
	sends := false
	for i, st := range s.Steps {
		if err := st.validate(); err != nil {
			return errors.New(i18n.T("model.step_row", i+1, err))
		}
		sends = sends || st.Kind == StepSend
	}
	if !sends {
		return errors.New(i18n.T("model.steps_idle"))
	}
	return nil
}

// SaveSnippet adds s (with an empty ID) or replaces the snippet with its ID, and returns what was stored.
func (c *Config) SaveSnippet(s Snippet) (Snippet, error) {
	isNew := s.ID == ""
	s = s.clone()
	s.normalize()
	if err := s.validate(); err != nil {
		return Snippet{}, err
	}
	if isNew {
		if len(c.Snippets) >= maxSnippets {
			return Snippet{}, errors.New(i18n.T("model.snippets_many", maxSnippets))
		}
		c.Snippets = append(c.Snippets, s)
		return s, nil
	}
	for i := range c.Snippets {
		if c.Snippets[i].ID == s.ID {
			c.Snippets[i] = s
			return s, nil
		}
	}
	return Snippet{}, errors.New(i18n.T("model.snippet_missing"))
}

// DeleteSnippet removes the snippet with the given ID; one that is gone already is not an error.
func (c *Config) DeleteSnippet(id string) {
	for i := range c.Snippets {
		if c.Snippets[i].ID == id {
			c.Snippets = append(c.Snippets[:i:i], c.Snippets[i+1:]...)
			return
		}
	}
}

// snippetItems describes the snippets for export: servers and groups by name, one that is gone as "".
func (c *Config) snippetItems() []transfer.SnippetItem {
	var out []transfer.SnippetItem
	for _, s := range c.Snippets {
		it := transfer.SnippetItem{Name: s.Name, Text: s.Text, Tags: s.Tags, Run: s.Run, Confirm: s.Confirm}
		for _, st := range s.Steps {
			it.Steps = append(it.Steps, transfer.StepItem(st))
		}
		for _, id := range s.Servers {
			sv, _ := c.ServerByID(id)
			it.Servers = append(it.Servers, sv.Name)
		}
		for _, id := range s.Groups {
			g, _ := c.Group(id)
			it.Groups = append(it.Groups, g.Name)
		}
		out = append(out, it)
	}
	return out
}

// sameOrCopy reports whether have is name, or what uniqueName made of it ("name (2)").
func sameOrCopy(have, name string) bool {
	if strings.EqualFold(have, name) {
		return true
	}
	have, name = strings.ToLower(have), strings.ToLower(name)
	n, ok := strings.CutPrefix(have, name+" (")
	n, ok2 := strings.CutSuffix(n, ")")
	return ok && ok2 && n != "" && strings.Trim(n, "0123456789") == ""
}

// mergeSnippets adds the snippets of an import and returns how many were new. One with the same name (or
// renamed by an earlier import) and text is skipped. A server or group that is not in the list leaves the ID of nothing, for the same reason
// as in Snippet.Servers.
func (c *Config) mergeSnippets(items []transfer.SnippetItem) int {
	added := 0
	for _, it := range items {
		s := Snippet{Name: it.Name, Text: it.Text, Tags: it.Tags, Run: it.Run, Confirm: it.Confirm}
		for _, st := range it.Steps {
			s.Steps = append(s.Steps, Step(st))
		}
		s.normalize()
		same := func(name string) bool {
			for _, x := range c.Snippets {
				if strings.EqualFold(x.Name, name) {
					return true
				}
			}
			return false
		}
		dup := false
		for _, x := range c.Snippets {
			dup = dup || x.Text == s.Text && slices.Equal(x.Steps, s.Steps) && sameOrCopy(x.Name, s.Name)
		}
		if dup {
			continue
		}
		s.Name = uniqueName(s.Name, same)
		for _, name := range it.Servers {
			id := NewID()
			for _, sv := range c.Servers {
				if name != "" && sv.Name == name {
					id = sv.ID
					break
				}
			}
			s.Servers = append(s.Servers, id)
		}
		for _, name := range it.Groups {
			id := NewID()
			for _, g := range c.Groups {
				if name != "" && strings.EqualFold(g.Name, name) {
					id = g.ID
					break
				}
			}
			s.Groups = append(s.Groups, id)
		}
		c.Snippets = append(c.Snippets, s)
		added++
	}
	return added
}
