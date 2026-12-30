package model

// ResourceContext holds resource usage context for a process
type ResourceContext struct {
	// Energy impact level, from CPUUsage: "Very Low", "Low", "Medium", "High"
	// or "Very High". Linux only; empty elsewhere and when it uses no CPU
	EnergyImpact string

	// Whether the process holds off some kind of sleep (Linux and macOS; always
	// false elsewhere)
	PreventsSleep bool

	// What it holds off, as the Energy line reads after "Preventing": "idle
	// sleep", "display and idle sleep", "system sleep", "system sleep on AC
	// power"
	SleepHeld string `json:"-"`

	// Thermal state: macOS's thermal pressure; on Linux the first thermal
	// zone's reading, "thermal_zone0 (acpitz): 48 °C"
	ThermalState string

	// Whether the process is suspended (Linux)
	AppNapped bool

	// CPU usage percentage, where 100 is one core in full use
	CPUUsage float64

	// Private memory in bytes: Windows' private usage; left out where the
	// system doesn't give it (Linux, macOS, FreeBSD)
	MemoryUsage uint64 `json:",omitempty"`
}
