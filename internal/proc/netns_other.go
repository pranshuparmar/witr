//go:build !linux

package proc

import "github.com/pranshuparmar/witr/pkg/model"

// ListOwnNetworkPorts is empty: only Linux reads other networks apart.
// FreeBSD's ListOpenPorts has the sockets of jails with their own.
func ListOwnNetworkPorts() []model.OpenPort { return nil }
