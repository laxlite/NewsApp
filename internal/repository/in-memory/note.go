package in_memory

import (
	"context"
	"news_app/internal/service/domain"
	"sync"
	"time"
)

type note struct {
	name      string
	body      string
	createdAt time.Time
	updatedAt time.Time
	tagsIds   []int64
}

// NoteMemoryStorage
// mutex:
//
//	RLock - войти в зону читателей. Пока есть читатели, никто не пишет. Читателей - много
//	WLock - войти в зону писателей. Пока есть хоть один писатель - никто не читает. Писатель - один
type NoteMemoryStorage struct {
	mu    sync.RWMutex
	notes map[int64]note
	maxId int64
}

// NewNoteMemoryStorage
// mutex не инициализирую, т.к. нулевой мьютекс уже готов к использованию
func NewNoteMemoryStorage() *NoteMemoryStorage {
	return &NoteMemoryStorage{
		notes: make(map[int64]note),
		maxId: 1,
	} // аллокация памяти + заполнение значениями
}

func (s *NoteMemoryStorage) GetTagsById(ctx context.Context, id int64) ([]int64, error) {
	curNote, ok := s.notes[id]
	if !ok {
		return nil, domain.TagNotFound
	}
	return curNote.tagsIds, nil
}

func (s *NoteMemoryStorage) CreateNote(ctx context.Context, ni domain.NoteInput) (err error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	var n = note{
		name:      ni.Name,
		body:      ni.Body,
		createdAt: time.Now(),
		updatedAt: time.Now(),
		tagsIds:   ni.TagIds,
	}

	s.notes[s.maxId] = n
	s.maxId++

	return nil
}
func (s *NoteMemoryStorage) GetNote(ctx context.Context, id int64) (domain.Note, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	n, ok := s.notes[id]
	if !ok {
		return toEmptyServiceNote(), domain.NoteNotFound
	}
	return toServiceNote(id, n), nil
}
func (s *NoteMemoryStorage) UpdateNote(ctx context.Context, id int64, ni domain.NoteInput) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	old, ok := s.notes[id]
	if !ok {
		return domain.NoteNotFound
	}
	s.notes[id] = note{
		name:      ni.Name,
		body:      ni.Body,
		createdAt: old.createdAt,
		updatedAt: time.Now(),
		tagsIds:   ni.TagIds,
	}
	return nil
}
func (s *NoteMemoryStorage) DeleteNote(ctx context.Context, id int64) (err error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.notes, id)
	return nil
}

// note to service.Note
func toServiceNote(id int64, n note) (note domain.Note) {
	return domain.Note{
		Id:        id,
		Name:      n.name,
		Body:      n.body,
		CreatedAt: n.createdAt,
		UpdatedAt: n.updatedAt,
		TagIds:    n.tagsIds,
	}
}

// note to empty service.Note
func toEmptyServiceNote() (note domain.Note) {
	return domain.Note{
		Id:        0,
		Name:      "",
		Body:      "",
		CreatedAt: time.Time{},
		UpdatedAt: time.Time{},
		TagIds:    make([]int64, 0),
	}
}
