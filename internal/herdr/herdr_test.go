package herdr

import (
	"errors"
	"strings"
	"testing"
)

// fake swaps the lookups for a table of what is on PATH and what each
// reports for --version
func fake(t *testing.T, bins map[string]string) {
	t.Helper()
	oldLook, oldVersion := lookPath, versionOf
	t.Cleanup(func() { lookPath, versionOf = oldLook, oldVersion })
	lookPath = func(name string) (string, error) {
		if _, ok := bins[name]; ok {
			return "/bin/" + name, nil
		}
		return "", errors.New("not found")
	}
	versionOf = func(bin string) string { return bins[strings.TrimPrefix(bin, "/bin/")] }
}

func TestCoreMissingIsHardAndSaysHowToInstall(t *testing.T) {
	fake(t, nil)
	st := Check(false)
	if st.Ready() || len(st.Problems) != 1 || st.Problems[0].Fix != CoreInstall {
		t.Fatalf("got %+v", st)
	}
}

func TestCoreAtOrAboveTheFloorIsReady(t *testing.T) {
	for _, version := range []string{"hc 0.1.22", "hc 0.1.100", "hc 0.2.0", "hc 1.0.0"} {
		fake(t, map[string]string{"hc": version})
		st := Check(false)
		if !st.Ready() || len(st.Problems) != 0 || st.CoreVersion != strings.TrimPrefix(version, "hc ") {
			t.Errorf("%s: got %+v", version, st)
		}
	}
}

func TestCoreBelowTheFloorWarnsButStaysReady(t *testing.T) {
	fake(t, map[string]string{"hc": "hc 0.1.21"})
	st := Check(false)
	if !st.Ready() || len(st.Problems) != 1 || !strings.Contains(st.Problems[0].What, "older than "+CoreFloor) || !strings.Contains(st.Problems[0].Fix, "hc update") {
		t.Fatalf("got %+v", st)
	}
}

func TestHerdrCoreNameIsFoundWhenHcIsTaken(t *testing.T) {
	fake(t, map[string]string{"herdr-core": "hc 0.1.22"})
	if st := Check(false); st.CoreBin != "/bin/herdr-core" || len(st.Problems) != 0 {
		t.Fatalf("got %+v", st)
	}
}

func TestAnUnrelatedHcDoesntHideHerdrCore(t *testing.T) {
	fake(t, map[string]string{"hc": "not herdr", "herdr-core": "hc 0.1.22"})
	st := Check(false)
	if st.CoreBin != "/bin/herdr-core" || st.CoreVersion != "0.1.22" || len(st.Problems) != 0 {
		t.Fatalf("got %+v", st)
	}
}

func TestAnHcThatReportsNoVersionIsOnlyAWarning(t *testing.T) {
	fake(t, map[string]string{"hc": "no version here"})
	st := Check(false)
	if !st.Ready() || len(st.Problems) != 1 || !strings.Contains(st.Problems[0].What, "another program called hc") {
		t.Fatalf("got %+v", st)
	}
}

func TestTheAppIsOnlyLookedForWhenAsked(t *testing.T) {
	fake(t, map[string]string{"hc": "hc 0.1.22"})
	if st := Check(false); len(st.Problems) != 0 || st.AppBin != "" {
		t.Fatalf("without the app: %+v", st)
	}
	st := Check(true)
	if st.Ready() || len(st.Problems) != 1 || st.Problems[0].Fix != AppInstall {
		t.Fatalf("app missing: %+v", st)
	}
	fake(t, map[string]string{"hc": "hc 0.1.22", "herdr-app": "herdr 0.9.0"})
	if st := Check(true); !st.Ready() || st.AppBin != "/bin/herdr-app" || len(st.Problems) != 0 {
		t.Fatalf("app there: %+v", st)
	}
}

func TestCompare(t *testing.T) {
	for _, tc := range []struct {
		a, b string
		sign int
	}{
		{"0.1.22", "0.1.22", 0},
		{"0.1.9", "0.1.22", -1},
		{"0.1.22", "0.1.9", 1},
		{"0.2.0", "0.1.99", 1},
		{"1.0.0", "0.99.99", 1},
		{"nonsense", "0.1.22", 0},
	} {
		got := compare(tc.a, tc.b)
		if (got < 0) != (tc.sign < 0) || (got > 0) != (tc.sign > 0) {
			t.Errorf("compare(%q, %q) = %d, want sign %d", tc.a, tc.b, got, tc.sign)
		}
	}
}
