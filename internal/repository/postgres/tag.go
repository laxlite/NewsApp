package postgres

import (
	"context"
	"errors"
	"fmt"
	"news_app/internal/service/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TagPGStorage struct {
	pool *pgxpool.Pool
}

func NewTagPGStorage(p *pgxpool.Pool) *TagPGStorage {
	return &TagPGStorage{pool: p}
}

func (s *TagPGStorage) CreateTag(ctx context.Context, ti domain.TagInput) error {
	_, err := s.pool.Exec(ctx,
		"INSERT INTO tag (name, description) VALUES ($1, $2)",
		ti.Name, ti.Description)
	if err != nil {
		return fmt.Errorf("failed to create tag: %w", err)
	}
	return nil
}

func (s *TagPGStorage) GetTag(ctx context.Context, id int64) (domain.Tag, error) {
	var tag domain.Tag

	err := s.pool.QueryRow(ctx,
		"SELECT id, name, description FROM tag WHERE id = $1", id).
		Scan(&tag.Id, &tag.Name, &tag.Description)

	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Tag{}, domain.TagNotFound
	}
	if err != nil {
		return domain.Tag{}, fmt.Errorf("query tag by id %d: %w", id, err)
	}

	return tag, nil
}

func (s *TagPGStorage) UpdateTag(ctx context.Context, id int64, ti domain.TagInput) error {
	res, err := s.pool.Exec(ctx,
		"UPDATE tag SET name = $1, description = $2 WHERE id = $3",
		ti.Name, ti.Description, id)
	if err != nil {
		return fmt.Errorf("failed to update tag %d: %w", id, err)
	}

	if res.RowsAffected() == 0 {
		return domain.TagNotFound
	}

	return nil
}

func (s *TagPGStorage) DeleteTag(ctx context.Context, id int64) error {
	res, err := s.pool.Exec(ctx, "DELETE FROM tag WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("failed to delete tag %d: %w", id, err)
	}

	if res.RowsAffected() == 0 {
		return domain.TagNotFound
	}

	return nil
}

func (s *TagPGStorage) IsTagExist(ctx context.Context, id int64) bool {
	var exists bool
	err := s.pool.QueryRow(ctx,
		"SELECT EXISTS(SELECT 1 FROM tag WHERE id = $1)", id).
		Scan(&exists)
	if err != nil {
		return false
	}
	return exists
}
