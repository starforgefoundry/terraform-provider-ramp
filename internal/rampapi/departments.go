package rampapi

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// Department groups users for reporting and policy.
type Department struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// GetDepartment fetches one department by ID.
func (c *Client) GetDepartment(ctx context.Context, id string) (*Department, error) {
	var department Department
	err := c.do(ctx, request{
		method: http.MethodGet,
		path:   apiPrefix + "/departments/" + url.PathEscape(id),
		out:    &department,
	})
	if err != nil {
		return nil, err
	}
	return &department, nil
}

// ListDepartments walks every page of GET /departments.
func (c *Client) ListDepartments(ctx context.Context) ([]Department, error) {
	query := url.Values{"page_size": {fmt.Sprint(listPageSize)}}

	var all []Department
	for {
		var page struct {
			Data []Department `json:"data"`
			Page struct {
				Next *string `json:"next"`
			} `json:"page"`
		}
		if err := c.do(ctx, request{
			method: http.MethodGet,
			path:   apiPrefix + "/departments",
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

// FindDepartmentByName returns the department with the given name, or
// ErrNotFound. Ramp has no name filter, so this walks the full list.
func (c *Client) FindDepartmentByName(ctx context.Context, name string) (*Department, error) {
	departments, err := c.ListDepartments(ctx)
	if err != nil {
		return nil, err
	}
	for _, department := range departments {
		if strings.EqualFold(department.Name, name) {
			found := department
			return &found, nil
		}
	}
	return nil, ErrNotFound
}

// CreateDepartment creates a department and returns it.
func (c *Client) CreateDepartment(ctx context.Context, name string) (*Department, error) {
	var department Department
	err := c.do(ctx, request{
		method: http.MethodPost,
		path:   apiPrefix + "/departments",
		body:   map[string]string{"name": name},
		out:    &department,
	})
	if err != nil {
		return nil, err
	}
	return &department, nil
}

// RenameDepartment updates a department's name.
func (c *Client) RenameDepartment(ctx context.Context, id, name string) error {
	return c.do(ctx, request{
		method: http.MethodPatch,
		path:   apiPrefix + "/departments/" + url.PathEscape(id),
		body:   map[string]string{"name": name},
	})
}
