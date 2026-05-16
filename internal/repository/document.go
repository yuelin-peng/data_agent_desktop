package repository

import (
	"fmt"
	"sort"
	"time"

	"github.com/dataagent/desktop/internal/model"
)

// DocumentRepository handles knowledge document persistence
type DocumentRepository struct {
	db *FileDB
}

// NewDocumentRepository creates a new DocumentRepository
func NewDocumentRepository(db *FileDB) *DocumentRepository {
	return &DocumentRepository{db: db}
}

// List returns all documents
func (r *DocumentRepository) List() ([]model.KnowledgeDocument, error) {
	ids, err := r.db.List("documents")
	if err != nil {
		return nil, err
	}

	var docs []model.KnowledgeDocument
	for _, id := range ids {
		var d model.KnowledgeDocument
		if err := r.db.Load("documents", id, &d); err == nil {
			docs = append(docs, d)
		}
	}

	sort.Slice(docs, func(i, j int) bool {
		return docs[i].CreatedAt.After(docs[j].CreatedAt)
	})

	return docs, nil
}

// Get returns a document by ID
func (r *DocumentRepository) Get(id string) (*model.KnowledgeDocument, error) {
	var d model.KnowledgeDocument
	if err := r.db.Load("documents", id, &d); err != nil {
		return nil, fmt.Errorf("document not found: %s", id)
	}
	return &d, nil
}

// Create inserts a new document
func (r *DocumentRepository) Create(doc *model.KnowledgeDocument) error {
	if doc.CreatedAt.IsZero() {
		doc.CreatedAt = time.Now()
	}
	return r.db.Save("documents", doc.ID, doc)
}

// Delete removes a document
func (r *DocumentRepository) Delete(id string) error {
	return r.db.Delete("documents", id)
}
