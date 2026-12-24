package updateapi

import (
	"encoding/base64"
	"testing"
)

func TestUpdateOptionsKey(t *testing.T) {
	if o, err := updateOptions(""); err != nil || o.PublicKey != nil {
		t.Errorf("%+v %v", o, err)
	}
	if _, err := updateOptions("AAAA"); err == nil {
		t.Error("a broken key must disable updates, not fall back to unsigned")
	}
	if _, err := updateOptions("MCowBQYDK2VwAyEAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="); err == nil {
		t.Error("a key of the wrong length accepted")
	}
	k := make([]byte, 32)
	if o, err := updateOptions(base64.StdEncoding.EncodeToString(k)); err != nil || len(o.PublicKey) != 32 {
		t.Errorf("%+v %v", o, err)
	}
}
