package get_order

import "github.com/vadyapan/techschool_test_level0/backend/internal/domain"

type Output struct {
	domain.Order
}

type Input struct {
	orderUID string
}
