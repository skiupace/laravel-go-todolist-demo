package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/event"

	"app/events"
	"app/listeners"
	"app/models"
	"app/tests"
)

func TestHealthEndpointReturnsOK(t *testing.T) {
	client := tests.New(t)

	client.Get("/up").AssertOK()
}

func TestUnknownWebRoutesRenderInertiaNotFoundError(t *testing.T) {
	client := tests.New(t)

	client.Get("/this-route-does-not-exist").
		AssertNotFound().
		AssertInertia("Error").
		AssertProp("error.status", 404)
}

func TestInspireCommandOutputsAQuote(t *testing.T) {
	client := tests.New(t)

	res := client.Command("inspire").AssertSuccessful()
	if res.Stdout == "" {
		t.Error("expected inspire command to write a quote to stdout")
	}
}

func TestExampleListenerHandlesExampleEvent(t *testing.T) {
	client := tests.New(t)

	if err := event.Dispatch(client.Context(), events.ExampleEvent{ID: 42}); err != nil {
		t.Fatalf("dispatching ExampleEvent: %v", err)
	}

	if err := listeners.HandleExample(client.Context(), events.ExampleEvent{ID: 7}); err != nil {
		t.Fatalf("HandleExample returned error: %v", err)
	}
}

func TestDatabaseAndTasksSeedersPopulateRecords(t *testing.T) {
	client := tests.New(t)

	client.Seed("database", "tasks")

	client.AssertDatabaseHas("users", db.Values{
		"name":  "Test User",
		"email": "test@example.com",
	})
	client.AssertDatabaseCount("tasks", 3)
	client.AssertDatabaseHas("tasks", db.Values{"state": models.TaskStatusDone})
	client.AssertDatabaseHas("tasks", db.Values{"state": models.TaskStatusInProgress})
	client.AssertDatabaseHas("tasks", db.Values{"state": models.TaskStatusPending})
}
