package snippetapi

import "jumpossh/internal/catalog"

// Service is the snippet part of the API bound to the frontend: its exported methods are callable from there.
type Service struct {
	cat *catalog.Catalog
}

// New makes the service over the settings.
func New(cat *catalog.Catalog) *Service { return &Service{cat: cat} }

// SnippetDTO is a saved command as the frontend sees it (see catalog.Snippet).
type SnippetDTO struct {
	ID      string   `json:"id"` // "" for a new one
	Name    string   `json:"name"`
	Text    string   `json:"text"`
	Tags    []string `json:"tags"`
	Run     bool     `json:"run"`
	Confirm bool     `json:"confirm"`
	Servers []string `json:"servers"`
	Groups  []string `json:"groups"`
}

func list(in []string) []string { return append([]string{}, in...) }

func toDTO(s catalog.Snippet) SnippetDTO {
	return SnippetDTO{
		ID: s.ID, Name: s.Name, Text: s.Text, Tags: list(s.Tags), Run: s.Run, Confirm: s.Confirm,
		Servers: list(s.Servers), Groups: list(s.Groups),
	}
}

// Snippets returns the saved commands in the order they were added.
func (a *Service) Snippets() ([]SnippetDTO, error) {
	cfg, err := a.cat.Load()
	if err != nil {
		return nil, err
	}
	out := []SnippetDTO{}
	for _, s := range cfg.Snippets {
		out = append(out, toDTO(s))
	}
	return out, nil
}

// SaveSnippet adds a command (empty ID) or replaces the one with its ID, and returns what was stored.
// One command is saved at a time, so windows cannot overwrite each other's lists.
func (a *Service) SaveSnippet(in SnippetDTO) (SnippetDTO, error) {
	var saved catalog.Snippet
	err := a.cat.Update(func(cfg *catalog.Config) error {
		var err error
		saved, err = cfg.SaveSnippet(catalog.Snippet{
			ID: in.ID, Name: in.Name, Text: in.Text, Tags: in.Tags, Run: in.Run, Confirm: in.Confirm,
			Servers: in.Servers, Groups: in.Groups,
		})
		return err
	})
	if err != nil {
		return SnippetDTO{}, err
	}
	return toDTO(saved), nil
}

// DeleteSnippet removes a command.
func (a *Service) DeleteSnippet(id string) error {
	return a.cat.Update(func(cfg *catalog.Config) error {
		cfg.DeleteSnippet(id)
		return nil
	})
}
