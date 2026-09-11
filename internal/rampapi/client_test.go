package rampapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

// fakeRamp serves the token endpoint plus whatever handler the test needs.
func fakeRamp(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()

	mux := http.NewServeMux()
	mux.HandleFunc("/developer/v1/token", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"access_token":"test-token","token_type":"Bearer","expires_in":3600}`)
	})
	mux.HandleFunc("/", handler)

	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	client, err := New(Config{
		ClientID:     "id",
		ClientSecret: "secret",
		BaseURL:      server.URL,
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return client
}

func TestListUsersFollowsPagination(t *testing.T) {
	var seenStarts []string
	client := fakeRamp(t, func(w http.ResponseWriter, r *http.Request) {
		seenStarts = append(seenStarts, r.URL.Query().Get("start"))
		w.Header().Set("Content-Type", "application/json")

		if r.URL.Query().Get("start") == "" {
			fmt.Fprintf(w, `{"data":[{"id":"1"}],"page":{"next":"https://api.ramp.com/developer/v1/users?start=1&page_size=100"}}`)
			return
		}
		fmt.Fprint(w, `{"data":[{"id":"2"}],"page":{"next":null}}`)
	})

	users, err := client.ListUsers(context.Background(), nil)
	if err != nil {
		t.Fatalf("ListUsers: %v", err)
	}
	if len(users) != 2 || users[0].ID != "1" || users[1].ID != "2" {
		t.Fatalf("got %+v, want both pages", users)
	}
	if len(seenStarts) != 2 || seenStarts[1] != "1" {
		t.Errorf("cursor not carried into the second request: %v", seenStarts)
	}
}

func TestCreateUserWaitsForDeferredTask(t *testing.T) {
	polls := 0
	client := fakeRamp(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/developer/v1/users/deferred":
			var payload map[string]any
			json.NewDecoder(r.Body).Decode(&payload)
			if payload["idempotency_key"] == "" || payload["idempotency_key"] == nil {
				t.Error("invite sent without an idempotency key")
			}
			w.WriteHeader(http.StatusCreated)
			fmt.Fprint(w, `{"id":"task-1"}`)
		case "/developer/v1/users/deferred/status/task-1":
			polls++
			if polls == 1 {
				fmt.Fprint(w, `{"status":"IN_PROGRESS"}`)
				return
			}
			fmt.Fprint(w, `{"status":"SUCCESS","data":{"user_id":"user-1"}}`)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
		}
	})

	id, err := client.CreateUser(context.Background(), UserCreate{Email: "a@b.com"})
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	if id != "user-1" {
		t.Errorf("got user id %q, want user-1", id)
	}
}

func TestCreateUserSurfacesTaskError(t *testing.T) {
	client := fakeRamp(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/developer/v1/users/deferred" {
			w.WriteHeader(http.StatusCreated)
			fmt.Fprint(w, `{"id":"task-1"}`)
			return
		}
		fmt.Fprint(w, `{"status":"ERROR","data":{"error":"email already in use"}}`)
	})

	if _, err := client.CreateUser(context.Background(), UserCreate{Email: "a@b.com"}); err == nil {
		t.Fatal("expected the task error to surface")
	} else if got := err.Error(); got != "ramp: user invite failed: email already in use" {
		t.Errorf("got %q", got)
	}
}

func TestGetUserMapsNotFound(t *testing.T) {
	client := fakeRamp(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})

	_, err := client.GetUser(context.Background(), "missing")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("got %v, want ErrNotFound", err)
	}
}

func TestErrorsQuoteRampsStructuredPayload(t *testing.T) {
	client := fakeRamp(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, `{"error_v2":{"error_code":"INVALID_ROLE","error_id":"deadbeef","message":"role is not invitable","additional_info":{},"notes":null}}`)
	})

	err := client.DeactivateUser(context.Background(), "user-1")
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("got %T, want *APIError", err)
	}
	if apiErr.Code != "INVALID_ROLE" || apiErr.Message != "role is not invitable" || apiErr.ErrorID != "deadbeef" {
		t.Errorf("payload not parsed: %+v", apiErr)
	}
}

func TestUpdateUserSkipsEmptyPatch(t *testing.T) {
	client := fakeRamp(t, func(_ http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected request to %s", r.URL.Path)
	})

	if err := client.UpdateUser(context.Background(), "user-1", UserUpdate{}); err != nil {
		t.Fatalf("UpdateUser: %v", err)
	}
}

func TestFindUserByEmailSkipsSuspendedDuplicates(t *testing.T) {
	client := fakeRamp(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"data":[
			{"id":"old","email":"ann@example.com","status":"USER_SUSPENDED"},
			{"id":"live","email":"Ann@example.com","status":"USER_ACTIVE"}
		],"page":{"next":null}}`)
	})

	user, err := client.FindUserByEmail(context.Background(), "ann@example.com")
	if err != nil {
		t.Fatalf("FindUserByEmail: %v", err)
	}
	if user.ID != "live" {
		t.Errorf("got %q, want the live record", user.ID)
	}
}

func TestFindUserByEmailRefusesToGuessBetweenLiveDuplicates(t *testing.T) {
	client := fakeRamp(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"data":[
			{"id":"a","email":"ann@example.com","status":"USER_ACTIVE"},
			{"id":"b","email":"ann@example.com","status":"USER_INACTIVE"}
		],"page":{"next":null}}`)
	})

	if _, err := client.FindUserByEmail(context.Background(), "ann@example.com"); err == nil {
		t.Fatal("expected an ambiguity error")
	}
}
