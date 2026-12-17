package domain

import (
	"errors"
	"time"
)

// TODO: убрать createdAt, updatedAt из входных значений
type NoteInput struct {
	Name   string
	Body   string
	TagIds []int64
}
type Note struct {
	Id        int64
	Name      string
	Body      string
	CreatedAt time.Time
	UpdatedAt time.Time
	TagIds    []int64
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

var NoteNotFound = errors.New("note not found")
var TagNotFound = errors.New("tag not found")
var InvalidTagId = errors.New("invalid tag id")
var UnknownError = errors.New("unknown error")
