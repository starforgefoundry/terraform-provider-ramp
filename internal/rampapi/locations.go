package rampapi

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// Location is a physical site users can be assigned to.
type Location struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	EntityID *string `json:"entity_id"`
}

// LocationWrite is the create/update payload for a location.
type LocationWrite struct {
	Name     string  `json:"name,omitempty"`
	EntityID *string `json:"entity_id,omitempty"`
}

// GetLocation fetches one location by ID.
func (c *Client) GetLocation(ctx context.Context, id string) (*Location, error) {
	var location Location
	err := c.do(ctx, request{
		method: http.MethodGet,
		path:   apiPrefix + "/locations/" + url.PathEscape(id),
		out:    &location,
	})
	if err != nil {
		return nil, err
	}
	return &location, nil
}

// ListLocations walks every page of GET /locations.
func (c *Client) ListLocations(ctx context.Context) ([]Location, error) {
	query := url.Values{"page_size": {fmt.Sprint(listPageSize)}}

	var all []Location
	for {
		var page struct {
			Data []Location `json:"data"`
			Page struct {
				Next *string `json:"next"`
			} `json:"page"`
		}
		if err := c.do(ctx, request{
			method: http.MethodGet,
			path:   apiPrefix + "/locations",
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

// FindLocationByName returns the location with the given name, or
// ErrNotFound. Ramp has no name filter, so this walks the full list.
func (c *Client) FindLocationByName(ctx context.Context, name string) (*Location, error) {
	locations, err := c.ListLocations(ctx)
	if err != nil {
		return nil, err
	}
	for _, location := range locations {
		if strings.EqualFold(location.Name, name) {
			found := location
			return &found, nil
		}
	}
	return nil, ErrNotFound
}

// CreateLocation creates a location and returns it.
func (c *Client) CreateLocation(ctx context.Context, payload LocationWrite) (*Location, error) {
	var location Location
	err := c.do(ctx, request{
		method: http.MethodPost,
		path:   apiPrefix + "/locations",
		body:   payload,
		out:    &location,
	})
	if err != nil {
		return nil, err
	}
	return &location, nil
}

// UpdateLocation renames a location or moves it to another business entity.
func (c *Client) UpdateLocation(ctx context.Context, id string, payload LocationWrite) error {
	return c.do(ctx, request{
		method: http.MethodPatch,
		path:   apiPrefix + "/locations/" + url.PathEscape(id),
		body:   payload,
	})
}
