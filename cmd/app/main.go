package main

import (
	"fmt"
	"log"
	"net/http"
	"news_app/internal/repository/postgres"
	"news_app/internal/repository/postgres/infrastructure"
	"os"

	"news_app/internal/handler"
	"news_app/internal/repository/in-memory"
	"news_app/internal/service"
)

func main() {
	repo := os.Getenv("NEWS_REPO")
	if repo == "" {
		log.Fatal("Environment value NEWS_REPO is not set (expected: in-memory, postgres, mongo)")
	}

	noteStorage, tagStorage, cleanup, err := buildStorage(repo)
	if err != nil {
		log.Fatalf("failed to init storage: %v", err)
	}
	defer cleanup()

	noteService := service.NewNoteService(noteStorage, tagStorage)
	tagService := service.NewTagService(tagStorage)

	noteHandler := handler.NewNoteHandler(noteService)
	tagHandler := handler.NewTagHandler(tagService)

	mux := http.NewServeMux()
	mux.HandleFunc("POST   /notes", noteHandler.CreateNote)
	mux.HandleFunc("GET    /notes/{id}", noteHandler.GetNote)
	mux.HandleFunc("PUT    /notes/{id}", noteHandler.UpdateNote)
	mux.HandleFunc("DELETE /notes/{id}", noteHandler.DeleteNote)
	mux.HandleFunc("GET    /notes/{id}/tags", noteHandler.GetTagsById)

	mux.HandleFunc("POST   /tags", tagHandler.CreateTag)
	mux.HandleFunc("GET    /tags/{id}", tagHandler.GetTag)
	mux.HandleFunc("PUT    /tags/{id}", tagHandler.UpdateTag)
	mux.HandleFunc("DELETE /tags/{id}", tagHandler.DeleteTag)

	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}

// buildStorage выбирает реализацию хранилища по значению NEWS_REPO.
func buildStorage(repo string) (
	noteStorage service.NoteStorage,
	tagStorage service.TagStorage,
	cleanup func(),
	err error,
) {
	switch repo {
	case "in-memory":
		noteStorage = in_memory.NewNoteMemoryStorage()
		tagStorage = in_memory.NewTagMemoryStorage()
		cleanup = func() {}
		return noteStorage, tagStorage, cleanup, nil

	case "postgres":
		pool, err := infrastructure.PGOpenDatabase()
		if err != nil {
			return nil, nil, nil, fmt.Errorf("Error during db connect: %w", err)
		}
		noteStorage = postgres.NewNotePGStorage(pool)
		tagStorage = postgres.NewTagPGStorage(pool)
		cleanup = func() {
			infrastructure.PGCloseDatabase(pool)
		}
		return noteStorage, tagStorage, cleanup, nil
	case "mongo":
		// TODO: инициализация mongo
		// noteStorage, tagStorage, cleanup, err = storage.NewMongoStorages(...)
		return nil, nil, nil, fmt.Errorf("mongo storage is not implemented yet")

	default:
		return nil, nil, nil, fmt.Errorf("Unknown NEWS_REPO environment value: %q (expected: in-memory, postgres, mongo)", repo)
	}
}
