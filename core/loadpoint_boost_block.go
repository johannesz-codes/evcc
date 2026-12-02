package core

import (
	"errors"
	"fmt"
	"slices"

	"github.com/evcc-io/evcc/api"
	"github.com/evcc-io/evcc/core/keys"
	"github.com/evcc-io/evcc/core/loadpoint"
)

func cloneBoostBlockPeriods(periods []loadpoint.BoostBlockPeriod) []loadpoint.BoostBlockPeriod {
	res := make([]loadpoint.BoostBlockPeriod, len(periods))
	for i, period := range periods {
		res[i] = period
		res[i].Weekdays = slices.Clone(period.Weekdays)
	}
	return res
}

func (lp *Loadpoint) validateBoostBlockPeriods(periods []loadpoint.BoostBlockPeriod) error {
	if len(periods) > 0 && !lp.chargerHasFeature(api.Heating) {
		return errors.New("boost block periods require a heating loadpoint")
	}
	return loadpoint.ValidateBoostBlockPeriods(periods)
}

// GetBoostBlockPeriods returns the configured automatic heating boost block periods.
func (lp *Loadpoint) GetBoostBlockPeriods() []loadpoint.BoostBlockPeriod {
	lp.RLock()
	defer lp.RUnlock()
	return cloneBoostBlockPeriods(lp.boostBlockPeriods)
}

// SetBoostBlockPeriods replaces the automatic heating boost block periods.
func (lp *Loadpoint) SetBoostBlockPeriods(periods []loadpoint.BoostBlockPeriod) error {
	if err := lp.validateBoostBlockPeriods(periods); err != nil {
		return err
	}
	if !lp.chargerHasFeature(api.Heating) {
		return nil
	}

	lp.Lock()
	defer lp.Unlock()

	periods = cloneBoostBlockPeriods(periods)
	if err := lp.settings.SetJson(keys.BoostBlockPeriods, periods); err != nil {
		return fmt.Errorf("save boost block periods: %w", err)
	}
	lp.boostBlockPeriods = periods
	lp.publish(keys.BoostBlockPeriods, periods)
	lp.requestUpdate()

	return nil
}

func (lp *Loadpoint) automaticBoostBlocked(mode api.ChargeMode) bool {
	if mode == api.ModeNow {
		return false
	}

	lp.RLock()
	defer lp.RUnlock()

	return len(lp.boostBlockPeriods) > 0 && lp.chargerHasFeature(api.Heating) &&
		loadpoint.BoostBlockedAt(lp.boostBlockPeriods, lp.clock.Now().Local())
}

// enableCharger tracks requests separately from the reported device state.
func (lp *Loadpoint) enableCharger(enabled bool) error {
	// A charger may apply the boost before a subsequent write fails.
	if enabled && lp.chargerHasFeature(api.Heating) {
		lp.heatingBoostRequested = true
	}
	if err := lp.charger.Enable(enabled); err != nil {
		return err
	}
	if !enabled {
		lp.heatingBoostRequested = false
	}
	return nil
}
