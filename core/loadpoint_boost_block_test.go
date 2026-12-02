package core

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/benbjohnson/clock"
	"github.com/evcc-io/evcc/api"
	"github.com/evcc-io/evcc/core/loadpoint"
	"github.com/evcc-io/evcc/core/planner"
	"github.com/evcc-io/evcc/core/settings"
	"github.com/evcc-io/evcc/core/types"
	"github.com/evcc-io/evcc/util"
	"github.com/evcc-io/evcc/util/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type boostBlockTestCharger struct {
	features  []api.Feature
	boosting  bool
	failStop  bool
	requests  []bool
	setpoints []int64
}

func (c *boostBlockTestCharger) Features() []api.Feature { return c.features }
func (c *boostBlockTestCharger) Enabled() (bool, error)  { return c.boosting, nil }
func (c *boostBlockTestCharger) Soc() (float64, error)   { return 40, nil }

func (c *boostBlockTestCharger) Status() (api.ChargeStatus, error) {
	if c.boosting {
		return api.StatusC, nil
	}
	return api.StatusB, nil
}

func (c *boostBlockTestCharger) Enable(enabled bool) error {
	c.requests = append(c.requests, enabled)
	if !enabled && c.failStop {
		return errors.New("normal mode temporarily unavailable")
	}
	c.boosting = enabled
	return nil
}

func (c *boostBlockTestCharger) MaxCurrent(current int64) error {
	c.setpoints = append(c.setpoints, current)
	return nil
}

func newBoostBlockTestLoadpoint(c *boostBlockTestCharger, start time.Time) (*Loadpoint, *clock.Mock) {
	lp := NewLoadpoint(util.NewLogger("heating"), settings.NewMemorySettings())
	lp.charger = c
	lp.configureChargerType(c)
	lp.phases, lp.phasesConfigured = 1, 1
	lp.mode = api.ModeSmart
	clk := clock.NewMock()
	clk.Set(start)
	lp.clock = clk
	return lp, clk
}

func TestAutomaticHeatingBoostBlock(t *testing.T) {
	now := time.Date(2026, 11, 30, 5, 59, 0, 0, time.Local)
	for _, tc := range []struct {
		name      string
		minTemp   int
		sitePower float64
		cheap     bool
		always    api.AlwaysCharge
	}{
		{name: "minimum temperature", minTemp: 50},
		{name: "surplus", sitePower: -5000},
		{name: "smart cost", cheap: true},
		{name: "always heat", always: api.AlwaysChargeOn},
	} {
		t.Run(tc.name, func(t *testing.T) {
			charger := &boostBlockTestCharger{features: []api.Feature{api.Heating, api.Continuous, api.IntegratedDevice}}
			lp, clk := newBoostBlockTestLoadpoint(charger, now)
			lp.Enable.Delay = 0
			lp.minSoc = tc.minTemp
			if tc.always != "" {
				lp.alwaysCharge = tc.always
			}
			lp.Prepare(&mockSite{automatic: true}, nil, nil, nil)
			require.NoError(t, lp.SetBoostBlockPeriods([]loadpoint.BoostBlockPeriod{{Start: "06:00", End: "09:00"}}))

			var rates api.Rates
			if tc.cheap {
				lp.smartCostLimit = new(0.30)
				rates = api.Rates{{Start: time.Now().Add(-time.Hour), End: time.Now().Add(time.Hour), Value: 0.10}}
			}

			// Heating loadpoints have no actionable optimizer suggestion in the current model.
			lp.setSuggestion(&types.Suggestion{Action: actionCharge, Charge: 3700, Grid: 3700})
			assert.Nil(t, lp.activeSuggestion())

			update := func() {
				lp.Update(tc.sitePower, 0, rates, nil, false, false, 0, nil, nil, nil)
			}
			update()
			require.Equal(t, []bool{true}, charger.requests)

			clk.Add(time.Minute)
			charger.failStop = true
			update()
			require.Equal(t, []bool{true, false}, charger.requests)
			assert.True(t, charger.boosting)

			charger.failStop = false
			charger.setpoints = nil
			update()
			update()
			require.Equal(t, []bool{true, false, false}, charger.requests)
			assert.False(t, charger.boosting)
			assert.Empty(t, charger.setpoints)

			lp.SetMode(api.ModeNow)
			update()
			require.Equal(t, []bool{true, false, false, true}, charger.requests)

			lp.SetMode(api.ModeSmart)
			update()
			require.Equal(t, []bool{true, false, false, true, false}, charger.requests)

			clk.Add(3 * time.Hour)
			update()
			assert.Equal(t, []bool{true, false, false, true, false, true}, charger.requests)
		})
	}
}

func TestHeatingBoostBlockSuppressesPlan(t *testing.T) {
	now := time.Now().Truncate(time.Second)
	charger := &boostBlockTestCharger{features: []api.Feature{api.Heating, api.Continuous, api.IntegratedDevice}}
	lp, _ := newBoostBlockTestLoadpoint(charger, now)
	lp.Prepare(&mockSite{}, nil, nil, nil)
	lp.planner = planner.New(lp.log, nil)
	require.NoError(t, lp.SetPlanEnergy(now.Add(15*time.Minute), 5))

	update := func() {
		lp.Update(0, 0, nil, nil, false, false, 0, nil, nil, nil)
	}
	update()
	require.Equal(t, []bool{true}, charger.requests)

	require.NoError(t, lp.SetBoostBlockPeriods([]loadpoint.BoostBlockPeriod{
		{Start: "00:00", End: "12:00"},
		{Start: "12:00", End: "00:00"},
	}))
	update()
	require.Equal(t, []bool{true, false}, charger.requests)

	require.NoError(t, lp.SetBoostBlockPeriods(nil))
	update()
	assert.Equal(t, []bool{true, false, true}, charger.requests)
}

func TestHeatingBoostBlockLeavesAutonomousOperation(t *testing.T) {
	now := time.Date(2026, 11, 30, 7, 0, 0, 0, time.Local)
	charger := &boostBlockTestCharger{
		features: []api.Feature{api.Heating, api.Continuous, api.IntegratedDevice},
		boosting: true,
	}
	lp, _ := newBoostBlockTestLoadpoint(charger, now)
	lp.minSoc = 50
	require.NoError(t, lp.SetBoostBlockPeriods([]loadpoint.BoostBlockPeriod{{Start: "06:00", End: "09:00"}}))
	lp.Prepare(&mockSite{}, nil, nil, nil)
	lp.Update(-5000, 0, nil, nil, false, false, 0, nil, nil, nil)
	assert.Empty(t, charger.requests)
	assert.Empty(t, charger.setpoints)
	assert.True(t, charger.boosting)
}

func TestBoostBlockDoesNotAffectOtherLoadpoints(t *testing.T) {
	now := time.Date(2026, 11, 30, 7, 0, 0, 0, time.Local)
	for _, features := range [][]api.Feature{nil, {api.Heating, api.Continuous, api.IntegratedDevice}} {
		charger := &boostBlockTestCharger{features: features}
		lp, _ := newBoostBlockTestLoadpoint(charger, now)
		lp.mode = api.ModeNow
		if features == nil {
			require.ErrorContains(t, lp.SetBoostBlockPeriods([]loadpoint.BoostBlockPeriod{{Start: "06:00", End: "09:00"}}), "heating loadpoint")
		}
		lp.Prepare(&mockSite{}, nil, nil, nil)
		lp.Update(0, 0, nil, nil, false, false, 0, nil, nil, nil)
		assert.Equal(t, []bool{true}, charger.requests)
	}
}

func TestBoostBlockConfigAndPersistence(t *testing.T) {
	charger := &boostBlockTestCharger{features: []api.Feature{api.Heating, api.Continuous, api.IntegratedDevice}}
	const name = "boost-block-test-heater"
	require.NoError(t, config.Chargers().Add(config.NewStaticDevice[api.Charger](config.Named{Name: name}, charger)))
	t.Cleanup(func() { _ = config.Chargers().Delete(name) })

	payload := map[string]any{
		"charger": name,
		"mode":    "smart",
		"boostBlockPeriods": []map[string]any{
			{"start": "06:00", "end": "09:00"},
			{"start": "22:00", "end": "01:00", "weekdays": []int{1, 2}, "disabled": true},
		},
	}
	store := newBlobSettings()
	create := func() *Loadpoint {
		t.Helper()
		lp, err := NewLoadpointFromConfig(util.NewLogger("heating"), store, nil, payload)
		require.NoError(t, err)
		lp.Prepare(&mockSite{}, nil, nil, nil)
		return lp
	}

	lp := create()
	require.Equal(t, []loadpoint.BoostBlockPeriod{
		{Start: "06:00", End: "09:00"},
		{Start: "22:00", End: "01:00", Weekdays: []int{1, 2}, Disabled: true},
	}, lp.GetBoostBlockPeriods())

	edited := []loadpoint.BoostBlockPeriod{{Start: "07:00", End: "08:00", Weekdays: []int{1}}}
	require.NoError(t, lp.SetBoostBlockPeriods(edited))
	require.Error(t, lp.SetBoostBlockPeriods([]loadpoint.BoostBlockPeriod{{Start: "09:00", End: "09:00"}}))
	assert.Equal(t, edited, create().GetBoostBlockPeriods())
	data, err := json.Marshal(store.blob)
	require.NoError(t, err)
	var stored map[string]any
	require.NoError(t, json.Unmarshal(data, &stored))
	dynamic, static, err := loadpoint.SplitConfig(stored)
	require.NoError(t, err)
	assert.Empty(t, static)
	assert.Equal(t, edited, dynamic.BoostBlockPeriods)

	require.NoError(t, lp.SetBoostBlockPeriods(nil))
	assert.Empty(t, create().GetBoostBlockPeriods())

	payload["boostBlockPeriods"] = []map[string]any{{"start": "invalid", "end": "09:00"}}
	_, err = NewLoadpointFromConfig(util.NewLogger("heating"), store, nil, payload)
	assert.ErrorContains(t, err, "expected HH:MM")
}
