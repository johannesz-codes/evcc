package loadpoint

import (
	"fmt"
	"slices"
	"time"
)

const wallTimeLayout = "15:04"

// BoostBlockPeriod is a recurring restriction on automatic heating boost requests.
type BoostBlockPeriod struct {
	Start    string `json:"start"`
	End      string `json:"end"`
	Weekdays []int  `json:"weekdays,omitempty"` // 0-6 (Sunday-Saturday), nil means every day
	Disabled bool   `json:"disabled,omitempty"`
}

// ValidateBoostBlockPeriods validates the times and weekdays of each period.
func ValidateBoostBlockPeriods(periods []BoostBlockPeriod) error {
	for i, period := range periods {
		if err := period.validate(); err != nil {
			return fmt.Errorf("boost block period %d: %w", i+1, err)
		}
	}
	return nil
}

func (p BoostBlockPeriod) validate() error {
	for _, value := range []string{p.Start, p.End} {
		if parsed, err := time.Parse(wallTimeLayout, value); err != nil || parsed.Format(wallTimeLayout) != value {
			return fmt.Errorf("invalid time %q, expected HH:MM", value)
		}
	}
	if p.Start == p.End {
		return fmt.Errorf("start and end must differ")
	}

	if p.Weekdays != nil && len(p.Weekdays) == 0 {
		return fmt.Errorf("select at least one weekday")
	}

	var seen [7]bool
	for _, day := range p.Weekdays {
		if day < 0 || day >= len(seen) {
			return fmt.Errorf("weekday out of range: %d", day)
		}
		if seen[day] {
			return fmt.Errorf("duplicate weekday: %d", day)
		}
		seen[day] = true
	}

	return nil
}

// BoostBlockedAt reports whether an enabled period contains the given local wall time.
func BoostBlockedAt(periods []BoostBlockPeriod, at time.Time) bool {
	if len(periods) == 0 {
		return false
	}

	today, now := at.Weekday(), at.Format(wallTimeLayout)
	for _, period := range periods {
		if period.Disabled {
			continue
		}

		day := today
		if period.Start < period.End {
			if now < period.Start || now >= period.End {
				continue
			}
		} else if now < period.End {
			day = (today + 6) % 7
		} else if now < period.Start {
			continue
		}

		if period.Weekdays == nil || slices.Contains(period.Weekdays, int(day)) {
			return true
		}
	}

	return false
}
