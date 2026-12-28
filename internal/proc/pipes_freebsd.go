//go:build freebsd

package proc

import "fmt"

// kfPipePeerOff is kf_un.kf_pipe.kf_pipe_peer, the address of a pipe's other
// end.
const kfPipePeerOff = 312

const kfVTypeFIFO = 7 // KF_VTYPE_VFIFO (sys/user.h)

// pipeEnds tells the ends of a pipe apart by their place in the kernel's
// struct pipepair, where the one that is read comes first: both descriptors
// are open for reading and writing. A named pipe counts too, as bash and zsh
// use one for <(command) where /dev/fd isn't mounted, which is the default.
func pipeEnds(pid int) ([]PipeEnd, error) {
	buf, err := readFiledesc(pid)
	if err != nil {
		return nil, err
	}
	var out []PipeEnd
	for _, r := range fileRecords(buf) {
		if r.vtype == kfVTypeFIFO && r.fd >= 0 && r.typ != kfTypePipe {
			out = append(out, PipeEnd{r.fd, fmt.Sprintf("%x:%x", r.dev, r.ino), r.write})
			continue
		}
		if r.pipe == 0 || r.pipePeer == 0 {
			continue
		}
		id := fmt.Sprintf("%x-%x", min(r.pipe, r.pipePeer), max(r.pipe, r.pipePeer))
		out = append(out, PipeEnd{r.fd, id, r.pipe > r.pipePeer})
	}
	return out, nil
}
