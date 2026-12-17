package service

import (
	"context"
	"news_app/internal/service/domain"
)

type NoteStorage interface {
	CreateNote(ctx context.Context, ni domain.NoteInput) error
	GetNote(ctx context.Context, id int64) (domain.Note, error)
	UpdateNote(ctx context.Context, id int64, ni domain.NoteInput) error
	DeleteNote(ctx context.Context, id int64) error
	GetTagsById(ctx context.Context, id int64) ([]int64, error)
}

type TagStorage interface {
	CreateTag(ctx context.Context, ti domain.TagInput) error
	GetTag(ctx context.Context, id int64) (domain.Tag, error)
	UpdateTag(ctx context.Context, id int64, ti domain.TagInput) error
	DeleteTag(ctx context.Context, id int64) error
	IsTagExist(ctx context.Context, id int64) bool
}
