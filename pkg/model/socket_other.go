//go:build !windows

package model

// dynamicUDPPort is false where the socket tables give a UDP socket's peer:
// a connected one isn't listening, whatever its port.
func dynamicUDPPort(int) bool {
	return false
}
