//go:build darwin

package proc

import "fmt"

// offPipePeer is pipeinfo.pipe_peerhandle, the handle of a pipe's other end.
const offPipePeer = 168

func pipeEnds(pid int) ([]PipeEnd, error) {
	fds, err := listFDs(pid)
	if err != nil {
		return nil, err
	}
	var out []PipeEnd
	for _, f := range fds {
		if f.fdType != fdTypePipe {
			continue
		}
		buf := make([]byte, sizeofPipeFDInfo)
		if pidFDInfo(pid, f.fd, procPIDFDPipeInfo, buf) != nil {
			continue
		}
		end, peer := le.Uint64(buf[offPipeHandle:]), le.Uint64(buf[offPipePeer:])
		if end == 0 || peer == 0 { // the other end is closed
			continue
		}
		id := fmt.Sprintf("%x-%x", min(end, peer), max(end, peer))
		out = append(out, PipeEnd{f.fd, id, le.Uint32(buf)&openFlagWrite != 0}) // fi_openflags comes first
	}
	return out, nil
}
