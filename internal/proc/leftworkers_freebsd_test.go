package proc

import (
	"slices"
	"testing"
)

func TestSharingListener(t *testing.T) {
	rows := []SockstatRow{
		{PID: 11, Proto: "tcp4", Local: "*:80", Foreign: "*:*", ID: "501"},
		{PID: 12, Proto: "tcp4", Local: "*:80", Foreign: "*:*", ID: "501"},
		{PID: 12, Proto: "tcp4", Local: "*:80", Foreign: "*:*", ID: "501"},
		{PID: 13, Proto: "tcp4", Local: "*:80", Foreign: "*:*", ID: "502"}, // SO_REUSEPORT
		{PID: 14, Proto: "udp4", Local: "*:80", Foreign: "*:*", ID: "501"},
		{PID: 15, Proto: "tcp4", Local: "*:80", Foreign: "*:*", ID: "501"}, // not asked about
		{PID: 11, Proto: "tcp4", Local: "*:81", Foreign: "*:*"},
		{PID: 13, Proto: "tcp4", Local: "*:81", Foreign: "*:*"},
		{PID: 11, Proto: "udp4", Local: "10.0.0.1:53", Foreign: "10.0.0.2:53", ID: "600"},
		{PID: 13, Proto: "udp4", Local: "10.0.0.1:53", Foreign: "10.0.0.2:53", ID: "600"},
	}
	if got := sharingListener(rows, 11, []int{12, 13, 14}); !slices.Equal(got, []int{12}) {
		t.Errorf("sharingListener = %v, want only 12, which holds the same socket", got)
	}
}
