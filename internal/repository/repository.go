package repository

import (
	"context"

	"github.com/charliemcelfresh/canonical-go/internal/db"
)

type repository struct {
	DB *db.DB
}

func New(db *db.DB) *repository {
	return &repository{DB: db}
}

func (r *repository) Ping(ctx context.Context) error {
	return r.DB.Pool.Ping(ctx)
}

func (r *repository) Close() {
	r.DB.Pool.Close()
}
