package service

import (
	"context"
	"data-import-quality/internal/domain"
	"data-import-quality/internal/dto"
	"data-import-quality/internal/repository"
	"errors"
	"fmt"
	"net/mail"
	"strings"
)

var ErrValidation = errors.New("validation failed")

type Service struct {
	jobs    repository.JobRepository
	records repository.RecordRepository
}

func New(j repository.JobRepository, r repository.RecordRepository) *Service { return &Service{j, r} }
func validate(x dto.RecordInput) []string {
	e := []string{}
	if strings.TrimSpace(x.ExternalID) == "" {
		e = append(e, "external_id is required")
	}
	if strings.TrimSpace(x.CustomerName) == "" {
		e = append(e, "customer_name is required")
	}
	if _, err := mail.ParseAddress(strings.TrimSpace(x.Email)); err != nil {
		e = append(e, "email is invalid")
	}
	if x.Amount <= 0 {
		e = append(e, "amount must be greater than zero")
	}
	return e
}
func (s *Service) CreateJob(c context.Context, name string) (*domain.ImportJob, error) {
	if strings.TrimSpace(name) == "" {
		return nil, fmt.Errorf("%w: file_name is required", ErrValidation)
	}
	j := &domain.ImportJob{FileName: strings.TrimSpace(name)}
	e := s.jobs.Create(c, j)
	return j, e
}
func (s *Service) GetJob(c context.Context, id int64) (*domain.ImportJob, error) {
	return s.jobs.Get(c, id)
}
func (s *Service) ListJobs(c context.Context) ([]domain.ImportJob, error) { return s.jobs.List(c) }
func (s *Service) UpdateJob(c context.Context, id int64, name, status string) error {
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("%w: file_name is required", ErrValidation)
	}
	ok := map[string]bool{"pending": true, "processing": true, "completed": true, "failed": true}
	if !ok[status] {
		return fmt.Errorf("%w: invalid status", ErrValidation)
	}
	j, e := s.jobs.Get(c, id)
	if e != nil {
		return e
	}
	j.FileName = name
	j.Status = status
	return s.jobs.Update(c, j)
}
func (s *Service) DeleteJob(c context.Context, id int64) error { return s.jobs.Delete(c, id) }
func (s *Service) Import(c context.Context, in dto.BulkImport) (*dto.ImportResult, error) {
	if strings.TrimSpace(in.FileName) == "" || len(in.Records) == 0 {
		return nil, fmt.Errorf("%w: file_name and non-empty records are required", ErrValidation)
	}
	if len(in.Records) > 1000 {
		return nil, fmt.Errorf("%w: maximum 1000 records", ErrValidation)
	}
	j, e := s.CreateJob(c, in.FileName)
	if e != nil {
		return nil, e
	}
	ds := make([]domain.DataRecord, 0, len(in.Records))
	seen := map[string]bool{}
	valid, invalid := 0, 0
	for _, x := range in.Records {
		errs := validate(x)
		key := strings.TrimSpace(x.ExternalID)
		if key != "" && seen[key] {
			errs = append(errs, "duplicate external_id in import")
		}
		if key != "" {
			seen[key] = true
		}
		status := "valid"
		if len(errs) > 0 {
			status = "invalid"
			invalid++
		} else {
			valid++
		}
		ds = append(ds, domain.DataRecord{ImportJobID: j.ID, ExternalID: key, CustomerName: strings.TrimSpace(x.CustomerName), Email: strings.TrimSpace(x.Email), Amount: x.Amount, RecordStatus: status, ValidationErrors: errs})
	}
	if e = s.records.CreateMany(c, ds); e != nil {
		_ = s.jobs.Stats(c, j.ID, len(ds), valid, invalid, "failed")
		return nil, e
	}
	if e = s.jobs.Stats(c, j.ID, len(ds), valid, invalid, "completed"); e != nil {
		return nil, e
	}
	j, e = s.jobs.Get(c, j.ID)
	if e != nil {
		return nil, e
	}
	saved, e := s.records.ListByJob(c, j.ID)
	if e != nil {
		return nil, e
	}
	return &dto.ImportResult{Job: *j, Records: saved, Message: "Import processed; each row has a quality status."}, nil
}
func (s *Service) CreateRecord(c context.Context, jid int64, x dto.RecordInput) (*domain.DataRecord, error) {
	if _, e := s.jobs.Get(c, jid); e != nil {
		return nil, e
	}
	if es := validate(x); len(es) > 0 {
		return nil, fmt.Errorf("%w: %s", ErrValidation, strings.Join(es, "; "))
	}
	dup, e := s.records.ExistsExternalID(c, jid, x.ExternalID, 0)
	if e != nil {
		return nil, e
	}
	if dup {
		return nil, fmt.Errorf("%w: duplicate external_id", ErrValidation)
	}
	d := domain.DataRecord{ImportJobID: jid, ExternalID: x.ExternalID, CustomerName: x.CustomerName, Email: x.Email, Amount: x.Amount, RecordStatus: "valid", ValidationErrors: []string{}}
	if e = s.records.CreateMany(c, []domain.DataRecord{d}); e != nil {
		return nil, e
	}
	all, e := s.records.ListByJob(c, jid)
	if e != nil {
		return nil, e
	}
	for i := range all {
		if all[i].ExternalID == x.ExternalID {
			return &all[i], nil
		}
	}
	return nil, errors.New("created record could not be retrieved")
}
func (s *Service) ListRecords(c context.Context, jid int64) ([]domain.DataRecord, error) {
	if _, e := s.jobs.Get(c, jid); e != nil {
		return nil, e
	}
	return s.records.ListByJob(c, jid)
}
func (s *Service) GetRecord(c context.Context, id int64) (*domain.DataRecord, error) {
	return s.records.Get(c, id)
}
func (s *Service) UpdateRecord(c context.Context, id int64, x dto.RecordInput) error {
	d, e := s.records.Get(c, id)
	if e != nil {
		return e
	}
	if es := validate(x); len(es) > 0 {
		return fmt.Errorf("%w: %s", ErrValidation, strings.Join(es, "; "))
	}
	dup, e := s.records.ExistsExternalID(c, d.ImportJobID, x.ExternalID, id)
	if e != nil {
		return e
	}
	if dup {
		return fmt.Errorf("%w: duplicate external_id", ErrValidation)
	}
	d.ExternalID = x.ExternalID
	d.CustomerName = x.CustomerName
	d.Email = x.Email
	d.Amount = x.Amount
	d.RecordStatus = "valid"
	d.ValidationErrors = []string{}
	return s.records.Update(c, d)
}
func (s *Service) DeleteRecord(c context.Context, id int64) error { return s.records.Delete(c, id) }
func (s *Service) Summary(c context.Context, id int64) (dto.QualitySummary, error) {
	j, e := s.jobs.Get(c, id)
	if e != nil {
		return dto.QualitySummary{}, e
	}
	p := 0.0
	if j.TotalRecords > 0 {
		p = float64(j.ValidRecords) / float64(j.TotalRecords) * 100
	}
	return dto.QualitySummary{ImportJobID: id, TotalRecords: j.TotalRecords, ValidRecords: j.ValidRecords, InvalidRecords: j.InvalidRecords, QualityPercent: p}, nil
}
