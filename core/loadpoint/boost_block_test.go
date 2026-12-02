package loadpoint

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBoostBlockedAt(t *testing.T) {
	periods := []BoostBlockPeriod{
		{Start: "06:00", End: "09:00", Weekdays: []int{1}},
		{Start: "08:00", End: "10:00", Weekdays: []int{1}},
		{Start: "22:00", End: "01:00", Weekdays: []int{6}},
		{Start: "11:00", End: "12:00", Disabled: true},
		{Start: "18:00", End: "19:00"},
	}
	for _, tc := range []struct {
		at      string
		blocked bool
	}{
		{"2026-11-30 05:59:59", false}, // Monday
		{"2026-11-30 06:00:00", true},
		{"2026-11-30 08:15:00", true},
		{"2026-11-30 09:00:00", true},
		{"2026-11-30 10:00:00", false},
		{"2026-11-30 11:30:00", false},
		{"2026-12-01 06:30:00", false},
		{"2026-12-01 18:30:00", true},
		{"2026-12-05 21:59:59", false}, // Saturday
		{"2026-12-05 22:00:00", true},
		{"2026-12-06 00:59:59", true},
		{"2026-12-06 01:00:00", false},
		{"2026-12-06 22:30:00", false},
	} {
		t.Run(tc.at, func(t *testing.T) {
			at, err := time.Parse(time.DateTime, tc.at)
			require.NoError(t, err)
			assert.Equal(t, tc.blocked, BoostBlockedAt(periods, at))
			assert.False(t, BoostBlockedAt(nil, at))
		})
	}
}

func TestBoostBlockedAtDaylightSaving(t *testing.T) {
	loc, err := time.LoadLocation("Europe/Berlin")
	require.NoError(t, err)
	periods := []BoostBlockPeriod{{Start: "02:15", End: "03:15", Weekdays: []int{0}}}

	for _, tc := range []struct {
		utc     string
		blocked bool
	}{
		{"2026-03-29 00:59:00", false}, // 01:59 CET
		{"2026-03-29 01:00:00", true},  // 03:00 CEST (02:15 was skipped)
		{"2026-03-29 01:15:00", false}, // 03:15 CEST
		{"2026-10-25 00:15:00", true},  // 02:15 CEST
		{"2026-10-25 01:00:00", false}, // 02:00 CET (clock went back)
		{"2026-10-25 01:15:00", true},  // 02:15 CET
		{"2026-10-25 02:15:00", false}, // 03:15 CET
	} {
		t.Run(tc.utc, func(t *testing.T) {
			at, err := time.Parse(time.DateTime, tc.utc)
			require.NoError(t, err)
			assert.Equal(t, tc.blocked, BoostBlockedAt(periods, at.In(loc)))
		})
	}

	skipped := []BoostBlockPeriod{{Start: "02:15", End: "02:45"}}
	assert.False(t, BoostBlockedAt(skipped, time.Date(2026, 3, 29, 1, 0, 0, 0, time.UTC).In(loc)))
}

func TestValidateBoostBlockPeriods(t *testing.T) {
	for _, period := range []BoostBlockPeriod{
		{Start: "24:00", End: "07:00"},
		{Start: "6:00", End: "07:00"},
		{Start: "06:00", End: ""},
		{Start: "06:00", End: "06:00"},
		{Start: "06:00", End: "07:00", Weekdays: []int{}},
		{Start: "06:00", End: "07:00", Weekdays: []int{-1}},
		{Start: "06:00", End: "07:00", Weekdays: []int{7}},
		{Start: "06:00", End: "07:00", Weekdays: []int{1, 1}},
		{Start: "invalid", End: "07:00", Disabled: true},
	} {
		assert.ErrorContains(t, ValidateBoostBlockPeriods([]BoostBlockPeriod{period}), "period 1", "%+v", period)
	}
	require.NoError(t, ValidateBoostBlockPeriods([]BoostBlockPeriod{
		{Start: "22:00", End: "00:00", Weekdays: []int{5, 6}},
		{Start: "10:00", End: "12:00", Disabled: true},
	}))
}
