package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/evcc-io/evcc/core/loadpoint"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestBoostBlockPeriodsHandler(t *testing.T) {
	for _, tc := range []struct {
		name    string
		payload string
		periods []loadpoint.BoostBlockPeriod
		status  int
	}{
		{
			name:    "replace",
			payload: `[{"start":"06:00","end":"09:00","weekdays":[1],"disabled":true}]`,
			periods: []loadpoint.BoostBlockPeriod{{Start: "06:00", End: "09:00", Weekdays: []int{1}, Disabled: true}},
			status:  http.StatusOK,
		},
		{name: "clear", payload: "[]", periods: []loadpoint.BoostBlockPeriod{}, status: http.StatusOK},
		{name: "null", payload: "null", status: http.StatusBadRequest},
		{name: "unknown field", payload: `[{"start":"06:00","end":"09:00","weekday":[1]}]`, status: http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lp := loadpoint.NewMockAPI(gomock.NewController(t))
			if tc.periods != nil {
				lp.EXPECT().SetBoostBlockPeriods(tc.periods).Return(nil)
			}
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tc.payload))
			boostBlockPeriodsHandler(lp)(rec, req)
			assert.Equal(t, tc.status, rec.Code, rec.Body.String())
			if tc.status == http.StatusOK {
				assert.JSONEq(t, tc.payload, rec.Body.String())
			}
		})
	}
}
