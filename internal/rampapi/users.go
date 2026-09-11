package rampapi

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// User roles Ramp accepts on create and update. Ramp also reports
// UNBUNDLED_* roles on read for businesses on the unbundled plan.
const (
	RoleAuditor            = "AUDITOR"
	RoleBusinessAdmin      = "BUSINESS_ADMIN"
	RoleBusinessBookkeeper = "BUSINESS_BOOKKEEPER"
	RoleBusinessOwner      = "BUSINESS_OWNER"
	RoleBusinessUser       = "BUSINESS_USER"
	RoleGuestUser          = "GUEST_USER"
	RoleITAdmin            = "IT_ADMIN"
)

// User statuses Ramp reports on read.
const (
	StatusInviteExpired = "INVITE_EXPIRED"
	StatusInvitePending = "INVITE_PENDING"
	StatusActive        = "USER_ACTIVE"
	StatusDraft         = "USER_DRAFT"
	StatusInactive      = "USER_INACTIVE"
	StatusOnboarding    = "USER_ONBOARDING"
	StatusSuspended     = "USER_SUSPENDED"
)

const (
	deferredPollInterval = 2 * time.Second
	deferredPollTimeout  = 5 * time.Minute
	listPageSize         = 100
)

// User is a person in Ramp.
type User struct {
	ID                        string            `json:"id"`
	Email                     string            `json:"email"`
	FirstName                 string            `json:"first_name"`
	LastName                  string            `json:"last_name"`
	Role                      string            `json:"role"`
	Status                    string            `json:"status"`
	IsManager                 bool              `json:"is_manager"`
	BusinessID                *string           `json:"business_id"`
	DepartmentID              *string           `json:"department_id"`
	LocationID                *string           `json:"location_id"`
	ManagerID                 *string           `json:"manager_id"`
	EntityID                  *string           `json:"entity_id"`
	EmployeeID                *string           `json:"employee_id"`
	Phone                     *string           `json:"phone"`
	ScheduledDeactivationDate *string           `json:"scheduled_deactivation_date"`
	ScheduledInvitationDate   *string           `json:"scheduled_invitation_date"`
	CustomFields              []UserCustomField `json:"custom_fields"`
}

// UserCustomField is a business-defined attribute attached to a user. Ramp
// exposes these read-only over the Developer API.
type UserCustomField struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// UserCreate is the invite payload for POST /users/deferred.
type UserCreate struct {
	Email                     string  `json:"email"`
	FirstName                 string  `json:"first_name"`
	LastName                  string  `json:"last_name"`
	Role                      string  `json:"role"`
	IdempotencyKey            string  `json:"idempotency_key"`
	DepartmentID              *string `json:"department_id,omitempty"`
	LocationID                *string `json:"location_id,omitempty"`
	DirectManagerID           *string `json:"direct_manager_id,omitempty"`
	IsManager                 *bool   `json:"is_manager,omitempty"`
	IsDraft                   *bool   `json:"is_draft,omitempty"`
	ScheduledDeactivationDate *string `json:"scheduled_deactivation_date,omitempty"`
}

// UserUpdate is the PATCH payload. Every field is optional; a field left
// unset is not sent, and Null() sends an explicit null where Ramp allows it.
type UserUpdate struct {
	FirstName                 Optional[string] `json:"first_name,omitzero"`
	LastName                  Optional[string] `json:"last_name,omitzero"`
	Role                      Optional[string] `json:"role,omitzero"`
	DepartmentID              Optional[string] `json:"department_id,omitzero"`
	LocationID                Optional[string] `json:"location_id,omitzero"`
	DirectManagerID           Optional[string] `json:"direct_manager_id,omitzero"`
	IsManager                 Optional[bool]   `json:"is_manager,omitzero"`
	ScheduledDeactivationDate Optional[string] `json:"scheduled_deactivation_date,omitzero"`
}

// IsEmpty reports whether the patch would send an empty body, which Ramp
// rejects. Callers skip the request instead.
func (u UserUpdate) IsEmpty() bool {
	return u.FirstName.IsZero() && u.LastName.IsZero() && u.Role.IsZero() &&
		u.DepartmentID.IsZero() && u.LocationID.IsZero() && u.DirectManagerID.IsZero() &&
		u.IsManager.IsZero() && u.ScheduledDeactivationDate.IsZero()
}

// GetUser fetches one user by Ramp ID.
func (c *Client) GetUser(ctx context.Context, id string) (*User, error) {
	var user User
	err := c.do(ctx, request{
		method: http.MethodGet,
		path:   apiPrefix + "/users/" + url.PathEscape(id),
		out:    &user,
	})
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// FindUserByEmail returns the live user with the given email, or ErrNotFound.
//
// A Ramp business can hold several records for one address -- abandoned
// invites linger as suspended users -- so suspended records are skipped, and
// an email that still resolves to more than one record is an error rather
// than a coin flip.
func (c *Client) FindUserByEmail(ctx context.Context, email string) (*User, error) {
	users, err := c.ListUsers(ctx, url.Values{"email": {email}})
	if err != nil {
		return nil, err
	}

	var matches []User
	for _, user := range users {
		if strings.EqualFold(user.Email, email) && user.Status != StatusSuspended {
			matches = append(matches, user)
		}
	}

	switch len(matches) {
	case 0:
		return nil, ErrNotFound
	case 1:
		return &matches[0], nil
	default:
		ids := make([]string, 0, len(matches))
		for _, user := range matches {
			ids = append(ids, user.ID+" ("+user.Status+")")
		}
		return nil, fmt.Errorf("ramp: %s matches %d users: %s; reference one by id instead",
			email, len(matches), strings.Join(ids, ", "))
	}
}

// ListUsers walks every page of GET /users with the given filters.
func (c *Client) ListUsers(ctx context.Context, filters url.Values) ([]User, error) {
	query := url.Values{}
	for key, values := range filters {
		query[key] = values
	}
	query.Set("page_size", fmt.Sprint(listPageSize))

	var all []User
	for {
		var page struct {
			Data []User `json:"data"`
			Page struct {
				Next *string `json:"next"`
			} `json:"page"`
		}
		if err := c.do(ctx, request{
			method: http.MethodGet,
			path:   apiPrefix + "/users",
			query:  query,
			out:    &page,
		}); err != nil {
			return nil, err
		}

		all = append(all, page.Data...)
		next, err := nextPageQuery(page.Page.Next)
		if err != nil {
			return nil, err
		}
		if next == nil {
			return all, nil
		}
		query = next
	}
}

// CreateUser sends the invite and waits for Ramp's deferred task to finish,
// returning the new user's ID.
func (c *Client) CreateUser(ctx context.Context, payload UserCreate) (string, error) {
	if payload.IdempotencyKey == "" {
		key, err := newUUID()
		if err != nil {
			return "", err
		}
		payload.IdempotencyKey = key
	}

	var task struct {
		ID string `json:"id"`
	}
	if err := c.do(ctx, request{
		method: http.MethodPost,
		path:   apiPrefix + "/users/deferred",
		body:   payload,
		out:    &task,
	}); err != nil {
		return "", err
	}

	return c.awaitUserTask(ctx, task.ID)
}

func (c *Client) awaitUserTask(ctx context.Context, taskID string) (string, error) {
	deadline := time.Now().Add(deferredPollTimeout)
	for {
		var status struct {
			Status string `json:"status"`
			Data   struct {
				UserID string `json:"user_id"`
				Error  string `json:"error"`
			} `json:"data"`
		}
		if err := c.do(ctx, request{
			method: http.MethodGet,
			path:   apiPrefix + "/users/deferred/status/" + url.PathEscape(taskID),
			out:    &status,
		}); err != nil {
			return "", err
		}

		switch status.Status {
		case "SUCCESS":
			if status.Data.UserID == "" {
				return "", fmt.Errorf("ramp: deferred task %s succeeded without a user id", taskID)
			}
			return status.Data.UserID, nil
		case "ERROR":
			return "", fmt.Errorf("ramp: user invite failed: %s", status.Data.Error)
		}

		if time.Now().After(deadline) {
			return "", fmt.Errorf("ramp: timed out after %s waiting on user invite task %s (last status %q)",
				deferredPollTimeout, taskID, status.Status)
		}
		if err := sleep(ctx, deferredPollInterval); err != nil {
			return "", err
		}
	}
}

// UpdateUser applies a partial update. An empty patch is a no-op.
func (c *Client) UpdateUser(ctx context.Context, id string, payload UserUpdate) error {
	if payload.IsEmpty() {
		return nil
	}
	return c.do(ctx, request{
		method: http.MethodPatch,
		path:   apiPrefix + "/users/" + url.PathEscape(id),
		body:   payload,
	})
}

// DeactivateUser offboards a user. Ramp has no hard delete.
func (c *Client) DeactivateUser(ctx context.Context, id string) error {
	return c.do(ctx, request{
		method: http.MethodPatch,
		path:   apiPrefix + "/users/" + url.PathEscape(id) + "/deactivate",
	})
}

// ReactivateUser brings a deactivated user back.
func (c *Client) ReactivateUser(ctx context.Context, id string) error {
	return c.do(ctx, request{
		method: http.MethodPatch,
		path:   apiPrefix + "/users/" + url.PathEscape(id) + "/reactivate",
	})
}

// SendUserInvite publishes a draft user's invite immediately.
func (c *Client) SendUserInvite(ctx context.Context, id string) error {
	return c.do(ctx, request{
		method: http.MethodPost,
		path:   apiPrefix + "/users/" + url.PathEscape(id) + "/invite",
		body:   map[string]string{"action": "SEND_NOW"},
	})
}

// nextPageQuery extracts the query string of Ramp's absolute `page.next`
// URL. A nil result means the last page has been read.
func nextPageQuery(next *string) (url.Values, error) {
	if next == nil || *next == "" {
		return nil, nil
	}
	parsed, err := url.Parse(*next)
	if err != nil {
		return nil, fmt.Errorf("ramp: unparseable pagination cursor %q: %w", *next, err)
	}
	return parsed.Query(), nil
}

func newUUID() (string, error) {
	var buf [16]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "", fmt.Errorf("ramp: generating idempotency key: %w", err)
	}
	buf[6] = (buf[6] & 0x0f) | 0x40
	buf[8] = (buf[8] & 0x3f) | 0x80

	encoded := hex.EncodeToString(buf[:])
	return encoded[0:8] + "-" + encoded[8:12] + "-" + encoded[12:16] + "-" + encoded[16:20] + "-" + encoded[20:], nil
}
