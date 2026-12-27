package livegame

import (
	"encoding/csv"
	"errors"
	"io"
	"slices"
	"strconv"
	"strings"
)

// ReadScalingModel is an offline, bounded import. Use the actual metadata
// attached to each observation, never the requested page or query defaults.
// No supplied text or replay identifier is echoed in errors.
func ReadScalingModel(src io.Reader, expected ScalingScope, minimum int, scale RiftScale) (*ScalingModel, error) {
	const header = "basis,patch,region,tier,queue,version,midAt,lateAt,match,champion,role,phase,strength"
	invalid := errors.New("invalid scaling cohort")
	if src == nil {
		return nil, invalid
	}
	input := &io.LimitedReader{R: src, N: (16 << 20) + 1}
	reader := csv.NewReader(input)
	fields, err := reader.Read()
	if err != nil || !slices.Equal(fields, strings.Split(header, ",")) {
		return nil, invalid
	}
	rows := make([]ScalingLabel, 0, 256)
	for {
		rec, err := reader.Read()
		if input.N == 0 {
			return nil, invalid
		}
		if err == io.EOF {
			break
		}
		if err != nil || len(rows) >= 100000 || rec[0] != PhaseStrength || rec[1] != expected.Patch ||
			rec[2] != expected.Region || rec[3] != expected.Tier || rec[4] != strconv.Itoa(expected.Queue) ||
			rec[5] != strconv.Itoa(expected.Version) || rec[6] != strconv.Itoa(expected.MidAt) || rec[7] != strconv.Itoa(expected.LateAt) {
			return nil, invalid
		}
		if len(rec[8]) < 2 || len(rec[8]) > 7 || rec[8][0] != 'g' {
			return nil, invalid
		}
		match, e1 := strconv.ParseUint(rec[8][1:], 10, 32)
		hero, e2 := strconv.Atoi(rec[9])
		phase, e3 := strconv.Atoi(rec[11])
		strength, e4 := strconv.Atoi(rec[12])
		if e1 != nil || e2 != nil || e3 != nil || e4 != nil {
			return nil, invalid
		}
		rows = append(rows, ScalingLabel{
			Scope: expected, Basis: rec[0], Match: match, Champion: hero, Role: rec[10], Phase: phase,
			Strength: Contrast{Known: true, Value: strength},
		})
	}
	return NewScalingModel(expected, minimum, scale, rows)
}
