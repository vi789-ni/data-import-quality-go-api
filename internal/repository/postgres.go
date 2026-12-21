package repository

import (
	"context"
	"data-import-quality/internal/domain"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound = errors.New("resource not found")
	ErrConflict = errors.New("resource already exists")
)

type Users struct{ db *pgxpool.Pool }
type Jobs struct{ db *pgxpool.Pool }
type Records struct{ db *pgxpool.Pool }

func NewUsers(db *pgxpool.Pool) *Users       { return &Users{db} }
func NewJobs(db *pgxpool.Pool) *Jobs       { return &Jobs{db} }
func NewRecords(db *pgxpool.Pool) *Records { return &Records{db} }

func (r *Users) Create(c context.Context, u *domain.User) error {
	var exists bool
	if err := r.db.QueryRow(c, `SELECT EXISTS(SELECT 1 FROM users WHERE email=$1)`, u.Email).Scan(&exists); err != nil {
		return err
	}
	if exists {
		return ErrConflict
	}
	return r.db.QueryRow(c, `INSERT INTO users(email,password_hash,role) VALUES($1,$2,$3) RETURNING id,created_at`, u.Email, u.PasswordHash, u.Role).Scan(&u.ID, &u.CreatedAt)
}

func (r *Users) GetByEmail(c context.Context, email string) (*domain.User, error) {
	u := new(domain.User)
	e := r.db.QueryRow(c, `SELECT id,email,password_hash,role,created_at FROM users WHERE email=$1`, email).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Role, &u.CreatedAt)
	if errors.Is(e, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return u, e
}

func (r *Users) Count(c context.Context) (int64, error) {
	var n int64
	e := r.db.QueryRow(c, `SELECT COUNT(*) FROM users`).Scan(&n)
	return n, e
}

func (r *Jobs) Create(c context.Context, j *domain.ImportJob) error {
	return r.db.QueryRow(c, `INSERT INTO import_jobs(file_name) VALUES($1) RETURNING id,status,total_records,valid_records,invalid_records,created_at,updated_at`, j.FileName).Scan(&j.ID, &j.Status, &j.TotalRecords, &j.ValidRecords, &j.InvalidRecords, &j.CreatedAt, &j.UpdatedAt)
}
func (r *Jobs) Get(c context.Context, id int64) (*domain.ImportJob, error) {
	j := new(domain.ImportJob)
	e := r.db.QueryRow(c, `SELECT id,file_name,status,total_records,valid_records,invalid_records,created_at,updated_at FROM import_jobs WHERE id=$1`, id).Scan(&j.ID, &j.FileName, &j.Status, &j.TotalRecords, &j.ValidRecords, &j.InvalidRecords, &j.CreatedAt, &j.UpdatedAt)
	if errors.Is(e, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return j, e
}
func (r *Jobs) List(c context.Context) ([]domain.ImportJob, error) {
	rows, e := r.db.Query(c, `SELECT id,file_name,status,total_records,valid_records,invalid_records,created_at,updated_at FROM import_jobs ORDER BY id DESC`)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []domain.ImportJob{}
	for rows.Next() {
		var j domain.ImportJob
		if e = rows.Scan(&j.ID, &j.FileName, &j.Status, &j.TotalRecords, &j.ValidRecords, &j.InvalidRecords, &j.CreatedAt, &j.UpdatedAt); e != nil {
			return nil, e
		}
		out = append(out, j)
	}
	return out, rows.Err()
}
func (r *Jobs) Update(c context.Context, j *domain.ImportJob) error {
	t, e := r.db.Exec(c, `UPDATE import_jobs SET file_name=$1,status=$2,updated_at=NOW() WHERE id=$3`, j.FileName, j.Status, j.ID)
	if e != nil {
		return e
	}
	if t.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
func (r *Jobs) Delete(c context.Context, id int64) error {
	t, e := r.db.Exec(c, `DELETE FROM import_jobs WHERE id=$1`, id)
	if e != nil {
		return e
	}
	if t.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
func (r *Jobs) Stats(c context.Context, id int64, total, valid, invalid int, status string) error {
	_, e := r.db.Exec(c, `UPDATE import_jobs SET total_records=$1,valid_records=$2,invalid_records=$3,status=$4,updated_at=NOW() WHERE id=$5`, total, valid, invalid, status, id)
	return e
}
func (r *Records) CreateMany(c context.Context, ds []domain.DataRecord) error {
	tx, e := r.db.Begin(c)
	if e != nil {
		return e
	}
	defer tx.Rollback(c)
	for i := range ds {
		d := &ds[i]
		e = tx.QueryRow(c, `INSERT INTO data_records(import_job_id,external_id,customer_name,email,amount,record_status,validation_errors) VALUES($1,$2,$3,$4,$5,$6,$7) RETURNING id,created_at`, d.ImportJobID, d.ExternalID, d.CustomerName, d.Email, d.Amount, d.RecordStatus, d.ValidationErrors).Scan(&d.ID, &d.CreatedAt)
		if e != nil {
			return e
		}
	}
	return tx.Commit(c)
}
func (r *Records) Get(c context.Context, id int64) (*domain.DataRecord, error) {
	d := new(domain.DataRecord)
	e := r.db.QueryRow(c, `SELECT id,import_job_id,COALESCE(external_id,''),COALESCE(customer_name,''),COALESCE(email,''),COALESCE(amount,0),record_status,validation_errors,created_at FROM data_records WHERE id=$1`, id).Scan(&d.ID, &d.ImportJobID, &d.ExternalID, &d.CustomerName, &d.Email, &d.Amount, &d.RecordStatus, &d.ValidationErrors, &d.CreatedAt)
	if errors.Is(e, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return d, e
}
func (r *Records) ListByJob(c context.Context, id int64) ([]domain.DataRecord, error) {
	rows, e := r.db.Query(c, `SELECT id,import_job_id,COALESCE(external_id,''),COALESCE(customer_name,''),COALESCE(email,''),COALESCE(amount,0),record_status,validation_errors,created_at FROM data_records WHERE import_job_id=$1 ORDER BY id`, id)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []domain.DataRecord{}
	for rows.Next() {
		var d domain.DataRecord
		if e = rows.Scan(&d.ID, &d.ImportJobID, &d.ExternalID, &d.CustomerName, &d.Email, &d.Amount, &d.RecordStatus, &d.ValidationErrors, &d.CreatedAt); e != nil {
			return nil, e
		}
		out = append(out, d)
	}
	return out, rows.Err()
}
func (r *Records) Update(c context.Context, d *domain.DataRecord) error {
	t, e := r.db.Exec(c, `UPDATE data_records SET external_id=$1,customer_name=$2,email=$3,amount=$4,record_status=$5,validation_errors=$6 WHERE id=$7`, d.ExternalID, d.CustomerName, d.Email, d.Amount, d.RecordStatus, d.ValidationErrors, d.ID)
	if e != nil {
		return e
	}
	if t.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
func (r *Records) Delete(c context.Context, id int64) error {
	t, e := r.db.Exec(c, `DELETE FROM data_records WHERE id=$1`, id)
	if e != nil {
		return e
	}
	if t.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
func (r *Records) ExistsExternalID(c context.Context, j int64, key string, except int64) (bool, error) {
	var yes bool
	e := r.db.QueryRow(c, `SELECT EXISTS(SELECT 1 FROM data_records WHERE import_job_id=$1 AND external_id=$2 AND id<>$3)`, j, key, except).Scan(&yes)
	return yes, e
}
