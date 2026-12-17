package postgres

import (
	"context"
	"errors"
	"fmt"
	"news_app/internal/service/domain"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type NotePGStorage struct {
	pool *pgxpool.Pool
}

func (s *NotePGStorage) GetTagsById(ctx context.Context, id int64) ([]int64, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return make([]int64, 0), fmt.Errorf("begin tx: %w", err)
	}
	defer func() {
		if err := tx.Rollback(ctx); err != nil {
			fmt.Errorf("rollback error: %w", err)
		}
	}()

	var exists bool
	err = tx.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM note WHERE id = $1)`,
		id,
	).Scan(&exists)
	if err != nil {
		return make([]int64, 0), fmt.Errorf("check note exists: %w", err)
	}
	if !exists {
		return make([]int64, 0), domain.NoteNotFound
	}

	rows, err := tx.Query(ctx,
		`SELECT tag_id FROM note_tag WHERE note_id = $1`,
		id,
	)
	if err != nil {
		return make([]int64, 0), fmt.Errorf("query note tags: %w", err)
	}
	defer rows.Close()

	var tagIds = make([]int64, 0)
	for rows.Next() {
		var tagId int64
		if err := rows.Scan(&tagId); err != nil {
			return make([]int64, 0), fmt.Errorf("scan tag id: %w", err)
		}
		tagIds = append(tagIds, tagId)
	}
	if err := rows.Err(); err != nil {
		return make([]int64, 0), fmt.Errorf("iterate note tags: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return make([]int64, 0), fmt.Errorf("commit tx: %w", err)
	}

	return tagIds, nil
}

func NewNotePGStorage(p *pgxpool.Pool) *NotePGStorage {
	return &NotePGStorage{pool: p}
}

func (s *NotePGStorage) CreateNote(ctx context.Context, ni domain.NoteInput) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		if err := tx.Rollback(ctx); err != nil {
			fmt.Errorf("rollback error: %w", err)
		}
	}()

	var noteID int64
	err = tx.QueryRow(ctx,
		"INSERT INTO note (name, body, created_at, updated_at) VALUES ($1, $2, NOW(), NOW()) RETURNING id",
		ni.Name, ni.Body,
	).Scan(&noteID)

	if err != nil {
		return fmt.Errorf("failed to create note: %w", err)
	}

	for _, tagID := range ni.TagIds {
		_, err = tx.Exec(ctx,
			"INSERT INTO note_tag (note_id, tag_id) VALUES ($1, $2)",
			noteID, tagID)

		if err != nil {
			return fmt.Errorf("failed to insert tag %d for note %d: %w", tagID, noteID, err)
		}
	}

	return tx.Commit(ctx)
}

func (s *NotePGStorage) GetNote(ctx context.Context, id int64) (domain.Note, error) {
	var note = domain.Note{
		Id:        0,
		Name:      "",
		Body:      "",
		CreatedAt: time.Time{},
		UpdatedAt: time.Time{},
		TagIds:    make([]int64, 0),
	}

	err := s.pool.QueryRow(ctx,
		"SELECT id, name, body, created_at, updated_at FROM note WHERE id = $1", id).
		Scan(&note.Id, &note.Name, &note.Body, &note.CreatedAt, &note.UpdatedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Note{}, domain.NoteNotFound
	}
	if err != nil {
		return domain.Note{}, fmt.Errorf("query note by id %d: %w", id, err)
	}

	rows, err := s.pool.Query(ctx,
		"SELECT tag_id FROM note_tag WHERE note_id = $1", id)
	if err != nil {
		return domain.Note{}, fmt.Errorf("query tags for note %d: %w", id, err)
	}
	defer rows.Close()

	for rows.Next() {
		var tagId int64
		if err := rows.Scan(&tagId); err != nil {
			return domain.Note{}, fmt.Errorf("scan tag id for note %d: %w", id, err)
		}
		note.TagIds = append(note.TagIds, tagId)
	}

	if err := rows.Err(); err != nil {
		return domain.Note{}, fmt.Errorf("iterate tags for note %d: %w", id, err)
	}

	return note, nil
}

func (s *NotePGStorage) UpdateNote(ctx context.Context, id int64, ni domain.NoteInput) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return domain.UnknownError
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, "UPDATE note SET name = $1, body = $2, updated_at = NOW() WHERE id = $3",
		ni.Name, ni.Body, id)
	if err != nil {
		return fmt.Errorf("failed to update data for note: %d, error: %w", id, err)
	}

	_, err = tx.Exec(ctx, "DELETE FROM note_tag WHERE note_id = $1",
		id)
	if err != nil {
		return fmt.Errorf("failed to delete tags for note: %d, error: %w", id, err)
	}

	for _, tagID := range ni.TagIds {
		_, err = tx.Exec(ctx,
			"INSERT INTO note_tag (note_id, tag_id) VALUES ($1, $2)",
			id, tagID)
		if err != nil {
			return fmt.Errorf("failed to insert tag %d: %w", tagID, err)
		}
	}

	return tx.Commit(ctx)
}

func (s *NotePGStorage) DeleteNote(ctx context.Context, id int64) error {
	_, err := s.pool.Exec(ctx, "DELETE FROM note WHERE id = $1", id)
	if err != nil {
		return err
	}
	return nil
}
