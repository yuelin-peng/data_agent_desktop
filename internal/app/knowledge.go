package app

import (
	"github.com/dataagent/desktop/internal/model"
)

// KnowledgeBindings implements Wails bindings for knowledge base
func (a *App) KnowledgeBindings() {}

// MetricList returns all business metrics for a connection
func (a *App) MetricList(connectionID string) ([]model.BusinessMetricDTO, error) {
	return []model.BusinessMetricDTO{}, nil
}

// MetricCreate creates a new business metric
func (a *App) MetricCreate(metric model.BusinessMetricDTO) (model.BusinessMetricDTO, error) {
	return metric, nil
}

// MetricDelete deletes a business metric
func (a *App) MetricDelete(id string) error {
	return nil
}

// AliasList returns all field aliases for a connection
func (a *App) AliasList(connectionID string) ([]model.FieldAliasDTO, error) {
	return []model.FieldAliasDTO{}, nil
}

// AliasCreate creates a new field alias
func (a *App) AliasCreate(alias model.FieldAliasDTO) (model.FieldAliasDTO, error) {
	return alias, nil
}

// AliasDelete deletes a field alias
func (a *App) AliasDelete(id string) error {
	return nil
}

// KnowledgeDocumentUpload uploads a business rule document
func (a *App) KnowledgeDocumentUpload(filename, content string) (model.KnowledgeDocumentDTO, error) {
	return model.KnowledgeDocumentDTO{Filename: filename}, nil
}

// KnowledgeDocumentList returns all uploaded documents
func (a *App) KnowledgeDocumentList() ([]model.KnowledgeDocumentSummaryDTO, error) {
	return []model.KnowledgeDocumentSummaryDTO{}, nil
}

// KnowledgeDocumentDelete deletes a document
func (a *App) KnowledgeDocumentDelete(id string) error {
	return nil
}
