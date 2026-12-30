//go:build !linux

package source

import (
	"time"

	"github.com/pranshuparmar/witr/pkg/model"
)

// PrefetchLogins does nothing: only the journal is asked about each login by
// itself.
func PrefetchLogins([]model.Process, func(int) time.Time) {}
