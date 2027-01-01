package proc

import (
	"errors"
	"time"
)

// DiskWait is how long the disk that a file is on has to answer, which one that
// has to spin up first takes seconds for.
const DiskWait = 15 * time.Second

// ErrDiskSilent is why nothing can be told about a file: a network disk that is
// gone doesn't answer, ever.
var ErrDiskSilent = errors.New("its disk didn't answer within " + DiskWait.String())
