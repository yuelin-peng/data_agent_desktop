package repository

import (
	"github.com/dataagent/desktop/internal/model"
)

// ChunkRepository handles document chunk persistence
type ChunkRepository struct {
	db *FileDB
}

// NewChunkRepository creates a new ChunkRepository
func NewChunkRepository(db *FileDB) *ChunkRepository {
	return &ChunkRepository{db: db}
}

// GetByDocument returns chunks for a document
func (r *ChunkRepository) GetByDocument(documentID string) ([]model.DocumentChunk, error) {
	ids, err := r.db.List("chunks")
	if err != nil {
		return nil, err
	}

	var chunks []model.DocumentChunk
	for _, id := range ids {
		var c model.DocumentChunk
		if err := r.db.Load("chunks", id, &c); err == nil && c.DocumentID == documentID {
			chunks = append(chunks, c)
		}
	}

	return chunks, nil
}

// Create inserts a new chunk
func (r *ChunkRepository) Create(chunk *model.DocumentChunk) error {
	return r.db.Save("chunks", chunk.ID, chunk)
}

// DeleteByDocument removes all chunks for a document
func (r *ChunkRepository) DeleteByDocument(documentID string) error {
	chunks, err := r.GetByDocument(documentID)
	if err != nil {
		return err
	}

	for _, c := range chunks {
		r.db.Delete("chunks", c.ID)
	}
	return nil
}
