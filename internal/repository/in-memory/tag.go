// TODO: переписать через TagInput/Tag
package in_memory

import (
	"context"
	"news_app/internal/service/domain"
	"sync"
)

type tag struct {
	name        string
	description string
}

type TagMemoryStorage struct {
	mu    sync.RWMutex
	tags  map[int64]tag
	maxId int64
}

func NewTagMemoryStorage() *TagMemoryStorage {
	return &TagMemoryStorage{
		tags:  make(map[int64]tag),
		maxId: 1,
	}
}

func (s *TagMemoryStorage) CreateTag(ctx context.Context, ti domain.TagInput) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.tags[s.maxId] = tag{
		name:        ti.Name,
		description: ti.Description,
	}
	s.maxId++
	return nil
}
func (s *TagMemoryStorage) GetTag(ctx context.Context, id int64) (domain.Tag, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var t, ok = s.tags[id]
	if !ok {
		return toEmptyServiceTag(), domain.TagNotFound
	}
	return toServiceTag(id, t), nil
}
func (s *TagMemoryStorage) UpdateTag(ctx context.Context, id int64, ti domain.TagInput) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	var _, ok = s.tags[id]
	if !ok {
		return domain.TagNotFound
	}
	s.tags[id] = tag{
		name:        ti.Name,
		description: ti.Description,
	}
	return nil
}
func (s *TagMemoryStorage) DeleteTag(ctx context.Context, id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.tags, id)
	return nil
}

func (s *TagMemoryStorage) IsTagExist(ctx context.Context, id int64) bool {
	_, ok := s.tags[id]
	return ok
}

func toEmptyServiceTag() domain.Tag {
	return domain.Tag{
		Id:          0,
		Name:        "",
		Description: "",
	}
}

// tag to service.Note
func toServiceTag(id int64, t tag) (tag domain.Tag) {
	return domain.Tag{
		Id:          id,
		Name:        t.name,
		Description: t.description,
	}
}
