package service

import (
	"context"
	"data-import-quality/internal/domain"
	"data-import-quality/internal/dto"
	"data-import-quality/internal/repository"
	"errors"
	"testing"
)

type jobsFake struct {
	m map[int64]*domain.ImportJob
	n int64
}

func newJobs() *jobsFake { return &jobsFake{map[int64]*domain.ImportJob{}, 1} }
func (f *jobsFake) Create(_ context.Context, j *domain.ImportJob) error {
	j.ID = f.n
	f.n++
	j.Status = "pending"
	f.m[j.ID] = j
	return nil
}
func (f *jobsFake) Get(_ context.Context, id int64) (*domain.ImportJob, error) {
	j, ok := f.m[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	x := *j
	return &x, nil
}
func (f *jobsFake) List(context.Context) ([]domain.ImportJob, error) {
	a := []domain.ImportJob{}
	for _, j := range f.m {
		a = append(a, *j)
	}
	return a, nil
}
func (f *jobsFake) Update(_ context.Context, j *domain.ImportJob) error {
	if _, ok := f.m[j.ID]; !ok {
		return repository.ErrNotFound
	}
	f.m[j.ID] = j
	return nil
}
func (f *jobsFake) Delete(_ context.Context, id int64) error {
	if _, ok := f.m[id]; !ok {
		return repository.ErrNotFound
	}
	delete(f.m, id)
	return nil
}
func (f *jobsFake) Stats(_ context.Context, id int64, t, v, i int, s string) error {
	j, ok := f.m[id]
	if !ok {
		return repository.ErrNotFound
	}
	j.TotalRecords = t
	j.ValidRecords = v
	j.InvalidRecords = i
	j.Status = s
	return nil
}

type recordsFake struct {
	m map[int64]domain.DataRecord
	n int64
}

func newRecords() *recordsFake { return &recordsFake{map[int64]domain.DataRecord{}, 1} }
func (f *recordsFake) CreateMany(_ context.Context, a []domain.DataRecord) error {
	for _, d := range a {
		d.ID = f.n
		f.n++
		f.m[d.ID] = d
	}
	return nil
}
func (f *recordsFake) Get(_ context.Context, id int64) (*domain.DataRecord, error) {
	d, ok := f.m[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return &d, nil
}
func (f *recordsFake) ListByJob(_ context.Context, id int64) ([]domain.DataRecord, error) {
	a := []domain.DataRecord{}
	for _, d := range f.m {
		if d.ImportJobID == id {
			a = append(a, d)
		}
	}
	return a, nil
}
func (f *recordsFake) Update(_ context.Context, d *domain.DataRecord) error {
	if _, ok := f.m[d.ID]; !ok {
		return repository.ErrNotFound
	}
	f.m[d.ID] = *d
	return nil
}
func (f *recordsFake) Delete(_ context.Context, id int64) error {
	if _, ok := f.m[id]; !ok {
		return repository.ErrNotFound
	}
	delete(f.m, id)
	return nil
}
func (f *recordsFake) ExistsExternalID(_ context.Context, j int64, k string, x int64) (bool, error) {
	for id, d := range f.m {
		if id != x && d.ImportJobID == j && d.ExternalID == k {
			return true, nil
		}
	}
	return false, nil
}
func TestImportValidatesAndCounts(t *testing.T) {
	j, r := newJobs(), newRecords()
	s := New(j, r)
	out, e := s.Import(context.Background(), dto.BulkImport{FileName: "test.csv", Records: []dto.RecordInput{{ExternalID: "1", CustomerName: "A", Email: "a@example.com", Amount: 5}, {ExternalID: "2", CustomerName: "", Email: "bad", Amount: -1}}})
	if e != nil {
		t.Fatal(e)
	}
	if out.Job.TotalRecords != 2 || out.Job.ValidRecords != 1 || out.Job.InvalidRecords != 1 {
		t.Fatalf("unexpected counts: %+v", out.Job)
	}
}
func TestEmptyFileNameRejected(t *testing.T) {
	s := New(newJobs(), newRecords())
	_, e := s.CreateJob(context.Background(), " ")
	if !errors.Is(e, ErrValidation) {
		t.Fatalf("expected validation error, got %v", e)
	}
}
func TestSummaryPercent(t *testing.T) {
	j := newJobs()
	s := New(j, newRecords())
	job, _ := s.CreateJob(context.Background(), "a.csv")
	_ = j.Stats(context.Background(), job.ID, 4, 3, 1, "completed")
	v, e := s.Summary(context.Background(), job.ID)
	if e != nil {
		t.Fatal(e)
	}
	if v.QualityPercent != 75 {
		t.Fatalf("want 75, got %v", v.QualityPercent)
	}
}
