//go:build linux

package proc

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/pranshuparmar/witr/pkg/model"
)

// GetSocketStateForPort returns the state PickSocketState reports of the
// TCP sockets on port, or nil when there are none.
func GetSocketStateForPort(port int) *model.SocketInfo {
	// Check both IPv4 and IPv6
	files := []string{"/proc/net/tcp", "/proc/net/tcp6"}

	var states []model.SocketInfo

	for _, file := range files {
		isIPv6 := strings.HasSuffix(file, "tcp6")

		func() {
			f, err := os.Open(file)
			if err != nil {
				return
			}
			defer f.Close()

			scanner := bufio.NewScanner(f)
			scanner.Scan()

			for scanner.Scan() {
				fields := strings.Fields(scanner.Text())
				if len(fields) < 10 {
					continue
				}

				localAddrHex := fields[1]
				localIP, localPort := parseAddr(localAddrHex, isIPv6)

				if localPort != port {
					continue
				}

				remoteAddrHex := fields[2]
				remoteIP, _ := parseAddr(remoteAddrHex, isIPv6)

				stateHex := fields[3]
				stateVal, _ := strconv.ParseInt(stateHex, 16, 0)
				stateStr := mapTCPState(int(stateVal))

				info := model.SocketInfo{
					Port:       port,
					State:      stateStr,
					LocalAddr:  localIP,
					RemoteAddr: remoteIP,
				}

				ExplainSocketState(&info)
				states = append(states, info)
			}
		}()
	}

	if len(states) == 0 {
		return nil
	}

	return PickSocketState(states)
}

// mapTCPState maps Linux kernel TCP states (from include/net/tcp_states.h) to strings
func mapTCPState(state int) string {
	switch state {
	case 1:
		return "ESTABLISHED"
	case 2:
		return "SYN_SENT"
	case 3:
		return "SYN_RECV"
	case 4:
		return "FIN_WAIT_1"
	case 5:
		return "FIN_WAIT_2"
	case 6:
		return "TIME_WAIT"
	case 7:
		return "CLOSE"
	case 8:
		return "CLOSE_WAIT"
	case 9:
		return "LAST_ACK"
	case 10:
		return "LISTEN"
	case 11:
		return "CLOSING"
	default:
		return fmt.Sprintf("UNKNOWN (%02X)", state)
	}
}
