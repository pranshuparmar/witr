//go:build darwin

package proc

import (
	"encoding/binary"
	"os"
	"slices"
	"testing"
)

func procargs2(argv, env, apple []string) []byte {
	buf := binary.NativeEndian.AppendUint32(nil, uint32(len(argv)))
	buf = append(buf, "/private/tmp/witre2e-envp\x00\x00\x00\x00"...)
	for _, part := range [][]string{argv, env} {
		for _, s := range part {
			buf = append(append(buf, s...), 0)
		}
	}
	buf = append(buf, 0)
	for _, s := range apple {
		buf = append(append(buf, s...), 0)
	}
	return buf
}

// Each string stays whole: a value with spaces isn't cut, an argument that
// looks like NAME=value isn't a variable, and the loader's strings after the
// environment aren't either.
func TestParseProcArgs2(t *testing.T) {
	argv := []string{"./witre2e-envp", "sleep", "1800", "ARGLIKE=fromargv", "arg with SPACE=inside", "DYLD_INSERT_LIBRARIES=/not/really.dylib"}
	env := []string{"PATH=/usr/bin:/bin", "WITRE2E_SP=hello world FAKEVAR=injected", "WITRE2E_NOTE=see DYLD_INSERT_LIBRARIES=/fake.dylib docs"}
	apple := []string{"executable_path=/private/tmp/witre2e-envp", "ptr_munge="}

	gotArgs, gotEnv, err := parseProcArgs2(procargs2(argv, env, apple))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(gotArgs, argv) {
		t.Errorf("args = %q, want %q", gotArgs, argv)
	}
	if !slices.Equal(gotEnv, env) {
		t.Errorf("env = %q, want %q", gotEnv, env)
	}

	if _, _, err := parseProcArgs2([]byte{1, 0}); err == nil {
		t.Error("a short buffer should be an error")
	}
	if a, e, err := parseProcArgs2(procargs2([]string{"only"}, nil, nil)); err != nil || !slices.Equal(a, []string{"only"}) || len(e) != 0 {
		t.Errorf("no environment: %q %q %v", a, e, err)
	}
}

// witr's own process can always be read.
func TestProcArgsSelf(t *testing.T) {
	args, env, err := procArgs(os.Getpid())
	if err != nil {
		t.Fatal(err)
	}
	if len(args) == 0 || len(env) == 0 || !slices.Contains(env, "PATH="+os.Getenv("PATH")) {
		t.Errorf("procArgs(self) = %d args, %d variables; PATH missing", len(args), len(env))
	}
}
