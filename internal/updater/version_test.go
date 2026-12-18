package updater

import "testing"

func TestCompareVersions(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"1.2.0", "1.2.0", 0},
		{"1.2.0", "1.2.1", -1},
		{"1.10.0", "1.9.0", 1},
		{"v1.2.0", "1.2.0", 0},
		{"V2.0", "v1.9.9", 1},
		{"1.2", "1.2.0", 0},
		{"1.2.0.1", "1.2.0", 1},
		{"1.2.0", "1.2.0.0.0", 0},
		{"1.2.0-rc1", "1.2.0", -1},
		{"1.2.0", "1.2.0-rc1", 1},
		{"1.2.0-rc1", "1.2.0-rc2", -1},
		{"1.2.0-rc.2", "1.2.0-rc.10", -1},
		{"1.2.0-1", "1.2.0-alpha", -1},
		{"1.2.0-alpha", "1.2.0-alpha.1", -1},
		{"1.2.0-rc1", "1.1.9", 1},
		{"1.2.0+build5", "1.2.0", 0},
		{"1.2.0+a", "1.2.1+b", -1},
		{"1.2.0-rc1+x", "1.2.0-rc1", 0},
		{"", "", 0},
		{"garbage", "0", 0},
		{"garbage", "0.0.1", -1},
		{"1.x.3", "1.0.3", 0},
		{" 1.2.3 ", "1.2.3", 0},
		{"001.002", "1.2", 0},
		{"99999999999999999999999.0", "99999999999999999999998.0", 1},
		{"dev", "1.0.0", -1},
	}
	for _, c := range cases {
		if got := CompareVersions(c.a, c.b); got != c.want {
			t.Errorf("CompareVersions(%q, %q) = %d, want %d", c.a, c.b, got, c.want)
		}
		if got := CompareVersions(c.b, c.a); got != -c.want {
			t.Errorf("CompareVersions(%q, %q) = %d, want %d", c.b, c.a, got, -c.want)
		}
	}
}

func TestValidVersion(t *testing.T) {
	good := []string{"1.2.0", "v1.2.0", "1", "1.2.0-rc1", "1.2.0+build.5", "10.0.0-rc.1+x"}
	bad := []string{"", "a.b", "../1.0", "1.0/2", `1.0\2`, "1.0 2", "1.0\n", "1.0\x00", "-1", "1..", "1.0-", "1.0-../x", "%2e", string(make([]byte, 65))}
	for _, v := range good {
		if !validVersion(v) {
			t.Errorf("validVersion(%q) = false", v)
		}
	}
	for _, v := range bad {
		if validVersion(v) {
			t.Errorf("validVersion(%q) = true", v)
		}
	}
	if got := fileSafe("1.2.0+b"); got != "1.2.0_b" {
		t.Errorf("fileSafe = %q", got)
	}
}
