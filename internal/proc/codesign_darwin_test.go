//go:build darwin

package proc

import (
	"os"
	"testing"
)

func TestSecurityContext(t *testing.T) {
	for _, tc := range []struct {
		flags     uint32
		sandboxed bool
		want      string
	}{
		{0, false, ""},
		{csRuntime, false, "hardened runtime"},
		{0, true, "App Sandbox"},
		{csRuntime | 0x1, true, "App Sandbox, hardened runtime"},
	} {
		if got := securityContext(tc.flags, tc.sandboxed); got != tc.want {
			t.Errorf("securityContext(%#x, %v) = %q, want %q", tc.flags, tc.sandboxed, got, tc.want)
		}
	}
}

func TestSandboxEntitled(t *testing.T) {
	der := func(value byte) []byte {
		b := []byte{0x70, 0x2a, 0x30, 0x28}
		b = append(b, 0x0c, byte(len(appSandboxKey)))
		b = append(b, appSandboxKey...)
		return append(b, 0x01, 0x01, value)
	}
	for _, tc := range []struct {
		name string
		blob []byte
		want bool
	}{
		{"xml true", []byte("<plist><dict>\n\t<key>com.apple.security.app-sandbox</key>\n\t<true/>\n</dict></plist>"), true},
		{"xml false", []byte("<dict><key>com.apple.security.app-sandbox</key><false/></dict>"), false},
		{"xml other key", []byte("<dict><key>com.apple.security.network.client</key><true/></dict>"), false},
		{"der true", der(0xff), true},
		{"der false", der(0x00), false},
		{"empty", nil, false},
	} {
		if got := sandboxEntitled(tc.blob); got != tc.want {
			t.Errorf("%s: sandboxEntitled = %v, want %v", tc.name, got, tc.want)
		}
	}
}

// witr's own process can always be asked about: the test binary, signed by
// the linker, has neither the sandbox nor the hardened runtime.
func TestCodeSigningLabelSelf(t *testing.T) {
	var status [4]byte
	if err := csops(os.Getpid(), csOpsStatus, status[:]); err != nil {
		t.Fatalf("csops(self, CS_OPS_STATUS): %v", err)
	}
	if got := codeSigningLabel(os.Getpid()); got != "" {
		t.Errorf("codeSigningLabel(self) = %q, want none for a linker-signed test binary", got)
	}
}
