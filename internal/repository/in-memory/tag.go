// TODO: переписать через TagInput/Tag
package in_memory

import (
	"context"
	service "news_app/internal/service/db_interface"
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
		tags: make(map[int64]tag),
	}
}

func (s *TagMemoryStorage) CreateTag(ctx context.Context, ti service.TagInput) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.tags[s.maxId] = tag{
		name:        ti.Name,
		description: ti.Description,
	}
	s.maxId++
	return nil
}
func (s *TagMemoryStorage) GetTag(ctx context.Context, id int64) (service.Tag, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var t, ok = s.tags[id]
	if !ok {
		return toEmptyServiceTag(), service.TagNotFound
	}
	return toServiceTag(id, t), nil
}
func (s *TagMemoryStorage) UpdateTag(ctx context.Context, id int64, ti service.TagInput) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	var _, ok = s.tags[id]
	if !ok {
		return service.TagNotFound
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

func toEmptyServiceTag() service.Tag {
	return service.Tag{
		Id:          0,
		Name:        "",
		Description: "",
	}
}

// tag to service.Note
func toServiceTag(id int64, t tag) (tag service.Tag) {
	return service.Tag{
		Id:          id,
		Name:        t.name,
		Description: t.description,
	}
}
