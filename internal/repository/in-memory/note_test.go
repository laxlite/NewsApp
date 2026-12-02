package in_memory

import (
	"context"
	service "news_app/internal/service/db_interface"
	"testing"
	"time"
)

func setupNoteRepository(t *testing.T) *NoteMemoryStorage {
	t.Helper()
	return NewNoteMemoryStorage()
}

func createTestDataNoteHelper(s *NoteMemoryStorage) {
	var testNote1 = service.NoteInput{
		Name:      "Test for the 12th unit",
		Body:      "<h3>List of questions to study:</h3><ul><li>Difference between Present Simple and Present Continuous</li><li>History of Education</li><li>Vocabulary on the topic \"Education\"</li></ul>",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	var testNote2 = service.NoteInput{
		Name:      "Рецепт блюда",
		Body:      "<p><strong>Итак</strong>, для того, чтобы приготовить такое на обед, вам понадобится <em>любая паста</em> (я люблю <strong>спагетти</strong>), <em>острый свежий перец</em>, <strong>чеснок</strong>, <em>оливковое масло</em>, свежий или сухой базилик, соль и перец по вкусу.</p><p>Отвариваете пасту в <strong>подсоленной воде</strong> до готовности. Очищаете чеснок и <em>раздавливаете зубчики ножом</em>, нарезаете тонкими колечками острый перец.</p><p><strong>Разогреваете сковороду</strong>, добавляете оливковое масло и чеснок. Обжариваете буквально минуту и добавляете перец и пасту. Приправляете <em>черным молотым перцем</em> и <strong>сухим базиликом</strong>. Обжариваете всё секунд 30 и снимаете с огня. Чеснок вынимаете, раскладываете по тарелкам и посыпаете <em>тертым сыром</em>.</p><p><strong>Если у вас есть свежий базилик</strong>, тогда добавляете его в уже готовую пасту.</p>",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	var testNote3 = service.NoteInput{
		Name:      "Планирование путешествия в Японию",
		Body:      "<h2>Маршрут на 10 дней</h2><ul><li><strong>Токио (3 дня):</strong> Сибуя, Акихабара, храм Мэйдзи</li><li><strong>Киото (4 дня):</strong> Золотой павильон, бамбуковый лес Арасияма, район Гион</li><li><strong>Осака (2 дня):</strong> Замок Осака, Дотонбори, Universal Studios</li><li><strong>Нара (1 день):</strong> Храм Тодай-дзи, парк с оленями</li></ul><p><em>Не забыть:</em> оформить JR Pass, забронировать рёканы, изучить базовые фразы на японском.</p>",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	var testNote4 = service.NoteInput{
		Name:      "Идеи для домашнего фитнеса",
		Body:      "<h3>Комплекс упражнений без оборудования</h3><ol><li><strong>Приседания</strong> - 3 подхода по 15 повторений</li><li><strong>Отжимания</strong> - 3 подхода по 10-12 раз</li><li><strong>Планка</strong> - 3 раза по 45 секунд</li><li><strong>Выпады</strong> - 3 подхода по 12 раз на каждую ногу</li><li><strong>Берпи</strong> - 3 подхода по 8 повторений</li></ol><p><em>Совет:</em> выполняйте упражнения через день, давайте мышцам время на восстановление. <strong>Разминка</strong> перед тренировкой обязательна!</p>",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	var _ = s.CreateNote(context.Background(), testNote1, []int64{1, 2})
	var _ = s.CreateNote(context.Background(), testNote2, []int64{})
	var _ = s.CreateNote(context.Background(), testNote3, []int64{3, 4, 5})
	var _ = s.CreateNote(context.Background(), testNote4, []int64{1, 4, 6})
}

func TestCreateNoteEmptyRepo(t *testing.T) {
	t.Run("Create notes", func(*testing.T) {
		var repo = setupNoteRepository(t)

		var testNote1 = service.NoteInput{
			Name:      "Test for the 12th unit",
			Body:      "<h3>List of questions to study:</h3><ul><li>Difference between Present Simple and Present Continuous</li><li>History of Education</li><li>Vocabulary on the topic \"Education\"</li></ul>",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		var testNote2 = service.NoteInput{
			Name:      "Рецепт блюда",
			Body:      "<p><strong>Итак</strong>, для того, чтобы приготовить такое на обед, вам понадобится <em>любая паста</em> (я люблю <strong>спагетти</strong>), <em>острый свежий перец</em>, <strong>чеснок</strong>, <em>оливковое масло</em>, свежий или сухой базилик, соль и перец по вкусу.</p><p>Отвариваете пасту в <strong>подсоленной воде</strong> до готовности. Очищаете чеснок и <em>раздавливаете зубчики ножом</em>, нарезаете тонкими колечками острый перец.</p><p><strong>Разогреваете сковороду</strong>, добавляете оливковое масло и чеснок. Обжариваете буквально минуту и добавляете перец и пасту. Приправляете <em>черным молотым перцем</em> и <strong>сухим базиликом</strong>. Обжариваете всё секунд 30 и снимаете с огня. Чеснок вынимаете, раскладываете по тарелкам и посыпаете <em>тертым сыром</em>.</p><p><strong>Если у вас есть свежий базилик</strong>, тогда добавляете его в уже готовую пасту.</p>",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		var _ = repo.CreateNote(context.Background(), testNote1, []int64{1, 2, 3})
		var _ = repo.CreateNote(context.Background(), testNote2, []int64{4, 2, 5})

		var ans1 = repo.notes[0]
		var ans2 = repo.notes[1]

		if len(repo.notes) != 2 {
			t.Errorf("Expected 2 notes, got %d", len(repo.notes))
		}

		if ans1.name != testNote1.Name {
			t.Errorf("Note1 name mismatch: expected %q, got %q", testNote1.Name, ans1.name)
		}

		if ans2.name != testNote2.Name {
			t.Errorf("Note2 name mismatch: expected %q, got %q", testNote2.Name, ans2.name)
		}
	})
}

func TestGetNote(t *testing.T) {
	var repo = setupNoteRepository(t)
	createTestDataNoteHelper(repo)

	t.Run("Get existing note by index 0", func(t *testing.T) {
		ans, err := repo.GetNoteById(context.Background(), 0)

		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}

		if ans.Name != "Test for the 12th unit" {
			t.Errorf("Expected name 'Test for the 12th unit', got %q", ans.Name)
		}
	})

	t.Run("Get existing note by index 3", func(t *testing.T) {
		ans, err := repo.GetNoteById(context.Background(), 3)

		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}

		if ans.Name != "Идеи для домашнего фитнеса" {
			t.Errorf("Expected name 'Идеи для домашнего фитнеса', got %q", ans.Name)
		}
	})
}

func TestUpdateNote(t *testing.T) {
	var repo = setupNoteRepository(t)
	createTestDataNoteHelper(repo)

	t.Run("Update existing note", func(t *testing.T) {
		newName := "Updated Test Name"
		newBody := "<p>Updated body</p>"
		newTags := []int64{10, 20}

		originalNote, err := repo.GetNoteById(context.Background(), 0)
		if err != nil {
			t.Fatalf("Failed to get original note: %v", err)
		}
		originalUpdatedAt := originalNote.UpdatedAt

		updateData := service.NoteInput{
			Name:      newName,
			Body:      newBody,
			CreatedAt: time.Time{},
			UpdatedAt: time.Time{},
		}

		// для теста updatedAt
		time.Sleep(10 * time.Millisecond)

		err = repo.UpdateNote(context.Background(), 0, updateData, newTags)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}

		ans, err := repo.GetNoteById(context.Background(), 0)
		if err != nil {
			t.Fatalf("Failed to get updated note: %v", err)
		}

		if ans.Name != newName {
			t.Errorf("Expected name %q, got %q", newName, ans.Name)
		}

		if ans.Body != newBody {
			t.Errorf("Expected body %q, got %q", newBody, ans.Body)
		}

		if ans.UpdatedAt.Equal(originalUpdatedAt) {
			t.Errorf("Expected UpdatedAt to change. Old: %v, New: %v", originalUpdatedAt, ans.UpdatedAt)
		}
	})
}

func TestDeleteNote(t *testing.T) {
	var repo = setupNoteRepository(t)
	createTestDataNoteHelper(repo)

	t.Run("Delete non-existent note", func(t *testing.T) {
		err := repo.DeleteNote(context.Background(), 999)
		if err != nil {
			t.Error("Expected nil, got some error")
		}
	})
}
