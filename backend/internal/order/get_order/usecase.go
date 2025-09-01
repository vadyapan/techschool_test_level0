package get_order

import (
	"context"
	"fmt"

	"github.com/vadyapan/techschool_test_level0/backend/internal/adapter/cache"
	"github.com/vadyapan/techschool_test_level0/backend/internal/adapter/postgres"
	"github.com/vadyapan/techschool_test_level0/backend/internal/domain"
)

type Postgres interface {
	GetOrder(ctx context.Context, orderUID string) (domain.Order, error)
}

type Usecase struct {
	postgres Postgres
	cache    *cache.OrderCache
}

func New(postgres *postgres.Pool, cache *cache.OrderCache) *Usecase {
	uc := &Usecase{
		postgres: postgres,
		cache:    cache,
	}

	usecase = uc

	return uc
}

func (u *Usecase) GetOrder(ctx context.Context, input Input) (Output, error) {
	if order, ok := u.cache.Get(input.orderUID); ok {
		return Output{
			Order: order,
		}, nil
	} else {
		order, err := u.postgres.GetOrder(ctx, input.orderUID)
		if err != nil {
			return Output{}, fmt.Errorf("get order from postgres: %w", err)
		}

		u.cache.Set(order)

		return Output{
			Order: order,
		}, nil
	}
}
