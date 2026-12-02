// Package herdr checks that Herdr is installed on a device that wants it
// (Suite D156). Herdr is a separate product with its own installer and
// updater, so bud never installs, updates or configures it: it looks for the
// executables, reads their version and says what to run when something is
// missing or older than the version the integration was checked against.
//
// Two programs matter. herdr-core (command hc) runs the terminals and is what
// Herdr mobile reaches over SSH, so every device that takes part needs it. The
// Herdr app is the desktop window on top of hc and is only looked for on a
// device that runs the IDE, where the window opens.
package herdr

import (
	"context"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// CoreFloor is the oldest herdr-core the integration was checked against.
// Older ones still run, so a lower version is a warning and never a failure.
const CoreFloor = "0.1.22"

// The install commands are Herdr's own, shown and never run by bud (D156).
// The app's installer also installs herdr-core when it's missing.
const (
	CoreInstall = "curl -fsSL https://releases.herdr.dev/core/install.sh | sh"
	AppInstall  = "curl -fsSL https://releases.herdr.dev/app/install.sh | sh"
)

// Status is what Check found
type Status struct {
	CoreBin     string // hc's path, empty when it isn't installed
	CoreVersion string // like 0.1.22, empty when it couldn't be read
	AppBin      string // herdr-app's path, empty when it isn't installed or wasn't asked for
	Problems    []Problem
}

// Problem is something wrong, with what to do about it
type Problem struct {
	What, Fix string
	// Hard means the part is missing; otherwise it's there but older than checked
	Hard bool
}

// Ready says whether nothing is missing
func (s Status) Ready() bool {
	for _, p := range s.Problems {
		if p.Hard {
			return false
		}
	}
	return true
}

// swappable in tests
var (
	lookPath = exec.LookPath
	// versionOf runs bin --version with a short limit; failures leave it blank
	versionOf = func(bin string) string {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		out, err := exec.CommandContext(ctx, bin, "--version").Output()
		if err != nil {
			return ""
		}
		line, _, _ := strings.Cut(strings.TrimSpace(string(out)), "\n")
		return line
	}
)

// coreNames are what herdr-core is called on PATH: its installer links hc
// beside herdr-core, unless some other program already owns that name
var coreNames = []string{"hc", "herdr-core"}

// Check looks for herdr-core and, with wantApp, the Herdr app
func Check(wantApp bool) Status {
	var st Status
	// an unrelated program may own the name hc, so a candidate that reports no
	// version doesn't end the search; it is kept only if no other turns up
	for _, name := range coreNames {
		bin, err := lookPath(name)
		if err != nil {
			continue
		}
		version := parseVersion(versionOf(bin))
		if st.CoreBin == "" || (st.CoreVersion == "" && version != "") {
			st.CoreBin, st.CoreVersion = bin, version
		}
		if version != "" {
			break
		}
	}
	switch {
	case st.CoreBin == "":
		st.Problems = append(st.Problems, Problem{
			What: "herdr-core (hc) isn't installed",
			Fix:  CoreInstall,
			Hard: true,
		})
	case st.CoreVersion == "":
		st.Problems = append(st.Problems, Problem{
			What: fmt.Sprintf("herdr-core at %s didn't report a version; it may be another program called hc", st.CoreBin),
			Fix:  "put herdr-core first on PATH, or install it: " + CoreInstall,
		})
	case compare(st.CoreVersion, CoreFloor) < 0:
		st.Problems = append(st.Problems, Problem{
			What: fmt.Sprintf("herdr-core %s is older than %s, the version bud's Herdr integration was checked against", st.CoreVersion, CoreFloor),
			Fix:  "hc update (running terminals keep running)",
		})
	}
	if wantApp {
		if bin, err := lookPath("herdr-app"); err == nil {
			st.AppBin = bin
		} else {
			st.Problems = append(st.Problems, Problem{
				What: "the Herdr app (herdr-app) isn't installed",
				Fix:  AppInstall,
				Hard: true,
			})
		}
	}
	return st
}

var versionRe = regexp.MustCompile(`\b(\d+)\.(\d+)\.(\d+)\b`)

// parseVersion pulls x.y.z out of a --version line such as "hc 0.1.22"; it
// returns "" when the line has none
func parseVersion(line string) string {
	m := versionRe.FindString(line)
	return m
}

// compare orders two x.y.z versions: negative when a is older than b
func compare(a, b string) int {
	pa, pb := versionRe.FindStringSubmatch(a), versionRe.FindStringSubmatch(b)
	if pa == nil || pb == nil {
		return 0
	}
	for i := 1; i <= 3; i++ {
		x, _ := strconv.Atoi(pa[i])
		y, _ := strconv.Atoi(pb[i])
		if x != y {
			return x - y
		}
	}
	return 0
}
