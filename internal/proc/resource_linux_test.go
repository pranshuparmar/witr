package proc

import (
	"testing"

	"github.com/pranshuparmar/witr/pkg/model"
)

// The CPU figure of --verbose is the report's own, as ps shows it, and no ps is
// started for it.
func TestResourceContextCPU(t *testing.T) {
	t.Setenv("PATH", "")
	got := GetResourceContext(model.Process{PID: 1, CPUPercent: 12.3456})
	if got.CPUUsage != 12.3 || got.EnergyImpact != energyImpactLabel(12.3) {
		t.Errorf("CPU %v with impact %q", got.CPUUsage, got.EnergyImpact)
	}
}
