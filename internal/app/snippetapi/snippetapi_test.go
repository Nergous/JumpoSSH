package snippetapi

import (
	"encoding/json"
	"strings"
	"testing"

	"jumpossh/internal/catalog"
)

func TestSnippetsOverTheAPI(t *testing.T) {
	a := New(&catalog.Catalog{Dir: t.TempDir()})
	list, err := a.Snippets()
	if err != nil || list == nil || len(list) != 0 {
		t.Fatalf("empty list: %v, %v", list, err)
	}

	saved, err := a.SaveSnippet(SnippetDTO{Name: "Disk", Text: "df -h", Run: true})
	if err != nil || saved.ID == "" {
		t.Fatalf("saved %+v, %v", saved, err)
	}
	// The frontend iterates over the lists: they are never null.
	data, _ := json.Marshal(saved)
	if strings.Contains(string(data), "null") {
		t.Errorf("null in %s", data)
	}

	saved.Text = "df -hT"
	if _, err := a.SaveSnippet(saved); err != nil {
		t.Fatal(err)
	}
	if list, _ = a.Snippets(); len(list) != 1 || list[0].Text != "df -hT" || !list[0].Run {
		t.Fatalf("list %+v", list)
	}
	if _, err := a.SaveSnippet(SnippetDTO{Name: "bad"}); err == nil {
		t.Error("a snippet without a text was saved")
	}
	if err := a.DeleteSnippet(saved.ID); err != nil {
		t.Fatal(err)
	}
	if list, _ = a.Snippets(); len(list) != 0 {
		t.Fatalf("after the delete: %+v", list)
	}
}
