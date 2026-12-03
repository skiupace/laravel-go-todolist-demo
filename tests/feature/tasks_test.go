package feature_test

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTasksIndexRendersEmptyListWhenNoTasksExist(t *testing.T) {
	client := tests.New(t)

	client.Get("/").
		AssertOK().
		AssertInertia("Tasks/Index").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("tasks", 0).Etc()
		})
}

func TestTasksIndexListsActiveTasksNewestFirstAndExcludesSoftDeleted(t *testing.T) {
	client := tests.New(t)

	first := client.Create(factories.Task.State(factories.Pending), func(task *models.Task) {
		task.Title = "First active task"
	})
	second := client.Create(factories.Task.State(factories.InProgress), func(task *models.Task) {
		task.Title = "Second active task"
	})
	third := client.Create(factories.Task.State(factories.Done), func(task *models.Task) {
		task.Title = "Third active task"
	})
	deleted := client.Create(factories.Task.State(factories.Deleted), func(task *models.Task) {
		task.Title = "Soft deleted task"
	})

	client.Get("/").
		AssertOK().
		AssertInertia("Tasks/Index").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("tasks", 3).
				Each("tasks", func(item *webtest.JSON) {
					item.Has("id").
						Has("title").
						Has("state").
						Has("created_at").
						Has("updated_at").
						Missing("deleted_at")
				}).
				Etc()
		}).
		AssertProp("tasks.0.id", third.ID).
		AssertProp("tasks.1.id", second.ID).
		AssertProp("tasks.2.id", first.ID).
		AssertDontSee(deleted.Title)
}

func TestTasksCanBeCreated(t *testing.T) {
	client := tests.New(t)

	client.Post("/tasks", url.Values{
		"title": {"  Ship public GitHub repo  "},
	}).AssertRedirectToRoute("tasks.index")

	client.AssertDatabaseHas("tasks", db.Values{
		"title":      "Ship public GitHub repo",
		"state":      models.TaskStatusPending,
		"deleted_at": nil,
	})

	client.PostJSON("/tasks", map[string]any{
		"title": "Start working immediately",
		"state": models.TaskStatusInProgress,
	}).AssertRedirectToRoute("tasks.index")

	client.AssertDatabaseHas("tasks", db.Values{
		"title": "Start working immediately",
		"state": models.TaskStatusInProgress,
	})

	maxTitle := strings.Repeat("a", 255)
	client.Post("/tasks", url.Values{"title": {maxTitle}}).
		AssertValid().
		AssertRedirectToRoute("tasks.index")

	client.AssertDatabaseHas("tasks", db.Values{"title": maxTitle})
}

func TestTaskCreationValidatesInput(t *testing.T) {
	client := tests.New(t)

	client.From("/").
		Post("/tasks", url.Values{"title": {"   "}}).
		AssertRedirectBackWithErrors("title").
		AssertInvalid("title")

	client.From("/").
		Post("/tasks", url.Values{"title": {strings.Repeat("x", 256)}}).
		AssertRedirectBackWithErrors("title").
		AssertInvalid("title")

	client.PostJSON("/tasks", map[string]any{
		"title": "Valid title",
		"state": "invalid_state",
	}).AssertUnprocessable().AssertInvalid("state")

	client.PostJSON("/tasks", map[string]any{
		"title": "",
	}).AssertUnprocessable().AssertInvalid("title")

	client.AssertDatabaseEmpty("tasks")
}

func TestTasksCanBeUpdated(t *testing.T) {
	client := tests.New(t)
	task := client.Create(factories.Task.State(factories.Pending), func(m *models.Task) {
		m.Title = "Original title"
	})

	client.PatchJSON(client.Route("tasks.update", "task", &task), map[string]any{
		"title": "Renamed title",
	}).AssertRedirectToRoute("tasks.index")

	client.AssertDatabaseHas("tasks", db.Values{
		"id":    task.ID,
		"title": "Renamed title",
		"state": models.TaskStatusPending,
	})

	client.PatchJSON(client.Route("tasks.update", "task", &task), map[string]any{
		"state": models.TaskStatusInProgress,
	}).AssertRedirectToRoute("tasks.index")

	client.AssertDatabaseHas("tasks", db.Values{
		"id":    task.ID,
		"title": "Renamed title",
		"state": models.TaskStatusInProgress,
	})

	client.Patch(client.Route("tasks.update", "task", &task), url.Values{
		"title": {"Final title"},
		"state": {string(models.TaskStatusDone)},
	}).AssertRedirectToRoute("tasks.index")

	client.AssertDatabaseHas("tasks", db.Values{
		"id":    task.ID,
		"title": "Final title",
		"state": models.TaskStatusDone,
	})
}

func TestTaskUpdateValidationAndNotFound(t *testing.T) {
	client := tests.New(t)
	active := client.Create(factories.Task.State(factories.Pending), func(m *models.Task) {
		m.Title = "Keep me"
	})
	deleted := client.Create(factories.Task.State(factories.Deleted))

	client.PatchJSON(client.Route("tasks.update", "task", &active), map[string]any{
		"title": "   ",
	}).AssertUnprocessable().AssertInvalid("title")

	client.PatchJSON(client.Route("tasks.update", "task", &active), map[string]any{
		"title": strings.Repeat("b", 256),
	}).AssertUnprocessable().AssertInvalid("title")

	client.PatchJSON(client.Route("tasks.update", "task", &active), map[string]any{
		"state": "archived",
	}).AssertUnprocessable().AssertInvalid("state")

	client.AssertDatabaseHas("tasks", db.Values{
		"id":    active.ID,
		"title": "Keep me",
		"state": models.TaskStatusPending,
	})

	client.PatchJSON("/tasks/999999", map[string]any{"title": "Missing"}).AssertNotFound()
	client.PatchJSON("/tasks/not-a-number", map[string]any{"title": "Invalid ID"}).AssertNotFound()
	client.PatchJSON(client.Route("tasks.update", "task", &deleted), map[string]any{
		"title": "Should fail on deleted task",
	}).AssertNotFound()
}

func TestTasksCanBeSoftDeleted(t *testing.T) {
	client := tests.New(t)
	client.Freeze()
	task := client.Create(factories.Task, func(m *models.Task) {
		m.Title = "Delete me"
	})

	client.Delete(client.Route("tasks.destroy", "task", &task)).
		AssertRedirectToRoute("tasks.index")

	stored, err := model.Find[models.Task](client.Context(), task.ID)
	if err != nil {
		t.Fatalf("expected soft-deleted task row to remain in database: %v", err)
	}
	if stored.DeletedAt == nil {
		t.Fatal("expected deleted_at to be set after soft delete")
	}
	wantDeletedAt := client.Now().UTC().Truncate(time.Microsecond)
	if !stored.DeletedAt.Equal(wantDeletedAt) {
		t.Errorf("deleted_at = %v, want %v", stored.DeletedAt, wantDeletedAt)
	}

	client.Get("/").
		AssertOK().
		AssertInertia("Tasks/Index").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("tasks", 0).Etc()
		})

	client.Delete(client.Route("tasks.destroy", "task", &task)).AssertNotFound()
	client.Delete("/tasks/999999").AssertNotFound()
}

func TestSoftDeletedTaskCanBeRestored(t *testing.T) {
	client := tests.New(t)
	deleted := client.Create(factories.Task.State(factories.Deleted), func(m *models.Task) {
		m.Title = "Recoverable task"
	})

	client.Post(client.Route("tasks.restore", "task", &deleted), nil).
		AssertRedirectToRoute("tasks.index")

	client.AssertDatabaseHas("tasks", db.Values{
		"id":         deleted.ID,
		"deleted_at": nil,
	})

	client.Get("/").
		AssertOK().
		AssertProp("tasks.0.id", deleted.ID).
		AssertProp("tasks.0.title", "Recoverable task")

	// Restoring an already-active task remains idempotent.
	client.Post(client.Route("tasks.restore", "task", &deleted), nil).
		AssertRedirectToRoute("tasks.index")

	client.Post("/tasks/999999/restore", nil).AssertNotFound()
}

func TestCompletedTasksCanBeCleared(t *testing.T) {
	client := tests.New(t)
	client.Freeze()
	olderDeleteTime := client.Now().Add(-24 * time.Hour).UTC().Truncate(time.Microsecond)

	pendingTask := client.Create(factories.Task.State(factories.Pending))
	inProgressTask := client.Create(factories.Task.State(factories.InProgress))
	doneOne := client.Create(factories.Task.State(factories.Done))
	doneTwo := client.Create(factories.Task.State(factories.Done))
	alreadyDeleted := client.Create(factories.Task.State(factories.Done), func(m *models.Task) {
		m.DeletedAt = &olderDeleteTime
	})

	client.Travel(2 * time.Hour)
	clearTime := client.Now().UTC().Truncate(time.Microsecond)

	client.Delete(client.Route("tasks.completed.destroy")).
		AssertRedirectToRoute("tasks.index")

	client.AssertDatabaseHas("tasks", db.Values{"id": pendingTask.ID, "deleted_at": nil})
	client.AssertDatabaseHas("tasks", db.Values{"id": inProgressTask.ID, "deleted_at": nil})

	for _, id := range []int64{doneOne.ID, doneTwo.ID} {
		cleared, err := model.Find[models.Task](client.Context(), id)
		if err != nil {
			t.Fatalf("finding cleared task %d: %v", id, err)
		}
		if cleared.DeletedAt == nil || !cleared.DeletedAt.Equal(clearTime) {
			t.Errorf("task %d deleted_at = %v, want %v", id, cleared.DeletedAt, clearTime)
		}
	}

	untouched, err := model.Find[models.Task](client.Context(), alreadyDeleted.ID)
	if err != nil {
		t.Fatal(err)
	}
	if untouched.DeletedAt == nil || !untouched.DeletedAt.Equal(olderDeleteTime) {
		t.Errorf("already-deleted task deleted_at = %v, want %v", untouched.DeletedAt, olderDeleteTime)
	}

	// Clearing again with no active completed tasks still succeeds cleanly.
	client.Delete(client.Route("tasks.completed.destroy")).
		AssertRedirectToRoute("tasks.index")
}

func TestSoftDeletedTasksCanBeBatchRestored(t *testing.T) {
	client := tests.New(t)
	firstDeleted := client.Create(factories.Task.State(factories.Deleted))
	secondDeleted := client.Create(factories.Task.State(factories.Deleted))
	keptDeleted := client.Create(factories.Task.State(factories.Deleted))
	active := client.Create(factories.Task.State(factories.Pending))

	client.PostJSON(client.Route("tasks.restore-batch"), map[string]any{
		"ids": []int64{firstDeleted.ID, secondDeleted.ID, 999999},
	}).AssertRedirectToRoute("tasks.index")

	client.AssertDatabaseHas("tasks", db.Values{"id": firstDeleted.ID, "deleted_at": nil})
	client.AssertDatabaseHas("tasks", db.Values{"id": secondDeleted.ID, "deleted_at": nil})
	client.AssertDatabaseHas("tasks", db.Values{"id": active.ID, "deleted_at": nil})

	stillDeleted, err := model.Find[models.Task](client.Context(), keptDeleted.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stillDeleted.DeletedAt == nil {
		t.Error("expected unselected soft-deleted task to remain deleted")
	}
}

func TestBatchRestoreValidatesIDs(t *testing.T) {
	client := tests.New(t)

	client.PostJSON(client.Route("tasks.restore-batch"), map[string]any{}).
		AssertUnprocessable().
		AssertInvalid("ids")

	client.PostJSON(client.Route("tasks.restore-batch"), map[string]any{
		"ids": []int64{},
	}).AssertUnprocessable().AssertInvalid("ids")

	client.PostJSON(client.Route("tasks.restore-batch"), map[string]any{
		"ids": []int64{0},
	}).AssertUnprocessable().AssertInvalid("ids.0")
}
