package repository

import (
	"context"
	"data-import-quality/internal/domain"
)

type UserRepository interface {
	Create(context.Context, *domain.User) error
	GetByEmail(context.Context, string) (*domain.User, error)
	Count(context.Context) (int64, error)
}

type JobRepository interface {
	Create(context.Context, *domain.ImportJob) error
	Get(context.Context, int64) (*domain.ImportJob, error)
	List(context.Context) ([]domain.ImportJob, error)
	Update(context.Context, *domain.ImportJob) error
	Delete(context.Context, int64) error
	Stats(context.Context, int64, int, int, int, string) error
}

type RecordRepository interface {
	CreateMany(context.Context, []domain.DataRecord) error
	Get(context.Context, int64) (*domain.DataRecord, error)
	ListByJob(context.Context, int64) ([]domain.DataRecord, error)
	Update(context.Context, *domain.DataRecord) error
	Delete(context.Context, int64) error
	ExistsExternalID(context.Context, int64, string, int64) (bool, error)
}
