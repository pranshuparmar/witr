package version

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// releaseBinaries is the names of the plain binaries .goreleaser.yml builds:
// witr-linux-amd64, and witr-linux-armv6 for its target linux_arm_6.
func releaseBinaries(t *testing.T) []string {
	t.Helper()
	data, err := os.ReadFile("../../.goreleaser.yml")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, m := range regexp.MustCompile(`(?m)^      - (linux|darwin|freebsd)_([a-z0-9]+)(?:_([a-z0-9]+))?$`).FindAllStringSubmatch(string(data), -1) {
		name := "witr-" + m[1] + "-" + m[2]
		if m[2] == "arm" {
			name += "v" + m[3]
		}
		names = append(names, name)
	}
	return names
}

// installScript is the path of install.sh and of the bash to run it with.
func installScript(t *testing.T) (script, bash string) {
	t.Helper()
	script, err := filepath.Abs("../../install.sh")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(script); os.IsNotExist(err) {
		t.Skip("install.sh isn't in this source tree (packaged builds ship only the Go sources)")
	}
	bash, err = exec.LookPath("bash")
	if err != nil || runtime.GOOS == "windows" {
		t.Skip("needs bash")
	}
	return script, bash
}

// standIns is a folder with scripts to run in place of the programs they are
// named after.
func standIns(t *testing.T, bash string, scripts map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range scripts {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("#!"+bash+"\n"+body+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// One of GitHub's addresses that doesn't answer doesn't hold up install.sh for
// minutes: each download has a time limit to connect.
func TestInstallScriptGivesUpOnSilentServers(t *testing.T) {
	script, bash := installScript(t)
	log := filepath.Join(t.TempDir(), "log")
	// Every download works, and is empty; the script stops at the checksums.
	bin := standIns(t, bash, map[string]string{"curl": `echo "$*" >>"$TEST_LOG"
case "$*" in */releases/latest*) echo '"tag_name": "v9.9.9",' ;; esac`})
	cmd := exec.Command(bash, script)
	cmd.Env = append(os.Environ(), "PATH="+bin+":"+os.Getenv("PATH"), "TEST_LOG="+log, "INSTALL_PREFIX="+t.TempDir())
	out, err := cmd.CombinedOutput()
	if err == nil || !strings.Contains(string(out), "isn't listed in SHA256SUMS") {
		t.Errorf("the script should stop at the checksums: %v\n%s", err, out)
	}
	asked, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(asked)), "\n")
	for _, file := range []string{"/releases/latest", "/v9.9.9/witr-", "/v9.9.9/SHA256SUMS", "/v9.9.9/witr.1"} {
		if !slices.ContainsFunc(lines, func(l string) bool { return strings.Contains(l, file) }) {
			t.Errorf("%s isn't asked for:\n%s", file, asked)
		}
	}
	for _, l := range lines {
		if !strings.Contains(l, "--connect-timeout ") {
			t.Errorf("no time limit: curl %s", l)
		}
	}
}

// install.sh reads the latest version from where GitHub's release page sends on
// to, and asks the API, which answers each address only so often, when that
// names none.
func TestInstallScriptFindsTheVersion(t *testing.T) {
	script, bash := installScript(t)
	bin := standIns(t, bash, map[string]string{
		"uname": `[ "$1" = -s ] && echo Linux || echo x86_64`,
		"curl": `case "$*" in
*api.github.com*) echo '"tag_name": "v1.1.1",' ;;
*/releases/latest*) printf %s "$TEST_SENDS_TO" ;;
*) echo "$*"; exit 22 ;;
esac`,
	})
	for _, tc := range []struct{ sendsTo, want string }{
		{"https://github.com/pranshuparmar/witr/releases/tag/v9.9.9", "/v9.9.9/witr-linux-amd64 "},
		{"https://github.com/pranshuparmar/witr/releases", "/v1.1.1/witr-linux-amd64 "},
		{"", "/v1.1.1/witr-linux-amd64 "},
	} {
		cmd := exec.Command(bash, script)
		cmd.Env = append(os.Environ(), "PATH="+bin+":"+os.Getenv("PATH"), "TEST_SENDS_TO="+tc.sendsTo, "INSTALL_PREFIX="+t.TempDir())
		if out, _ := cmd.CombinedOutput(); !strings.Contains(string(out), tc.want) {
			t.Errorf("the page sends on to %q: asks for %q, want %q", tc.sendsTo, out, tc.want)
		}
	}
}

// install.sh asks for the file built for the machine, under the name the
// release gives it, and says so when there is none.
func TestInstallScriptPicksTheBinary(t *testing.T) {
	script, bash := installScript(t)
	binaries := releaseBinaries(t)
	if len(binaries) == 0 {
		t.Fatal("no targets found in .goreleaser.yml")
	}

	// Stand-ins for uname and curl: the script's first download is the
	// binary, and there it stops.
	bin := standIns(t, bash, map[string]string{
		"uname": `[ "$1" = -s ] && echo "$TEST_OS" || echo "$TEST_MACHINE"`,
		"curl": `case "$*" in
*/releases/latest*) echo '"tag_name": "v9.9.9",' ;;
*) echo "$*"; exit 22 ;;
esac`,
	})

	for _, tc := range []struct{ os, machines, want string }{
		{"Linux", "x86_64 amd64", "witr-linux-amd64"},
		{"Linux", "aarch64 arm64", "witr-linux-arm64"},
		{"Linux", "loongarch64 loong64", "witr-linux-loong64"},
		{"Linux", "i386 i486 i586 i686", "witr-linux-386"},
		{"Linux", "armv6l armv7l armv8l", "witr-linux-armv6"},
		{"Linux", "armv5tel riscv64", ""},
		{"Darwin", "x86_64", "witr-darwin-amd64"},
		{"Darwin", "arm64", "witr-darwin-arm64"},
		{"FreeBSD", "amd64", "witr-freebsd-amd64"},
		{"FreeBSD", "arm64", "witr-freebsd-arm64"},
		{"FreeBSD", "i386 armv7", ""},
	} {
		if tc.want != "" && !slices.Contains(binaries, tc.want) {
			t.Errorf("%s isn't among the release's files: %v", tc.want, binaries)
		}
		for _, machine := range strings.Fields(tc.machines) {
			cmd := exec.Command(bash, script)
			cmd.Env = append(os.Environ(), "PATH="+bin+":"+os.Getenv("PATH"),
				"TEST_OS="+tc.os, "TEST_MACHINE="+machine, "INSTALL_PREFIX="+t.TempDir())
			out, err := cmd.CombinedOutput()
			if err == nil {
				t.Errorf("%s %s: the script went on without its download", tc.os, machine)
			}
			got := string(out)
			if tc.want == "" {
				if !strings.Contains(got, "Unsupported architecture: "+machine) {
					t.Errorf("%s %s: %q, want it refused as unsupported", tc.os, machine, got)
				}
			} else if !strings.Contains(got, "/v9.9.9/"+tc.want+" ") {
				t.Errorf("%s %s: asks for %q, want %s", tc.os, machine, got, tc.want)
			}
		}
	}
}
