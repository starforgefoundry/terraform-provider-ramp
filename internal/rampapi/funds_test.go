package rampapi

import (
	"context"
	"fmt"
	"net/http"
	"testing"
)

func TestCreateFundRetriesWithTheSameIdempotencyKey(t *testing.T) {
	var keys []string
	client := fakeRamp(t, func(w http.ResponseWriter, r *http.Request) {
		keys = append(keys, r.Header.Get(idempotencyKeyHeader))
		w.Header().Set("Content-Type", "application/json")
		if len(keys) == 1 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"id":"fund-1"}`)
	})

	fund, err := client.CreateFund(context.Background(), FundCreate{DisplayName: "Staff"})
	if err != nil {
		t.Fatalf("CreateFund: %v", err)
	}
	if fund.ID != "fund-1" {
		t.Errorf("got fund id %q, want fund-1", fund.ID)
	}
	if len(keys) != 2 || keys[0] == "" || keys[0] != keys[1] {
		t.Errorf("got idempotency keys %q, want one key sent twice", keys)
	}
}

func TestFindFundOwnerAsksEachMemberAcrossPages(t *testing.T) {
	client := fakeRamp(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		query := r.URL.Query()
		switch {
		case query.Get("start") == "2":
			fmt.Fprint(w, `{"data":[{"id":"fund-1"}],"page":{"next":null}}`)
		case query.Get("user_id") == "owner" && query.Get("member_roles") == "OWNER":
			fmt.Fprint(w, `{"data":[{"id":"other"}],"page":{"next":"https://api.ramp.com/developer/v1/funds?user_id=owner&start=2"}}`)
		default:
			fmt.Fprint(w, `{"data":[],"page":{"next":null}}`)
		}
	})

	fund := &Fund{ID: "fund-1", Members: []FundMember{{UserID: "member"}, {UserID: "owner"}}}
	owner, err := client.FindFundOwner(context.Background(), fund)
	if err != nil {
		t.Fatalf("FindFundOwner: %v", err)
	}
	if owner != "owner" {
		t.Errorf("got owner %q, want owner", owner)
	}
}
