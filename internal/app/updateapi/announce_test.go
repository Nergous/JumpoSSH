package updateapi

import "testing"

func TestAnnounceOnce(t *testing.T) {
	var announced string
	var got []string
	emit := func(i UpdateInfo) { got = append(got, i.Version) }

	announceOnce(&announced, UpdateInfo{Available: false, Version: "1.1.0"}, emit) // nothing to announce
	announceOnce(&announced, UpdateInfo{Available: true}, emit)                    // no version
	announceOnce(&announced, UpdateInfo{Available: true, Version: "1.1.0"}, emit)
	announceOnce(&announced, UpdateInfo{Available: true, Version: "1.1.0"}, emit) // the periodic check finds it again
	announceOnce(&announced, UpdateInfo{Available: true, Version: "1.2.0"}, emit) // a newer one is announced

	if len(got) != 2 || got[0] != "1.1.0" || got[1] != "1.2.0" {
		t.Errorf("announced %v, want [1.1.0 1.2.0]", got)
	}
}
