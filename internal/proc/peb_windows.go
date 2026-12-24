//go:build windows

package proc

import (
	"errors"
	"fmt"
	"math"
	"path/filepath"
	"slices"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Win32 API constants and structures
const (
	PROCESS_QUERY_INFORMATION         = 0x0400
	PROCESS_VM_READ                   = 0x0010
	PROCESS_QUERY_LIMITED_INFORMATION = 0x1000
)

var (
	modntdll                      = syscall.NewLazyDLL("ntdll.dll")
	procNtQueryInfo               = modntdll.NewProc("NtQueryInformationProcess")
	modkernel32                   = syscall.NewLazyDLL("kernel32.dll")
	procReadProcessMem            = modkernel32.NewProc("ReadProcessMemory")
	procGetProcessTimes           = modkernel32.NewProc("GetProcessTimes")
	procQueryFullProcessImageName = modkernel32.NewProc("QueryFullProcessImageNameW")
)

type processBasicInformation struct {
	ExitStatus                   uintptr
	PebBaseAddress               uintptr
	AffinityMask                 uintptr
	BasePriority                 uintptr
	UniqueProcessId              uintptr
	InheritedFromUniqueProcessId uintptr
}

// processExtendedBasicInformation is PROCESS_EXTENDED_BASIC_INFORMATION;
// Size must hold its size before the query.
type processExtendedBasicInformation struct {
	Size      uintptr
	BasicInfo processBasicInformation
	Flags     uint32
}

// secureProcessFlag marks a process running in isolated user mode (a VBS
// trustlet, such as LsaIso).
const secureProcessFlag = 1 << 7

type unicodeString struct {
	Length        uint16
	MaximumLength uint16
	Buffer        uintptr
}

// Partial RTL_USER_PROCESS_PARAMETERS
type rtlUserProcessParameters struct {
	Reserved1              [16]byte
	Reserved2              [5]uintptr
	CurrentDirectoryPath   unicodeString
	CurrentDirectoryHandle uintptr
	DllPath                unicodeString
	ImagePathName          unicodeString
	CommandLine            unicodeString
	Environment            uintptr
}

type Win32ProcessInfo struct {
	PPID        int
	CommandLine string
	Exe         string
	Cwd         string
	Env         []string
	EnvRead     bool   // false when the environment couldn't be read
	EnvHidden   string // why Windows keeps the environment even from administrators
	StartedAt   time.Time
}

// envProtectedReason says why a protected or isolated process's environment
// can't be read.
const envProtectedReason = "Windows protects this process's memory, even from administrators"

func GetProcessDetailedInfo(pid int) (Win32ProcessInfo, error) {
	var info Win32ProcessInfo

	// 1. Try Full Access (Query Info + VM Read)
	handle, err := syscall.OpenProcess(PROCESS_QUERY_INFORMATION|PROCESS_VM_READ, false, uint32(pid))
	if err == nil {
		defer syscall.CloseHandle(handle)
		if !isPID(windows.Handle(handle), pid) {
			return info, fmt.Errorf("process %d does not exist", pid)
		}
		err := getFullProcessInfo(handle, pid, &info)
		if err == nil {
			return info, nil
		}
		// If getFullProcessInfo fails (e.g. PEB read error), fall through to limited
	}

	// 2. Fallback: Try Limited Access (Query Limited Info)
	// This allows getting Exe Path and Start Time for elevated processes from standard user.
	handleLimited, err := syscall.OpenProcess(PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		if !snapshotFallback(err) {
			return info, err
		}
		// Fallback: If we can't open the process (Access Denied), try getting basic info from the snapshot.
		// Its start time is there too, so a reused parent PID is still caught.
		snap, snapErr := getInfoFromSnapshot(pid)
		if snapErr == nil {
			info.PPID = snap.PPID
			info.Exe = snap.Exe
			info.CommandLine = snap.Exe
			info.StartedAt = snap.Started
			return info, nil
		}
		return info, err
	}
	defer syscall.CloseHandle(handleLimited)
	if !isPID(windows.Handle(handleLimited), pid) {
		return info, fmt.Errorf("process %d does not exist", pid)
	}

	// Get Start Time
	info.StartedAt = getProcessStartTime(handleLimited)

	// Get PPID, a fallback image name and a fallback start time from the snapshot.
	snap, _ := getInfoFromSnapshot(pid)
	info.PPID = snap.PPID
	if info.StartedAt.IsZero() {
		info.StartedAt = snap.Started
	}

	// Prefer the full image path. Fall back to the snapshot's bare image name
	// for minimal/system processes (System, Memory Compression, vmmemWSL) whose
	// path can't be queried, so the name still resolves instead of being blank.
	exePath := getProcessImageName(handleLimited)
	if exePath == "" {
		exePath = snap.Exe
	}
	info.Exe = exePath
	// The command line needs no more than this handle's rights.
	info.CommandLine = processCmdline(handleLimited)
	if info.CommandLine == "" && exePath != "" {
		info.CommandLine = filepath.Base(exePath)
	}

	// Cwd and Env are unavailable without VM_READ. A minimal process (System,
	// Registry, Memory Compression) has no environment at all, and a protected
	// or isolated one's memory is kept even from administrators.
	info.Cwd = ""
	info.Env = []string{}
	switch {
	case withoutPEB(windows.Handle(handleLimited)):
		info.EnvRead = true
	case memoryProtected(windows.Handle(handleLimited)):
		info.EnvHidden = envProtectedReason
	}

	return info, nil
}

// withoutPEB reports whether the process has no PEB, and so no environment,
// as minimal processes don't. Under WoW64 a 64-bit process's PEB address reads
// as 0 too, so a 32-bit witr there can't tell.
func withoutPEB(h windows.Handle) bool {
	if underWoW64() {
		return false
	}
	ext, ok := extendedBasicInfo(h)
	return ok && ext.BasicInfo.PebBaseAddress == 0
}

// memoryProtected reports whether Windows keeps the process's memory from
// other processes, administrators included: a protected process (PP or PPL),
// or a secure one running in isolated user mode.
func memoryProtected(h windows.Handle) bool {
	var level uint8 // PS_PROTECTION: type in the low 3 bits, signer above
	if windows.NtQueryInformationProcess(h, windows.ProcessProtectionInformation,
		unsafe.Pointer(&level), uint32(unsafe.Sizeof(level)), nil) == nil && level&7 != 0 {
		return true
	}
	ext, ok := extendedBasicInfo(h)
	return ok && ext.Flags&secureProcessFlag != 0
}

func extendedBasicInfo(h windows.Handle) (processExtendedBasicInformation, bool) {
	ext := processExtendedBasicInformation{Size: unsafe.Sizeof(processExtendedBasicInformation{})}
	err := windows.NtQueryInformationProcess(h, windows.ProcessBasicInformation,
		unsafe.Pointer(&ext), uint32(ext.Size), nil)
	return ext, err == nil
}

// underWoW64 reports whether witr is a 32-bit program on 64-bit Windows.
var underWoW64 = sync.OnceValue(func() bool {
	var wow64 bool
	return windows.IsWow64Process(windows.CurrentProcess(), &wow64) == nil && wow64
})

// A program that has just started moves its parameters and environment to
// memory of its own, and for about a millisecond they read as missing, empty
// or cut short. So one younger than startingFor is read again, up to
// startReads times startReadGap apart.
const (
	startingFor  = time.Second
	startReads   = 25
	startReadGap = 2 * time.Millisecond
)

// getFullProcessInfo reads what a process's own memory holds.
func getFullProcessInfo(handle syscall.Handle, pid int, info *Win32ProcessInfo) error {
	read := func() (Win32ProcessInfo, error) {
		var i Win32ProcessInfo
		err := readProcessInfo(handle, pid, &i)
		return i, err
	}
	first, err := read()
	if age := time.Since(first.StartedAt); age >= 0 && age < startingFor {
		first, err = settledInfo(first, err, func() (Win32ProcessInfo, error) {
			time.Sleep(startReadGap)
			return read()
		})
	}
	*info = first
	return err
}

// settledInfo repeats a read that gave info and err until two reads with an
// environment agree. When none do, as for a program started without any
// variables, it returns the last read with one, else the last that worked.
func settledInfo(info Win32ProcessInfo, err error, read func() (Win32ProcessInfo, error)) (Win32ProcessInfo, error) {
	whole := err == nil && len(info.Env) > 0
	for range startReads {
		again, againErr := read()
		if againErr != nil {
			continue
		}
		if len(again.Env) == 0 {
			if !whole {
				info, err = again, nil
			}
			continue
		}
		same := whole && again.Cwd == info.Cwd && again.CommandLine == info.CommandLine && slices.Equal(again.Env, info.Env)
		info, err, whole = again, nil, true
		if same {
			break
		}
	}
	return info, err
}

// readProcessInfo is one read of the process's memory for getFullProcessInfo.
func readProcessInfo(handle syscall.Handle, pid int, info *Win32ProcessInfo) error {
	info.StartedAt = getProcessStartTime(handle)

	var pbi processBasicInformation
	var returnLength uint32
	status, _, _ := procNtQueryInfo.Call(
		uintptr(handle),
		0, // ProcessBasicInformation
		uintptr(unsafe.Pointer(&pbi)),
		uintptr(unsafe.Sizeof(pbi)),
		uintptr(unsafe.Pointer(&returnLength)),
	)

	if status != 0 {
		return fmt.Errorf("NtQueryInformationProcess failed with status %x", status)
	}

	info.PPID = int(pbi.InheritedFromUniqueProcessId)

	if pbi.PebBaseAddress == 0 {
		return fmt.Errorf("PEB Base Address is 0")
	}

	// Read PEB
	var pebPtr uintptr
	paramsOffset := uintptr(0x20)
	if unsafe.Sizeof(uintptr(0)) == 4 {
		paramsOffset = 0x10
	}

	if !readProcessMemory(handle, pbi.PebBaseAddress+paramsOffset, unsafe.Pointer(&pebPtr), unsafe.Sizeof(pebPtr)) {
		return fmt.Errorf("failed to read PEB ProcessParameters address")
	}

	var params rtlUserProcessParameters
	if !readProcessMemory(handle, pebPtr, unsafe.Pointer(&params), unsafe.Sizeof(params)) {
		return fmt.Errorf("failed to read ProcessParameters struct")
	}

	info.Cwd = readUnicodeString(handle, params.CurrentDirectoryPath)
	info.CommandLine = readUnicodeString(handle, params.CommandLine)
	// The path as the file system spells it, as a read with limited rights
	// gets it, so a process's name doesn't change with witr's rights.
	info.Exe = getProcessImageName(handle)
	if info.Exe == "" {
		info.Exe = readUnicodeString(handle, params.ImagePathName)
	}
	info.Env, info.EnvRead = readEnvironmentBlock(handle, params.Environment)

	// A 32-bit program on 64-bit Windows keeps its working folder and
	// environment in its own 32-bit PEB; the 64-bit one holds what it
	// started with, which stays for whatever the 32-bit one doesn't give.
	if peb32 := wow64PEB(handle); peb32 != 0 {
		if cwd, env, envRead, ok := readPEB32(handle, peb32); ok {
			if cwd != "" {
				info.Cwd = cwd
			}
			if envRead {
				info.Env, info.EnvRead = env, true
			}
		}
	}

	return nil
}

// wow64PEB is the address of a 32-bit process's own PEB when witr runs as a
// 64-bit program, or 0 for a native process.
func wow64PEB(handle syscall.Handle) uintptr {
	if unsafe.Sizeof(uintptr(0)) != 8 {
		return 0
	}
	var peb32 uintptr
	if windows.NtQueryInformationProcess(windows.Handle(handle), windows.ProcessWow64Information,
		unsafe.Pointer(&peb32), uint32(unsafe.Sizeof(peb32)), nil) != nil {
		return 0
	}
	return peb32
}

// unicodeString32 is a UNICODE_STRING in a 32-bit process's memory.
type unicodeString32 struct {
	Length        uint16
	MaximumLength uint16
	Buffer        uint32
}

// Offsets in a 32-bit PEB and its RTL_USER_PROCESS_PARAMETERS.
const (
	peb32Params      = 0x10
	params32Cwd      = 0x24
	params32Environ  = 0x48
	unicodeString32N = 8
)

// readPEB32 reads the working folder and environment from a 32-bit
// process's own PEB at peb32. ok is false when its parameters can't be read.
func readPEB32(handle syscall.Handle, peb32 uintptr) (cwd string, env []string, envRead, ok bool) {
	var params, envAddr uint32
	var dir unicodeString32
	if !readProcessMemory(handle, peb32+peb32Params, unsafe.Pointer(&params), 4) || params == 0 ||
		!readProcessMemory(handle, uintptr(params)+params32Cwd, unsafe.Pointer(&dir), unicodeString32N) ||
		!readProcessMemory(handle, uintptr(params)+params32Environ, unsafe.Pointer(&envAddr), 4) {
		return "", nil, false, false
	}
	cwd = readUnicodeString(handle, unicodeString{Length: dir.Length, MaximumLength: dir.MaximumLength, Buffer: uintptr(dir.Buffer)})
	env, envRead = readEnvironmentBlock(handle, uintptr(envAddr))
	return cwd, env, envRead, true
}

func readProcessMemory(handle syscall.Handle, addr uintptr, dest unsafe.Pointer, size uintptr) bool {
	// lpNumberOfBytesRead is a SIZE_T* (pointer-sized: 8 bytes on x64). It MUST
	// be uintptr, not uint32 — a uint32 here lets the kernel write 8 bytes into
	// a 4-byte slot, corrupting adjacent memory and causing nondeterministic
	// crashes far from this call site.
	var read uintptr
	ret, _, _ := procReadProcessMem.Call(
		uintptr(handle),
		addr,
		uintptr(dest),
		size,
		uintptr(unsafe.Pointer(&read)),
	)
	return ret != 0
}

// readEnvironmentBlock reads a process's environment from its PEB. The block is
// a run of "KEY=VALUE\0" entries terminated by an empty entry (a \0\0). It is
// read in chunks until that terminator appears or a read fails, and bounded so a
// corrupt pointer can't drive an unbounded read of remote memory. A chunk ends
// where the memory region holding it does: a read past it fails whole, and
// blocks are rarely page-aligned. ok is false when none of it could be read.
func readEnvironmentBlock(handle syscall.Handle, addr uintptr) (env []string, ok bool) {
	if addr == 0 {
		return nil, true
	}
	const chunkWords = 2048    // 4 KiB per read
	const maxWords = 64 * 1024 // cap at 128 KiB
	var block []uint16
	for len(block) < maxWords {
		at := addr + uintptr(len(block)*2)
		words := min(chunkWords, regionWords(handle, at))
		if words == 0 {
			break
		}
		buf := make([]uint16, words)
		if !readProcessMemory(handle, at, unsafe.Pointer(&buf[0]), uintptr(len(buf)*2)) {
			break
		}
		block = append(block, buf...)
		if envBlockEnd(block) >= 0 {
			break
		}
	}
	return parseEnvBlock(block), len(block) > 0
}

// regionWords is how many UTF-16 words of the memory region holding addr lie
// from addr on, or no limit when Windows can't say.
func regionWords(handle syscall.Handle, addr uintptr) int {
	var mbi windows.MemoryBasicInformation
	if windows.VirtualQueryEx(windows.Handle(handle), addr, &mbi, unsafe.Sizeof(mbi)) != nil {
		return math.MaxInt
	}
	end := mbi.BaseAddress + mbi.RegionSize
	if end <= addr {
		return 0
	}
	return int((end - addr) / 2)
}

// envBlockEnd returns the index of the \0\0 terminator, or -1 if not yet read.
func envBlockEnd(block []uint16) int {
	for i := 0; i+1 < len(block); i++ {
		if block[i] == 0 && block[i+1] == 0 {
			return i
		}
	}
	return -1
}

// parseEnvBlock splits the environment block into "KEY=VALUE" entries, stopping
// at the empty entry that terminates it.
func parseEnvBlock(block []uint16) []string {
	var env []string
	start := 0
	for i := 0; i < len(block); i++ {
		if block[i] != 0 {
			continue
		}
		if i == start { // empty entry: end of block
			break
		}
		env = append(env, syscall.UTF16ToString(block[start:i]))
		start = i + 1
	}
	return env
}

func readUnicodeString(handle syscall.Handle, us unicodeString) string {
	// us.Length is a byte count. Read only whole uint16 code units, and never
	// more bytes than the destination buffer holds: a malformed (odd or partial)
	// Length from an incomplete PEB read must not overrun buf.
	n := int(us.Length) / 2
	if n == 0 || us.Buffer == 0 {
		return ""
	}
	buf := make([]uint16, n)
	if !readProcessMemory(handle, us.Buffer, unsafe.Pointer(&buf[0]), uintptr(n*2)) {
		return ""
	}
	return syscall.UTF16ToString(buf)
}

// snapshotFallback reports whether a process that OpenProcess refused with
// err may still be read from the process snapshot: only one witr may not open
// (ERROR_ACCESS_DENIED: a protected process, or an elevated one for a user).
// Any other error, ERROR_INVALID_PARAMETER above all, means no process has
// the PID any more, though the snapshot witr all keeps for its run still
// lists it.
func snapshotFallback(err error) bool {
	return errors.Is(err, syscall.ERROR_ACCESS_DENIED)
}

func getProcessStartTime(handle syscall.Handle) time.Time {
	var creation, exit, kernel, user syscall.Filetime
	ret, _, _ := procGetProcessTimes.Call(
		uintptr(handle),
		uintptr(unsafe.Pointer(&creation)),
		uintptr(unsafe.Pointer(&exit)),
		uintptr(unsafe.Pointer(&kernel)),
		uintptr(unsafe.Pointer(&user)),
	)
	if ret == 0 {
		return time.Time{}
	}
	return time.Unix(0, creation.Nanoseconds())
}

func getProcessImageName(handle syscall.Handle) string {
	buf := make([]uint16, 1024)
	size := uint32(len(buf))
	// QueryFullProcessImageNameW(hProcess, 0, lpExeName, lpdwSize)
	ret, _, _ := procQueryFullProcessImageName.Call(
		uintptr(handle),
		0,
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(unsafe.Pointer(&size)),
	)
	if ret == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf[:size])
}

// ImagePath is the full path of pid's executable, or "" when witr may not
// open the process or no process has the PID.
func ImagePath(pid int) string {
	if pid <= 0 || uint64(pid) > math.MaxUint32 {
		return ""
	}
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		return ""
	}
	defer func() { _ = windows.CloseHandle(h) }()
	if !isPID(h, pid) {
		return ""
	}
	return getProcessImageName(syscall.Handle(h))
}

func getInfoFromSnapshot(pid int) (processSnapshot, error) {
	procs, err := enumerateProcesses()
	if err != nil {
		return processSnapshot{}, err
	}
	for _, p := range procs {
		if p.PID == pid {
			return p, nil
		}
	}
	return processSnapshot{}, fmt.Errorf("process %d not found in snapshot", pid)
}

// processCommandLineInformation is the NtQueryInformationProcess class (60,
// Windows 8.1+) that returns a process's command line.
const processCommandLineInformation = 60

// windowsProcessCmdline returns a process's full command line via
// NtQueryInformationProcess(ProcessCommandLineInformation). The kernel copies
// the command line into our own buffer, so — unlike walking the PEB with
// ReadProcessMemory — there is no remote process-memory access: inaccessible or
// unusual processes return an error, and any anomaly degrades to an empty
// string rather than faulting. Safe to call across the whole process list.
func windowsProcessCmdline(pid int) string {
	handle, err := syscall.OpenProcess(PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		return ""
	}
	defer syscall.CloseHandle(handle)
	return processCmdline(handle)
}

// processCmdline is windowsProcessCmdline for an open process handle, which
// needs PROCESS_QUERY_LIMITED_INFORMATION.
func processCmdline(handle syscall.Handle) string {
	const statusInfoLengthMismatch = 0xC0000004
	bufLen := uint32(4096)
	for attempt := 0; attempt < 2; attempt++ {
		buf := make([]byte, bufLen)
		var retLen uint32
		status, _, _ := procNtQueryInfo.Call(
			uintptr(handle),
			uintptr(processCommandLineInformation),
			uintptr(unsafe.Pointer(&buf[0])),
			uintptr(bufLen),
			uintptr(unsafe.Pointer(&retLen)),
		)
		// Buffer too small: grow to the reported size and retry once.
		if uint32(status) == statusInfoLengthMismatch && retLen > bufLen && retLen <= 1<<20 {
			bufLen = retLen
			continue
		}
		if status != 0 {
			return ""
		}

		// The buffer starts with a UNICODE_STRING whose Buffer points into the
		// same buffer, just past the struct. Validate every offset before use.
		us := (*unicodeString)(unsafe.Pointer(&buf[0]))
		if us.Length == 0 || us.Buffer == 0 {
			return ""
		}
		base := uintptr(unsafe.Pointer(&buf[0]))
		if us.Buffer < base {
			return ""
		}
		offset := us.Buffer - base
		if offset+uintptr(us.Length) > uintptr(len(buf)) {
			return ""
		}
		return syscall.UTF16ToString(unsafe.Slice((*uint16)(unsafe.Pointer(&buf[offset])), int(us.Length)/2))
	}
	return ""
}
