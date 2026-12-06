package proc

// FDLimitKnown says whether ReadExtendedInfo's descriptor limit is the
// process's own. macOS doesn't let one process read another's open-file
// limit, and launchctl's maxfiles is only the default launchd gives the
// processes it starts, so on macOS witr reports none.
const FDLimitKnown = false
