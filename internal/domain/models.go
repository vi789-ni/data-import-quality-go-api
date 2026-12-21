package domain

import "time"

type ImportJob struct {
	ID             int64     `json:"id"`
	FileName       string    `json:"file_name"`
	Status         string    `json:"status"`
	TotalRecords   int       `json:"total_records"`
	ValidRecords   int       `json:"valid_records"`
	InvalidRecords int       `json:"invalid_records"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}
type DataRecord struct {
	ID               int64     `json:"id"`
	ImportJobID      int64     `json:"import_job_id"`
	ExternalID       string    `json:"external_id"`
	CustomerName     string    `json:"customer_name"`
	Email            string    `json:"email"`
	Amount           float64   `json:"amount"`
	RecordStatus     string    `json:"record_status"`
	ValidationErrors []string  `json:"validation_errors"`
	CreatedAt        time.Time `json:"created_at"`
}
