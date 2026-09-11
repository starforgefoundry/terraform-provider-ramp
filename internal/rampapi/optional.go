package rampapi

import "encoding/json"

// Optional models a PATCH field with three states: absent from the request
// body, present with a value, or present and explicitly null. Pair it with
// the `omitzero` JSON tag so absent fields never reach the wire.
type Optional[T any] struct {
	set   bool
	value *T
}

// Value marks the field for update with v.
func Value[T any](v T) Optional[T] {
	return Optional[T]{set: true, value: &v}
}

// Null marks the field for update with an explicit JSON null.
func Null[T any]() Optional[T] {
	return Optional[T]{set: true}
}

// IsZero reports whether the field should be omitted; encoding/json calls it
// for fields tagged `omitzero`.
func (o Optional[T]) IsZero() bool {
	return !o.set
}

func (o Optional[T]) MarshalJSON() ([]byte, error) {
	if o.value == nil {
		return []byte("null"), nil
	}
	return json.Marshal(o.value)
}
