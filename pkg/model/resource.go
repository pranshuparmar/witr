package model

// ResourceContext holds resource usage context for a process
type ResourceContext struct {
	// Energy impact level: "", "Low", "Medium", "High"
	EnergyImpact string

	// Whether the process holds off some kind of sleep (SleepHeld says which)
	PreventsSleep bool

	// What it holds off, as the Energy line reads after "Preventing": "idle
	// sleep", "display and idle sleep", "system sleep", "system sleep on AC
	// power"
	SleepHeld string `json:"-"`

	// Thermal state: macOS's thermal pressure; on Linux the first thermal
	// zone's reading, "thermal_zone0 (acpitz): 48 °C"
	ThermalState string

	// CPU scheduling priority if throttled
	AppNapped bool

	// CPU usage percentage (0-100)
	CPUUsage float64

	// Private memory in bytes, shown as Private: Windows' private usage; unset
	// where the system doesn't give it (Linux, macOS, FreeBSD)
	MemoryUsage uint64 `json:",omitempty"`
}
