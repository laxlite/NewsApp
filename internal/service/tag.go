package service

import (
	"context"
	"news_app/internal/service/domain"
	"strings"
)

type TagService struct {
	storage TagStorage
}

func NewTagService(storage TagStorage) *TagService {
	return &TagService{storage: storage}
}

func (s *TagService) CreateTag(ctx context.Context, ti domain.TagInput) error {
	ti = normalizeTagInput(ti)

	err := s.storage.CreateTag(ctx, ti)
	if err != nil {
		logError("TagService.CreateTag", err)
	}
	return err
}

func (s *TagService) GetTag(ctx context.Context, id int64) (domain.Tag, error) {
	tag, err := s.storage.GetTag(ctx, id)
	if err != nil {
		logError("TagService.GetTag", err)
		return tag, err
	}
	return tag, nil
}

func (s *TagService) UpdateTag(ctx context.Context, id int64, ti domain.TagInput) error {
	ti = normalizeTagInput(ti)

	err := s.storage.UpdateTag(ctx, id, ti)
	if err != nil {
		logError("TagService.UpdateTag", err)
	}
	return err
}

func (s *TagService) DeleteTag(ctx context.Context, id int64) error {
	err := s.storage.DeleteTag(ctx, id)
	if err != nil {
		logError("TagService.DeleteTag", err)
	}
	return err
}

func normalizeTagInput(ti domain.TagInput) domain.TagInput {
	ti.Name = strings.TrimSpace(ti.Name)
	ti.Description = strings.TrimSpace(ti.Description)
	return ti
}
