//go:build freebsd

package proc

import "github.com/pranshuparmar/witr/pkg/model"

func tcpSockets() (socks []model.Socket) {
	rows, _ := sockstatRows([]string{"-46", "-P", "tcp"})
	table := map[string]model.Socket{}
	for _, r := range rows {
		addSockstatRow(r, table)
	}
	for _, s := range table {
		socks = append(socks, s)
	}
	return socks
}
