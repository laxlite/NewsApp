package db_interface

import (
	"context"
	"errors"
	"time"
)

type NoteInput struct {
	Name      string
	Body      string
	CreatedAt time.Time
	UpdatedAt time.Time
}
type Note struct {
	Id        int64
	Name      string
	Body      string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type TagInput struct {
	Name        string
	Description string
}
type Tag struct {
	Id          int64
	Name        string
	Description string
}

// NoteStorage TODO: добавить context.Context
type NoteStorage interface {
	CreateNote(ctx context.Context, ni NoteInput, tagsIds []int64) error
	GetNote(ctx context.Context, id int64) (Note, error)
	UpdateNote(ctx context.Context, id int64, ni NoteInput, tagsIds []int64) error
	DeleteNote(ctx context.Context, id int64) error
}

// TagStorage TODO: добавить context.Context
type TagStorage interface {
	CreateTag(ctx context.Context, ti TagInput) error
	GetTag(ctx context.Context, id int64) (Tag, error)
	UpdateTag(ctx context.Context, id int64, ti TagInput) error
	DeleteTag(ctx context.Context, id int64) error
}

var NoteNotFound = errors.New("note not found")
var TagNotFound = errors.New("tag not found")
var InvalidTagId = errors.New("invalid tag id")
