package version

import "testing"

func TestIsDev(t *testing.T) {
	for _, v := range []string{"", "dev", "DEV", "build-20261230-abcdef"} {
		if !IsDev(v) {
			t.Fatalf("expected dev: %q", v)
		}
	}
	for _, v := range []string{"v1.2.3", "v1.2.3-rc.1", "1.2.3"} {
		if IsDev(v) {
			t.Fatalf("expected release: %q", v)
		}
	}
}

func TestParseSemver(t *testing.T) {
	s, ok := ParseSemver("v1.2.3-rc.1+build.9")
	if !ok || s.Major != 1 || s.Minor != 2 || s.Patch != 3 || s.Prerelease != "rc.1" || s.Build != "build.9" {
		t.Fatalf("unexpected parse: %+v ok=%v", s, ok)
	}
	if _, ok := ParseSemver("v1.2"); ok {
		t.Fatal("expected incomplete semver to fail")
	}
}

func TestCompareSemver(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"v1.2.3", "v1.2.4", -1},
		{"v2.0.0", "v1.9.9", 1},
		{"v1.2.3", "v1.2.3", 0},
		{"v1.2.3", "v1.2.3+meta", 0},
		{"v1.2.3", "v1.2.3-rc.1", 1},
		{"v1.2.3-rc.1", "v1.2.3", -1},
		{"v1.2.3-rc.1", "v1.2.3-rc.2", -1},
		{"v1.2.3-alpha.1", "v1.2.3-alpha.beta", -1},
		{"forced-a", "forced-b", -1},
	}
	for _, c := range cases {
		if got := CompareSemver(c.a, c.b); got != c.want {
			t.Errorf("CompareSemver(%q,%q)=%d want %d", c.a, c.b, got, c.want)
		}
	}
	if !IsNewer("v1.2.3", "v1.2.4") || IsNewer("v1.2.3", "v1.2.3-rc.1") {
		t.Fatal("unexpected IsNewer result")
	}
}

func TestInjectedVersionIsSemver(t *testing.T) {
	if Version == "dev" {
		return
	}
	if _, ok := ParseSemver(Version); !ok {
		t.Fatalf("injected version should be semver, got %q", Version)
	}
}
