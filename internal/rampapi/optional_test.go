package rampapi

import (
	"encoding/json"
	"testing"
)

func TestOptionalEncodesAbsentValueAndNull(t *testing.T) {
	body := struct {
		Absent Optional[string] `json:"absent,omitzero"`
		Set    Optional[string] `json:"set,omitzero"`
		Erased Optional[string] `json:"erased,omitzero"`
	}{
		Set:    Value("manager-id"),
		Erased: Null[string](),
	}

	encoded, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	want := `{"set":"manager-id","erased":null}`
	if string(encoded) != want {
		t.Errorf("got %s, want %s", encoded, want)
	}
}
