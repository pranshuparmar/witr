//go:build darwin

package proc

import (
	"bytes"
	"encoding/binary"
	"errors"
	"strings"
	"syscall"
	"unsafe"
)

// The kernel's csops system call, which reads a process's code-signing state
// (sys/codesign.h). Like proc_info it's made directly, as witr is built
// without cgo. Another user's process needs no privileges for these
// operations.
const (
	sysCSOps = 169 // SYS_csops

	csOpsStatus          = 0  // CS_OPS_STATUS: the process's CS_* flags
	csOpsEntitlements    = 7  // CS_OPS_ENTITLEMENTS_BLOB: XML entitlements
	csOpsDEREntitlements = 16 // CS_OPS_DER_ENTITLEMENTS_BLOB: DER entitlements

	csRuntime = 0x00010000 // CS_RUNTIME: the hardened runtime

	// maxEntitlements bounds the entitlements witr reads of one process.
	maxEntitlements = 1 << 20
)

// appSandboxKey is the entitlement that puts a program in the App Sandbox.
const appSandboxKey = "com.apple.security.app-sandbox"

func csops(pid, op int, buf []byte) error {
	var p unsafe.Pointer
	if len(buf) > 0 {
		p = unsafe.Pointer(&buf[0])
	}
	_, _, errno := syscall.Syscall6(sysCSOps, uintptr(pid), uintptr(op), uintptr(p), uintptr(len(buf)), 0, 0)
	if errno != 0 {
		return errno
	}
	return nil
}

// codeSigningLabel describes what confines or hardens pid as macOS's code
// signing says: "App Sandbox", "hardened runtime", both, or "" for neither
// or a process witr can't ask about.
func codeSigningLabel(pid int) string {
	var status [4]byte
	if csops(pid, csOpsStatus, status[:]) != nil {
		return ""
	}
	sandboxed := false
	for _, op := range []int{csOpsEntitlements, csOpsDEREntitlements} {
		if blob := entitlementsBlob(pid, op); blob != nil {
			sandboxed = sandboxEntitled(blob)
			break
		}
	}
	return securityContext(binary.LittleEndian.Uint32(status[:]), sandboxed)
}

// securityContext names the App Sandbox and the hardened runtime, in that
// order, from the code-signing flags and the sandbox entitlement.
func securityContext(flags uint32, sandboxed bool) string {
	var parts []string
	if sandboxed {
		parts = append(parts, "App Sandbox")
	}
	if flags&csRuntime != 0 {
		parts = append(parts, "hardened runtime")
	}
	return strings.Join(parts, ", ")
}

// entitlementsBlob returns pid's entitlements blob for op without its 8-byte
// header (a big-endian magic and length), or nil when there is none. The
// kernel answers ERANGE to a buffer that's too small, with the length it
// needs in the header.
func entitlementsBlob(pid, op int) []byte {
	header := make([]byte, 8)
	err := csops(pid, op, header)
	if err == nil {
		return nil // no entitlements: the kernel sent an empty header
	}
	if !errors.Is(err, syscall.ERANGE) {
		return nil
	}
	size := int(binary.BigEndian.Uint32(header[4:]))
	if size <= 8 || size > maxEntitlements {
		return nil
	}
	buf := make([]byte, size)
	if csops(pid, op, buf) != nil {
		return nil
	}
	return buf[8:]
}

// sandboxEntitled reports whether an entitlements blob, XML or DER, sets the
// App Sandbox entitlement to true.
func sandboxEntitled(blob []byte) bool {
	// XML: <key>com.apple.security.app-sandbox</key> then <true/>.
	if _, rest, ok := bytes.Cut(blob, []byte("<key>"+appSandboxKey+"</key>")); ok {
		return bytes.HasPrefix(bytes.TrimLeft(rest, " \t\r\n"), []byte("<true/>"))
	}
	// DER: the key as a UTF8String (tag 0x0c, short length), then a BOOLEAN
	// (tag 0x01, length 1) whose value isn't 0.
	key := append([]byte{0x0c, byte(len(appSandboxKey))}, appSandboxKey...)
	if _, rest, ok := bytes.Cut(blob, key); ok {
		return len(rest) >= 3 && rest[0] == 0x01 && rest[1] == 0x01 && rest[2] != 0
	}
	return false
}
