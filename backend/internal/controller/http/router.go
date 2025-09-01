package http

import (
	"net/http"

	"github.com/vadyapan/techschool_test_level0/backend/internal/order/get_order"
)

func Router() http.Handler {
	router := http.NewServeMux()

	router.Handle("/order/", http.HandlerFunc(get_order.HTTP_v1))

	return router
}
