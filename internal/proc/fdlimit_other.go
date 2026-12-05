//go:build !darwin

package proc

// FDLimitKnown says whether ReadExtendedInfo's descriptor limit is the
// process's own.
const FDLimitKnown = true
