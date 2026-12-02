package server

import (
	"errors"
	"net/http"

	"github.com/evcc-io/evcc/core/loadpoint"
)

func boostBlockPeriodsHandler(lp loadpoint.API) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var periods []loadpoint.BoostBlockPeriod
		if err := jsonDecoder(r.Body).Decode(&periods); err != nil {
			jsonError(w, http.StatusBadRequest, err)
			return
		}
		if periods == nil {
			jsonError(w, http.StatusBadRequest, errors.New("expected an array of boost block periods"))
			return
		}
		if err := lp.SetBoostBlockPeriods(periods); err != nil {
			jsonError(w, errorStatus(err), err)
			return
		}
		jsonWrite(w, periods)
	}
}
