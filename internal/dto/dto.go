package dto

import "data-import-quality/internal/domain"

type CreateJob struct {
	FileName string `json:"file_name"`
}
type UpdateJob struct {
	FileName string `json:"file_name"`
	Status   string `json:"status"`
}
type RecordInput struct {
	ExternalID   string  `json:"external_id"`
	CustomerName string  `json:"customer_name"`
	Email        string  `json:"email"`
	Amount       float64 `json:"amount"`
}
type BulkImport struct {
	FileName string        `json:"file_name"`
	Records  []RecordInput `json:"records"`
}
type ImportResult struct {
	Job     domain.ImportJob    `json:"job"`
	Records []domain.DataRecord `json:"records"`
	Message string              `json:"message"`
}
type QualitySummary struct {
	ImportJobID    int64   `json:"import_job_id"`
	TotalRecords   int     `json:"total_records"`
	ValidRecords   int     `json:"valid_records"`
	InvalidRecords int     `json:"invalid_records"`
	QualityPercent float64 `json:"quality_percent"`
}
