//go:build windows

package target

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"unicode/utf16"
	"unsafe"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"golang.org/x/sys/windows"
)

// Restart Manager (rstrtmgr.dll) enumerates the processes holding a file open.
// The kernel copies results into our buffer, so there is no remote
// process-memory access.
var (
	modRstrtmgr             = windows.NewLazySystemDLL("rstrtmgr.dll") // never one beside witr.exe
	procRmStartSession      = modRstrtmgr.NewProc("RmStartSession")
	procRmRegisterResources = modRstrtmgr.NewProc("RmRegisterResources")
	procRmGetList           = modRstrtmgr.NewProc("RmGetList")
	procRmEndSession        = modRstrtmgr.NewProc("RmEndSession")
)

const (
	cchRmSessionKey       = 32  // CCH_RM_SESSION_KEY
	errorAccessDenied     = 5   // ERROR_ACCESS_DENIED
	errorSharingViolation = 32  // ERROR_SHARING_VIOLATION
	errorMoreData         = 234 // ERROR_MORE_DATA
	maxPath               = 260 // MAX_PATH, the terminating NUL included
)

type rmUniqueProcess struct {
	ProcessID        uint32
	ProcessStartTime syscall.Filetime
}

// rmProcessInfo mirrors RM_PROCESS_INFO exactly. The array sizes are
// CCH_RM_MAX_APP_NAME+1 (256) and CCH_RM_MAX_SVC_NAME+1 (64); a wrong size would
// misread the kernel-filled buffer (see TestRmProcessInfoSize).
type rmProcessInfo struct {
	Process          rmUniqueProcess
	AppName          [256]uint16
	ServiceShortName [64]uint16
	ApplicationType  uint32
	AppStatus        uint32
	TSSessionID      uint32
	Restartable      int32
}

func ResolveFile(path string) ([]int, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		abs = path
	}
	fi, err := os.Stat(abs)
	switch {
	case outOfReach(err): // before ErrNotExist, which takes some of these too
		return nil, fmt.Errorf("can't tell which process holds %s: Windows can't reach that network folder", abs)
	case errors.Is(err, fs.ErrNotExist):
		return nil, NotFound("file %s does not exist", abs)
	case errors.Is(err, windows.ERROR_INVALID_NAME):
		return nil, fmt.Errorf("invalid file: Windows allows no file called %s", abs)
	case err == nil && fi.IsDir():
		return nil, fmt.Errorf("invalid file: %s is a folder, and Windows tells only which process holds a file", abs)
	}
	name, err := rmPath(abs)
	if err != nil {
		return nil, err
	}
	pathPtr, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return nil, fmt.Errorf("invalid path %q: %w", path, err)
	}

	var session uint32
	sessionKey := make([]uint16, cchRmSessionKey+1)
	if ret, _, _ := procRmStartSession.Call(
		uintptr(unsafe.Pointer(&session)),
		0,
		uintptr(unsafe.Pointer(&sessionKey[0])),
	); ret != 0 {
		return nil, rmError("RmStartSession", ret, abs)
	}
	defer func() { _, _, _ = procRmEndSession.Call(uintptr(session)) }()

	// rgsFileNames is an array of WCHAR* — &pathPtr is a one-element array.
	if ret, _, _ := procRmRegisterResources.Call(
		uintptr(session),
		1, // nFiles
		uintptr(unsafe.Pointer(&pathPtr)),
		0, 0, // nApplications, rgApplications
		0, 0, // nServices, rgsServiceNames
	); ret != 0 {
		return nil, rmError("RmRegisterResources", ret, abs)
	}
	runtime.KeepAlive(pathPtr)

	infos, err := rmHolders(session, abs)
	if err != nil {
		return nil, err
	}

	// A holder that exited since (a scanner or indexer that opened the file
	// for a moment) isn't one any more, and another witr asking about the
	// file at the same moment is only looking.
	looking := witrLookups(abs)
	var pids []int
	seen := make(map[int]bool)
	for _, info := range infos {
		pid := int(info.Process.ProcessID)
		if pid > 0 && !seen[pid] && !looking(pid) && !procpkg.Gone(pid) {
			pids = append(pids, pid)
			seen[pid] = true
		}
	}
	if len(pids) == 0 {
		return nil, NotFound("no process is holding %s", abs)
	}
	return pids, nil
}

// outOfReach reports whether err, from looking at a file, says that its server
// or shared folder can't be reached, so nothing about the file itself.
func outOfReach(err error) bool {
	var errno syscall.Errno
	if !errors.As(err, &errno) {
		return false
	}
	switch errno {
	case windows.ERROR_REM_NOT_LIST, windows.ERROR_BAD_NETPATH, windows.ERROR_UNEXP_NET_ERR,
		windows.ERROR_NETNAME_DELETED, windows.ERROR_BAD_NET_NAME, windows.ERROR_SEM_TIMEOUT,
		windows.ERROR_NETWORK_UNREACHABLE, windows.ERROR_HOST_UNREACHABLE:
		return true
	}
	return false
}

// witrLookups reports which other holders of abs run this same witr program.
// Restart Manager opens the file in the process that asks about it, so two
// lookups of one file at once would list each other. Its own query doesn't
// list the asking process, so a witr that finds itself really holds the file.
// Every running witr holds its own executable, so for that file they are real
// holders too.
func witrLookups(abs string) func(pid int) bool {
	none := func(int) bool { return false }
	me := os.Getpid()
	self, err := os.Executable()
	if err != nil {
		return none
	}
	selfInfo, err := os.Stat(self)
	if err != nil {
		return none
	}
	if fi, err := os.Stat(abs); err == nil && os.SameFile(fi, selfInfo) {
		return none
	}
	return func(pid int) bool {
		if pid == me {
			return false
		}
		exe := procpkg.ImagePath(pid)
		if exe == "" {
			return false
		}
		fi, err := os.Stat(exe)
		return err == nil && os.SameFile(fi, selfInfo)
	}
}

// rmHolders lists the processes Restart Manager finds holding the session's
// file. The list can grow between asking for its size and reading it, so it
// asks again, with room to spare, while there is more.
func rmHolders(session uint32, path string) ([]rmProcessInfo, error) {
	var infos []rmProcessInfo
	for attempt := 0; ; attempt++ {
		var needed, rebootReasons uint32
		count := uint32(len(infos))
		var buf uintptr
		if len(infos) > 0 {
			buf = uintptr(unsafe.Pointer(&infos[0]))
		}
		ret, _, _ := procRmGetList.Call(
			uintptr(session),
			uintptr(unsafe.Pointer(&needed)),
			uintptr(unsafe.Pointer(&count)),
			buf,
			uintptr(unsafe.Pointer(&rebootReasons)),
		)
		switch {
		case ret == 0:
			return infos[:min(int(count), len(infos))], nil
		case ret != errorMoreData || attempt == 4:
			return nil, rmError("RmGetList", ret, path)
		}
		infos = make([]rmProcessInfo, needed+4)
	}
}

// rmPath is the name Restart Manager is given for abs. It takes no path of
// MAX_PATH characters or more, even with the \\?\ prefix, so a longer one goes
// by its short (8.3) name, where the volume keeps them.
func rmPath(abs string) (string, error) {
	plain := win32Path(abs)
	if len(utf16.Encode([]rune(plain))) < maxPath {
		return plain, nil
	}
	long, err := syscall.UTF16PtrFromString(extendedPath(plain))
	if err != nil {
		return "", fmt.Errorf("invalid path %q: %w", abs, err)
	}
	buf := make([]uint16, 32768)
	if n, err := syscall.GetShortPathName(long, &buf[0], uint32(len(buf))); err == nil && n > 0 && int(n) < len(buf) {
		short := win32Path(syscall.UTF16ToString(buf[:n]))
		if len(utf16.Encode([]rune(short))) < maxPath {
			return short, nil
		}
	}
	return "", fmt.Errorf("%w: finding which process holds a path of %d characters or more (%s), as Windows' Restart Manager takes only shorter ones", ErrUnsupported, maxPath, abs)
}

// rmError explains a Restart Manager failure. Access to the file denied, or
// a file Windows keeps for its own use, is a permission error (exit 3).
func rmError(call string, ret uintptr, path string) error {
	switch ret {
	case errorAccessDenied:
		hint := ""
		if !procpkg.Elevated() {
			hint = " (try an administrator terminal)"
		}
		return fmt.Errorf("%w %s: access denied%s", ErrFileUncheckable, path, hint)
	case errorSharingViolation:
		return fmt.Errorf("%w %s: Windows keeps it open for its own use", ErrFileUncheckable, path)
	}
	return fmt.Errorf("%s failed for %s: %w", call, path, syscall.Errno(ret))
}
