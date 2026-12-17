// Package repository is the only layer that talks to the database.
package repository

import (
	"context"
	"database/sql"
)

type Calculation struct {
	Price   float64 `json:"price"`
	Percent float64 `json:"percent"`
	Final   float64 `json:"final"`
}

type Postgres struct{ DB *sql.DB }

func (p Postgres) Init(ctx context.Context) error {
	_, err := p.DB.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS discounts (
		id SERIAL PRIMARY KEY, price NUMERIC(12,2) NOT NULL,
		percent NUMERIC(5,2) NOT NULL, final NUMERIC(12,2) NOT NULL)`)
	return err
}

// Save uses placeholders ($1) to prevent SQL injection.
func (p Postgres) Save(ctx context.Context, c Calculation) error {
	_, err := p.DB.ExecContext(ctx,
		"INSERT INTO discounts (price, percent, final) VALUES ($1, $2, $3)", c.Price, c.Percent, c.Final)
	return err
}

// Latest returns at most 10 rows, so the response stays small and fast.
func (p Postgres) Latest(ctx context.Context) ([]Calculation, error) {
	rows, err := p.DB.QueryContext(ctx,
		"SELECT price, percent, final FROM discounts ORDER BY id DESC LIMIT 10")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []Calculation{}
	for rows.Next() {
		var c Calculation
		if err := rows.Scan(&c.Price, &c.Percent, &c.Final); err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, rows.Err()
}
