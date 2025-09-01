package get_order

import (
	"net/http"
	"strings"

	log "github.com/sirupsen/logrus"
	"github.com/vadyapan/techschool_test_level0/backend/pkg/render"
)

type statusNotFoundResponse struct {
	Error      string `json:"error"`
	StatusCode int    `json:"statusCode"`
}

var usecase *Usecase

func HTTP_v1(w http.ResponseWriter, r *http.Request) {
	input := Input{
		orderUID: strings.TrimPrefix(r.URL.Path, "/order/"),
	}

	output, err := usecase.GetOrder(r.Context(), input)
	if err != nil {
		log.Warnf("order %s not found", input.orderUID)

		render.JSON(w, statusNotFoundResponse{
			Error:      "Not Found",
			StatusCode: http.StatusNotFound,
		}, http.StatusNotFound)

		return
	}

	render.JSON(w, output, http.StatusOK)
}
