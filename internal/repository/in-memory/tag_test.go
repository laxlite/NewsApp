package in_memory

import (
	"context"
	service "news_app/internal/service/db_interface"
	"testing"
)

func setupTagRepository() *TagMemoryStorage {
	return NewTagMemoryStorage()
}

func createTestDataTagHelper(s *TagMemoryStorage) {
	tags := []service.TagInput{
		{Name: "Technology", Description: "Articles about technology"},
		{Name: "Science", Description: "Scientific discoveries and research"},
		{Name: "Health", Description: "Health and wellness topics"},
		{Name: "Sports", Description: "Sports news and updates"},
	}

	for _, ti := range tags {
		s.CreateTag(context.Background(), ti)
	}
}

func TestCreateTag(t *testing.T) {
	s := setupTagRepository()

	t.Run("create two tags and verify ids and order", func(t *testing.T) {
		tag1 := service.TagInput{
			Name:        "First Tag",
			Description: "First description",
		}
		tag2 := service.TagInput{
			Name:        "Second Tag",
			Description: "Second description",
		}

		err1 := s.CreateTag(context.Background(), tag1)
		if err1 != nil {
			t.Fatalf("unexpected error creating first tag: %v", err1)
		}
		err2 := s.CreateTag(context.Background(), tag2)
		if err2 != nil {
			t.Fatalf("unexpected error creating second tag: %v", err2)
		}
		if len(s.tags) != 2 {
			t.Errorf("expected 2 tags, got %d", len(s.tags))
		}

		firstTag, ok := s.tags[0]
		if !ok {
			t.Fatal("first tag with id 0 not found")
		}
		if firstTag.name != "First Tag" {
			t.Errorf("expected name 'First Tag', got '%s'", firstTag.name)
		}
		if firstTag.description != "First description" {
			t.Errorf("expected description 'First description', got '%s'", firstTag.description)
		}

		secondTag, ok := s.tags[1]
		if !ok {
			t.Fatal("second tag with id 1 not found")
		}
		if secondTag.name != "Second Tag" {
			t.Errorf("expected name 'Second Tag', got '%s'", secondTag.name)
		}
		if secondTag.description != "Second description" {
			t.Errorf("expected description 'Second description', got '%s'", secondTag.description)
		}

		// Проверяем maxId
		if s.maxId != 2 {
			t.Errorf("expected maxId to be 2, got %d", s.maxId)
		}
	})
}

func TestGetTag(t *testing.T) {
	s := setupTagRepository()
	createTestDataTagHelper(s)

	t.Run("get first element", func(t *testing.T) {
		tag, err := s.GetTag(context.Background(), 0)
		if err != nil {
			t.Fatalf("unexpected error getting first tag: %v", err)
		}
		if tag.Id != 0 {
			t.Errorf("expected id 0, got %d", tag.Id)
		}
		if tag.Name != "Technology" {
			t.Errorf("expected name 'Technology', got '%s'", tag.Name)
		}
		if tag.Description != "Articles about technology" {
			t.Errorf("expected description 'Articles about technology', got '%s'", tag.Description)
		}
	})

	t.Run("get last element", func(t *testing.T) {
		tag, err := s.GetTag(context.Background(), 3)
		if err != nil {
			t.Fatalf("unexpected error getting last tag: %v", err)
		}
		if tag.Id != 3 {
			t.Errorf("expected id 3, got %d", tag.Id)
		}
		if tag.Name != "Sports" {
			t.Errorf("expected name 'Sports', got '%s'", tag.Name)
		}
		if tag.Description != "Sports news and updates" {
			t.Errorf("expected description 'Sports news and updates', got '%s'", tag.Description)
		}
	})

	t.Run("get non-existent element", func(t *testing.T) {
		_, err := s.GetTag(context.Background(), 999)
		if err != service.TagNotFound {
			t.Errorf("expected TagNotFound error, got %v", err)
		}
	})
}

func TestUpdateTag(t *testing.T) {
	s := setupTagRepository()
	createTestDataTagHelper(s)

	t.Run("update element with index 1", func(t *testing.T) {
		updatedTag := service.TagInput{
			Name:        "Updated Science",
			Description: "Updated scientific discoveries",
		}

		err := s.UpdateTag(context.Background(), 1, updatedTag)
		if err != nil {
			t.Fatalf("unexpected error updating tag: %v", err)
		}

		// Проверяем, что поля изменились
		tt, err := s.GetTag(context.Background(), 1)
		if err != nil {
			t.Fatalf("unexpected error getting updated tag: %v", err)
		}
		if tt.Name != "Updated Science" {
			t.Errorf("expected name 'Updated Science', got '%s'", tt.Name)
		}
		if tt.Description != "Updated scientific discoveries" {
			t.Errorf("expected description 'Updated scientific discoveries', got '%s'", tt.Description)
		}
		// ID должен остаться прежним
		if tt.Id != 1 {
			t.Errorf("expected id 1, got %d", tt.Id)
		}
	})

	t.Run("update non-existent element", func(t *testing.T) {
		updatedTag := service.TagInput{
			Name:        "Non-existent",
			Description: "This should fail",
		}

		err := s.UpdateTag(context.Background(), 999, updatedTag)
		if err != service.TagNotFound {
			t.Errorf("expected TagNotFound error, got %v", err)
		}
	})
}

func TestDeleteTag(t *testing.T) {
	s := setupTagRepository()
	createTestDataTagHelper(s)

	t.Run("delete existing element at index 0", func(t *testing.T) {
		err := s.DeleteTag(context.Background(), 0)
		if err != nil {
			t.Errorf("expected nil error, got %v", err)
		}

		// Проверяем, что элемент действительно удален
		_, err = s.GetTag(context.Background(), 0)
		if err != service.TagNotFound {
			t.Errorf("expected TagNotFound after deletion, got %v", err)
		}
	})

	t.Run("delete non-existent element at index 999", func(t *testing.T) {
		err := s.DeleteTag(context.Background(), 999)
		if err != nil {
			t.Errorf("expected nil error, got %v", err)
		}
	})
}
