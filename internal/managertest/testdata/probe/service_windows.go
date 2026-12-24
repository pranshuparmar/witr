package main

import (
	"os"
	"time"

	"golang.org/x/sys/windows"
)

func detach() { os.Exit(2) }

// runService answers the Service Control Manager, which ends a program that
// doesn't within 30 seconds of starting it.
func runService(name string) {
	namePtr, err := windows.UTF16PtrFromString(name)
	check(err)
	stop := make(chan struct{}, 1)
	control := windows.NewCallback(func(code, _ uint32, _, _ uintptr) uintptr {
		if code == windows.SERVICE_CONTROL_STOP {
			select {
			case stop <- struct{}{}:
			default:
			}
		}
		return 0
	})
	main := windows.NewCallback(func(uint32, uintptr) uintptr {
		handle, err := windows.RegisterServiceCtrlHandlerEx(namePtr, control, 0)
		check(err)
		status := windows.SERVICE_STATUS{ServiceType: windows.SERVICE_WIN32_OWN_PROCESS, CurrentState: windows.SERVICE_RUNNING, ControlsAccepted: windows.SERVICE_ACCEPT_STOP}
		check(windows.SetServiceStatus(handle, &status))
		work()
		select {
		case <-stop:
		case <-time.After(lifetime):
		}
		status.CurrentState, status.ControlsAccepted = windows.SERVICE_STOPPED, 0
		_ = windows.SetServiceStatus(handle, &status)
		return 0
	})
	table := []windows.SERVICE_TABLE_ENTRY{{ServiceName: namePtr, ServiceProc: main}, {}}
	check(windows.StartServiceCtrlDispatcher(&table[0]))
}
