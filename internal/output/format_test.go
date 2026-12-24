package output

import (
	"math"
	"testing"
)

func TestFormatBytes(t *testing.T) {
	cases := map[uint64]string{
		0:               "0 B",
		512:             "512 B",
		1023:            "1023 B",
		1024:            "1.0 KB",
		1536:            "1.5 KB",
		5376:            "5.2 KB", // 5.25: a tie goes to the even digit
		1048524:         "1023.9 KB",
		1048525:         "1.0 MB",
		1048575:         "1.0 MB",
		1048576:         "1.0 MB",
		1073741823:      "1.0 GB",
		202006528:       "192.6 MB",
		1610612736:      "1.5 GB",
		109951162777600: "100.0 TB",
		1<<50 - 1:       "1.0 PB",
		math.MaxUint64:  "16.0 EB",
	}
	for n, want := range cases {
		if got := FormatBytes(n); got != want {
			t.Errorf("FormatBytes(%d) = %q, want %q", n, got, want)
		}
	}
}
