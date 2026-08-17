package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"

	"microgrid-dispatch/internal/domain"
)

// TestListTasksReturnsOnlyStoredTasks creates two tasks and checks that the
// listing endpoint returns exactly those two, sorted by id, with every field
// populated.
func TestListTasksReturnsOnlyStoredTasks(t *testing.T) {
	srv, _ := newServer(t)
	for _, id := range []string{"b1", "a1"} {
		rec := do(t, srv.Routes(), http.MethodPost, "/tasks", createTaskRequest{
			ID: id, Team: "team-1", Cabin: "cabin-A", PowerKW: 3,
			Deadline: "2099-01-01T00:00:00Z",
		})
		if rec.Code != http.StatusCreated {
			t.Fatalf("create %s: expected 201, got %d: %s", id, rec.Code, rec.Body.String())
		}
	}

	rec := do(t, srv.Routes(), http.MethodGet, "/tasks", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var tasks []domain.Task
	if err := json.Unmarshal(rec.Body.Bytes(), &tasks); err != nil {
		t.Fatalf("decode listing: %v (body %s)", err, rec.Body.String())
	}
	if len(tasks) != 2 {
		t.Fatalf("expected exactly 2 tasks in the listing, got %d: %s", len(tasks), rec.Body.String())
	}
	if tasks[0].ID != "a1" || tasks[1].ID != "b1" {
		t.Fatalf("expected ids [a1 b1] in order, got [%q %q]", tasks[0].ID, tasks[1].ID)
	}
	for i, task := range tasks {
		if task.ID == "" || task.Team == "" || task.Cabin == "" || task.Status == "" {
			t.Fatalf("listing entry %d is blank: %+v", i, task)
		}
		if task.PowerKW != 3 {
			t.Fatalf("listing entry %d has power_kw %v, want 3", i, task.PowerKW)
		}
	}
}

// TestListTasksMatchesSingleTaskFetch checks that every entry in the listing
// matches what the per-task endpoint reports for the same id.
func TestListTasksMatchesSingleTaskFetch(t *testing.T) {
	srv, _ := newServer(t)
	rec := do(t, srv.Routes(), http.MethodPost, "/tasks", createTaskRequest{
		ID: "only", Team: "team-2", Cabin: "cabin-B", PowerKW: 7.5,
		Deadline: "2099-01-01T00:00:00Z",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: expected 201, got %d: %s", rec.Code, rec.Body.String())
	}

	listRec := do(t, srv.Routes(), http.MethodGet, "/tasks", nil)
	var tasks []domain.Task
	if err := json.Unmarshal(listRec.Body.Bytes(), &tasks); err != nil {
		t.Fatalf("decode listing: %v (body %s)", err, listRec.Body.String())
	}
	if len(tasks) != 1 {
		t.Fatalf("expected exactly 1 task in the listing, got %d: %s", len(tasks), listRec.Body.String())
	}

	oneRec := do(t, srv.Routes(), http.MethodGet, "/tasks/only", nil)
	if oneRec.Code != http.StatusOK {
		t.Fatalf("fetch: expected 200, got %d: %s", oneRec.Code, oneRec.Body.String())
	}
	var one domain.Task
	if err := json.Unmarshal(oneRec.Body.Bytes(), &one); err != nil {
		t.Fatalf("decode task: %v", err)
	}
	if tasks[0].ID != one.ID || tasks[0].Team != one.Team || tasks[0].Status != one.Status {
		t.Fatalf("listing entry %+v does not match single fetch %+v", tasks[0], one)
	}
}
