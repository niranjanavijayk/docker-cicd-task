// Package service holds the business rules.
package service

import (
	"context"
	"errors"
	"math"

	"practice/internal/repository"
)

const MaxPrice = 1_000_000

var ErrInvalid = errors.New("price must be 0 to 1000000 and percent 0 to 100")

// Store is an interface, so tests can use a fake instead of Postgres.
type Store interface {
	Save(context.Context, repository.Calculation) error
	Latest(context.Context) ([]repository.Calculation, error)
}

type Calculator struct{ Store Store }

// Apply returns the discount amount and the final price.
func (s Calculator) Apply(ctx context.Context, price, percent float64) (float64, float64, error) {
	// Written as "not inside the range" so that NaN is rejected too
	if !(price >= 0 && price <= MaxPrice && percent >= 0 && percent <= 100) {
		return 0, 0, ErrInvalid
	}
	discount := math.Round(price*percent) / 100 // rounded to 2 decimals
	final := math.Round((price-discount)*100) / 100
	c := repository.Calculation{Price: price, Percent: percent, Final: final}
	return discount, final, s.Store.Save(ctx, c)
}

func (s Calculator) History(ctx context.Context) ([]repository.Calculation, error) {
	return s.Store.Latest(ctx)
}
