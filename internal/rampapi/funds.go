package rampapi

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"slices"
)

// FundIntervals are the periods over which Ramp resets a fund's limit.
var FundIntervals = []string{"ANNUAL", "DAILY", "MONTHLY", "QUARTERLY", "TERTIARY", "TOTAL", "WEEKLY", "YEARLY"}

// Fund states in which nobody can spend again.
const (
	FundStateArchived   = "ARCHIVED"
	FundStateTerminated = "TERMINATED"
)

const (
	fundRoleOwner = "OWNER"

	fundsPath            = apiPrefix + "/funds"
	idempotencyKeyHeader = "X-Idempotency-Key"
)

// Money is an amount in the smallest unit of its currency.
type Money struct {
	Amount       int64  `json:"amount"`
	CurrencyCode string `json:"currency_code"`
}

// Fund is a budget that its members can spend from.
type Fund struct {
	ID                   string            `json:"id"`
	DisplayName          string            `json:"display_name"`
	State                string            `json:"state"`
	IsShareable          bool              `json:"is_shareable"`
	SpendProgramID       *string           `json:"spend_program_id"`
	Members              []FundMember      `json:"members"`
	PermittedSpendTypes  FundSpendTypes    `json:"permitted_spend_types"`
	SpendingRestrictions *FundRestrictions `json:"spending_restrictions"`
}

// IsClosed reports whether the fund can never be spent from again.
func (f Fund) IsClosed() bool {
	return f.State == FundStateArchived || f.State == FundStateTerminated
}

// FundMember is a user who can spend from a fund.
type FundMember struct {
	UserID string `json:"user_id"`
}

// FundSpendTypes is the read shape of the ways to spend from a fund.
type FundSpendTypes struct {
	PhysicalCard   bool `json:"physical_card_enabled"`
	VirtualCard    bool `json:"virtual_card_enabled"`
	Reimbursements bool `json:"reimbursements_enabled"`
}

// FundRestrictions is the read shape of a fund's limit.
type FundRestrictions struct {
	Interval string `json:"interval"`
	Limit    *Money `json:"limit"`
}

// FundSpendTypesWrite is FundSpendTypes under the names Ramp accepts on write.
type FundSpendTypesWrite struct {
	PhysicalCard   bool `json:"physical_card"`
	VirtualCard    bool `json:"virtual_card"`
	Reimbursements bool `json:"reimbursements"`
}

// FundRestrictionsWrite sets a fund's limit. Ramp merges it on update, so
// restrictions that it does not name keep their values.
type FundRestrictionsWrite struct {
	Interval string `json:"interval"`
	Limit    Money  `json:"limit"`
}

// FundCreate is the payload for POST /funds.
type FundCreate struct {
	UserID               string                `json:"user_id"`
	DisplayName          string                `json:"display_name"`
	IsShareable          bool                  `json:"is_shareable"`
	SpendProgramID       *string               `json:"spend_program_id,omitempty"`
	PermittedSpendTypes  FundSpendTypesWrite   `json:"permitted_spend_types"`
	SpendingRestrictions FundRestrictionsWrite `json:"spending_restrictions"`
}

// FundUpdate is the PATCH payload. A field left unset is not sent.
type FundUpdate struct {
	DisplayName          Optional[string]                `json:"display_name,omitzero"`
	IsShareable          Optional[bool]                  `json:"is_shareable,omitzero"`
	SpendProgramID       Optional[string]                `json:"spend_program_id,omitzero"`
	PermittedSpendTypes  Optional[FundSpendTypesWrite]   `json:"permitted_spend_types,omitzero"`
	SpendingRestrictions Optional[FundRestrictionsWrite] `json:"spending_restrictions,omitzero"`
}

// IsEmpty reports whether the patch would send an empty body.
func (u FundUpdate) IsEmpty() bool {
	return u.DisplayName.IsZero() && u.IsShareable.IsZero() && u.SpendProgramID.IsZero() &&
		u.PermittedSpendTypes.IsZero() && u.SpendingRestrictions.IsZero()
}

// GetFund fetches one fund by ID.
func (c *Client) GetFund(ctx context.Context, id string) (*Fund, error) {
	var fund Fund
	if err := c.do(ctx, request{method: http.MethodGet, path: fundPath(id), out: &fund}); err != nil {
		return nil, err
	}
	return &fund, nil
}

// FindFundOwner returns the user ID of a fund's owner, or ErrNotFound. Ramp
// does not report roles on the fund, so this asks for the funds each member owns.
func (c *Client) FindFundOwner(ctx context.Context, fund *Fund) (string, error) {
	for _, member := range fund.Members {
		owned, err := c.listFunds(ctx, url.Values{"user_id": {member.UserID}, "member_roles": {fundRoleOwner}})
		if err != nil {
			return "", err
		}
		if slices.ContainsFunc(owned, func(f Fund) bool { return f.ID == fund.ID }) {
			return member.UserID, nil
		}
	}
	return "", ErrNotFound
}

func (c *Client) listFunds(ctx context.Context, query url.Values) ([]Fund, error) {
	query.Set("page_size", fmt.Sprint(listPageSize))

	var all []Fund
	for query != nil {
		var page struct {
			Data []Fund `json:"data"`
			Page struct {
				Next *string `json:"next"`
			} `json:"page"`
		}
		if err := c.do(ctx, request{method: http.MethodGet, path: fundsPath, query: query, out: &page}); err != nil {
			return nil, err
		}
		all = append(all, page.Data...)

		next, err := nextPageQuery(page.Page.Next)
		if err != nil {
			return nil, err
		}
		query = next
	}
	return all, nil
}

// CreateFund creates a fund. The idempotency key makes a retry safe.
func (c *Client) CreateFund(ctx context.Context, payload FundCreate) (*Fund, error) {
	key, err := newUUID()
	if err != nil {
		return nil, err
	}
	var fund Fund
	if err := c.do(ctx, request{
		method:  http.MethodPost,
		path:    fundsPath,
		headers: map[string]string{idempotencyKeyHeader: key},
		body:    payload,
		out:     &fund,
	}); err != nil {
		return nil, err
	}
	return &fund, nil
}

// UpdateFund applies a partial update. An empty patch is a no-op.
func (c *Client) UpdateFund(ctx context.Context, id string, payload FundUpdate) error {
	if payload.IsEmpty() {
		return nil
	}
	return c.do(ctx, request{method: http.MethodPatch, path: fundPath(id), body: payload})
}

// AddFundMembers lets more users spend from a fund.
func (c *Client) AddFundMembers(ctx context.Context, id string, userIDs []string) error {
	return c.changeFundMembers(ctx, http.MethodPost, id, userIDs)
}

// RemoveFundMembers stops users from spending from a fund.
func (c *Client) RemoveFundMembers(ctx context.Context, id string, userIDs []string) error {
	return c.changeFundMembers(ctx, http.MethodDelete, id, userIDs)
}

func (c *Client) changeFundMembers(ctx context.Context, method, id string, userIDs []string) error {
	if len(userIDs) == 0 {
		return nil
	}
	return c.do(ctx, request{
		method: method,
		path:   fundPath(id) + "/members",
		body:   map[string][]string{"user_ids": userIDs},
	})
}

// TerminateFund closes a fund permanently.
func (c *Client) TerminateFund(ctx context.Context, id string) error {
	return c.do(ctx, request{method: http.MethodDelete, path: fundPath(id)})
}

func fundPath(id string) string {
	return fundsPath + "/" + url.PathEscape(id)
}
