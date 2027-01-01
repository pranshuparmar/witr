//go:build linux

package proc

import (
	"strings"

	"github.com/pranshuparmar/witr/pkg/model"
)

func tcpSockets() (socks []model.Socket) {
	table, _ := readSocketsCached()
	for _, s := range table {
		if strings.HasPrefix(s.Protocol, "TCP") {
			socks = append(socks, s)
		}
	}
	return socks
}
