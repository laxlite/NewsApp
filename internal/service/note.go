package service

import (
	"context"
	"strings"

	"news_app/internal/service/domain"
)

type NoteService struct {
	notes NoteStorage
	tags  TagStorage
}

func NewNoteService(notes NoteStorage, tags TagStorage) *NoteService {
	return &NoteService{notes: notes, tags: tags}
}

func (s *NoteService) CreateNote(ctx context.Context, ni domain.NoteInput) error {
	ni = normalizeNoteInput(ni)

	if err := s.validateTagIds(ctx, ni.TagIds); err != nil {
		return err
	}

	err := s.notes.CreateNote(ctx, ni)
	if err != nil {
		logError("NoteService.CreateNote", err)
	}
	return err
}

func (s *NoteService) GetNote(ctx context.Context, id int64) (domain.Note, error) {
	note, err := s.notes.GetNote(ctx, id)
	if err != nil {
		logError("NoteService.GetNote", err)
		return note, err
	}
	return note, nil
}

func (s *NoteService) UpdateNote(ctx context.Context, id int64, ni domain.NoteInput) error {
	ni = normalizeNoteInput(ni)

	if err := s.validateTagIds(ctx, ni.TagIds); err != nil {
		return err
	}

	err := s.notes.UpdateNote(ctx, id, ni)
	if err != nil {
		logError("NoteService.UpdateNote", err)
	}
	return err
}

func (s *NoteService) DeleteNote(ctx context.Context, id int64) error {
	err := s.notes.DeleteNote(ctx, id)
	if err != nil {
		logError("NoteService.DeleteNote", err)
	}
	return err
}

func (s *NoteService) GetTagsById(ctx context.Context, id int64) ([]int64, error) {
	tags, err := s.notes.GetTagsById(ctx, id)
	if err != nil {
		logError("NoteService.GetTagsById", err)
		return tags, err
	}
	return tags, nil
}

func (s *NoteService) validateTagIds(ctx context.Context, ids []int64) error {
	for _, id := range ids {
		if !s.tags.IsTagExist(ctx, id) {
			err := domain.TagNotFound
			logError("NoteService.validateTagIds", err)
			return err
		}
	}
	return nil
}

func normalizeNoteInput(ni domain.NoteInput) domain.NoteInput {
	ni.Name = strings.TrimSpace(ni.Name)
	ni.Body = strings.TrimSpace(ni.Body)
	return ni
}
