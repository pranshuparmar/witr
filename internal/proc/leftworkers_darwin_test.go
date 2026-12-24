package proc

import (
	"reflect"
	"testing"
)

func TestAddListeners(t *testing.T) {
	sockets := make(map[string][]int)
	addListeners(sockets, "-iTCP", "p11\nf3\nd0x1a\nn127.0.0.1:8080\nf4\nd0x1b\nn*:8081\np12\nf3\nd0x1a\nn127.0.0.1:8080\np13\nf3\nd0x1c\nn127.0.0.1:8080\n")
	addListeners(sockets, "-iUDP", "p11\nf5\nd0x2a\nn10.0.0.1:53->10.0.0.2:53\nf6\nn*:5353\np12\nf6\nd0x1a\nn*:5353\n")
	want := map[string][]int{"-iTCP 0x1a": {11, 12}, "-iTCP 0x1b": {11}, "-iTCP 0x1c": {13}, "-iUDP 0x1a": {12}}
	if !reflect.DeepEqual(sockets, want) {
		t.Errorf("sockets = %v, want %v", sockets, want)
	}
}
