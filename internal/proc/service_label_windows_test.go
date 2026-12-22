//go:build windows

package proc

import "testing"

// A shared host runs every service it lists, DcomLaunch's included.
func TestServiceLabel(t *testing.T) {
	tests := []struct {
		names []string
		want  string
	}{
		{[]string{"Dnscache"}, "Dnscache"},
		{[]string{"PlugPlay", "DcomLaunch", "BrokerInfrastructure", "Power", "SystemEventsBroker"}, "BrokerInfrastructure, DcomLaunch, PlugPlay, Power, SystemEventsBroker"},
		{[]string{"RpcSs", "RpcEptMapper"}, "RpcEptMapper, RpcSs"},
	}
	for _, tt := range tests {
		if got := serviceLabel(tt.names); got != tt.want {
			t.Errorf("serviceLabel(%v) = %q, want %q", tt.names, got, tt.want)
		}
	}
}
