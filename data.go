// Copyright 2026 RelyChan Pte. Ltd
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package goutils

import (
	"reflect"
	"time"
	"uuid"
)

// IsZeroer abstracts an interface to check if the instance is zero.
type IsZeroer interface {
	IsZero() bool
}

// IsZeroPtr checks if the pointer is zero.
func IsZeroPtr[T any](ptr *T) bool {
	if ptr == nil {
		return true
	}

	return IsZero(*ptr)
}

// IsZero checks if the value is zero.
func IsZero[T any](value T) bool { //nolint:cyclop,funlen,gocyclo
	if any(value) == nil {
		return true
	}

	switch v := any(value).(type) {
	case map[string]string:
		return len(v) == 0
	case map[bool]any:
		return len(v) == 0
	case map[int]any:
		return len(v) == 0
	case map[int8]any:
		return len(v) == 0
	case map[int16]any:
		return len(v) == 0
	case map[int32]any:
		return len(v) == 0
	case map[int64]any:
		return len(v) == 0
	case map[uint]any:
		return len(v) == 0
	case map[uint8]any:
		return len(v) == 0
	case map[uint16]any:
		return len(v) == 0
	case map[uint32]any:
		return len(v) == 0
	case map[uint64]any:
		return len(v) == 0
	case map[float32]any:
		return len(v) == 0
	case map[float64]any:
		return len(v) == 0
	case map[complex64]any:
		return len(v) == 0
	case map[complex128]any:
		return len(v) == 0
	case map[string]any:
		return len(v) == 0
	case map[any]any:
		return len(v) == 0
	case []bool:
		return len(v) == 0
	case []string:
		return len(v) == 0
	case []int:
		return len(v) == 0
	case []int8:
		return len(v) == 0
	case []int16:
		return len(v) == 0
	case []int32:
		return len(v) == 0
	case []int64:
		return len(v) == 0
	case []uint:
		return len(v) == 0
	case []uint8:
		return len(v) == 0
	case []uint16:
		return len(v) == 0
	case []uint32:
		return len(v) == 0
	case []uint64:
		return len(v) == 0
	case []float32:
		return len(v) == 0
	case []float64:
		return len(v) == 0
	case []complex64:
		return len(v) == 0
	case []complex128:
		return len(v) == 0
	case []time.Time:
		return len(v) == 0
	case []time.Duration:
		return len(v) == 0
	case []uuid.UUID:
		return len(v) == 0
	case []any:
		return len(v) == 0
	case time.Duration:
		return v == 0
	case Duration:
		return v == 0
	case Slug:
		return v == ""
	case IsZeroer:
		return v.IsZero()
	default:
		reflectValue := reflect.ValueOf(value)

		return isZeroReflection(reflectValue)
	}
}

// IsNil safely checks if a value is nil.
func IsNil(value any) bool {
	if value == nil {
		return true
	}

	v := reflect.ValueOf(value)
	// Check for all kinds that can be nil
	switch v.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return v.IsNil()
	default:
		return false
	}
}

// Clone returns a deep copy of the maps, slices and arrays in value, including those held in
// interface values, so the copy can be mutated without affecting the original.
// Nil maps and slices stay nil, and named types are preserved. Cloned slices have a capacity
// equal to their length.
//
// Clone does not traverse pointers, structs, channels or functions: they are copied as-is, so
// any maps or slices reachable through them are shared with the original. Map keys are not
// cloned. Value must not contain cycles (a map or slice that contains itself, directly or
// through interface values), otherwise Clone recurses until the stack overflows.
func Clone[T any](value T) T {
	// Scalars, structs, pointers and other non-collection types need no copy. Checking the static
	// type first avoids boxing value into an interface.
	if !isCloneableKind(reflect.TypeFor[T]().Kind()) {
		return value
	}

	result, ok := cloneAny(value).(T)
	if !ok {
		// Only reached when T is an interface type and value is nil: there is nothing to copy.
		return value
	}

	return result
}

// cloneAny deep-copies value. The JSON-like shapes map[string]any and []any are copied with
// plain loops; other maps, slices and arrays go through reflection.
func cloneAny(value any) any {
	switch typedValue := value.(type) {
	case map[string]any:
		if typedValue == nil {
			return typedValue
		}

		result := make(map[string]any, len(typedValue))

		for key, item := range typedValue {
			result[key] = cloneAny(item)
		}

		return result
	case []any:
		if typedValue == nil {
			return typedValue
		}

		result := make([]any, len(typedValue))

		for i, item := range typedValue {
			result[i] = cloneAny(item)
		}

		return result
	default:
		if value == nil || !isCloneableKind(reflect.TypeOf(value).Kind()) {
			return value
		}

		return cloneReflectValue(reflect.ValueOf(value)).Interface()
	}
}

// isCloneableKind reports whether values of the kind may hold maps or slices that Clone copies.
func isCloneableKind(kind reflect.Kind) bool {
	switch kind {
	case reflect.Interface, reflect.Map, reflect.Slice, reflect.Array:
		return true
	default:
		return false
	}
}

func cloneReflectValue(rv reflect.Value) reflect.Value {
	switch rv.Kind() {
	case reflect.Interface:
		if rv.IsNil() || !isCloneableKind(rv.Elem().Kind()) {
			return rv
		}

		result := reflect.New(rv.Type()).Elem()
		result.Set(reflect.ValueOf(cloneAny(rv.Interface())))

		return result
	case reflect.Map:
		if rv.IsNil() {
			return rv
		}

		result := reflect.MakeMapWithSize(rv.Type(), rv.Len())

		iter := rv.MapRange()
		for iter.Next() {
			result.SetMapIndex(iter.Key(), cloneReflectValue(iter.Value()))
		}

		return result
	case reflect.Slice:
		if rv.IsNil() {
			return rv
		}

		result := reflect.MakeSlice(rv.Type(), rv.Len(), rv.Len())

		if !isCloneableKind(rv.Type().Elem().Kind()) {
			reflect.Copy(result, rv)

			return result
		}

		for i := range rv.Len() {
			result.Index(i).Set(cloneReflectValue(rv.Index(i)))
		}

		return result
	case reflect.Array:
		result := reflect.New(rv.Type()).Elem()

		if !isCloneableKind(rv.Type().Elem().Kind()) {
			result.Set(rv)

			return result
		}

		for i := range rv.Len() {
			result.Index(i).Set(cloneReflectValue(rv.Index(i)))
		}

		return result
	default:
		return rv
	}
}

// UnwrapPointerFromReflectValue recursively unwraps pointers from a reflect value.
// Returns the unwrapped value and true if the value is valid and not nil,
// or false if the value is nil or invalid.
func UnwrapPointerFromReflectValue(reflectValue reflect.Value) (reflect.Value, bool) {
	switch reflectValue.Kind() {
	case reflect.Invalid:
		return reflectValue, false
	case reflect.Pointer:
		if reflectValue.IsNil() {
			return reflectValue, false
		}

		return UnwrapPointerFromReflectValue(reflectValue.Elem())
	case reflect.Slice, reflect.Interface, reflect.Map:
		return reflectValue, !reflectValue.IsNil()
	default:
		return reflectValue, true
	}
}

func isZeroReflection(reflectValue reflect.Value) bool {
	switch reflectValue.Kind() {
	case reflect.Array:
		return reflectValue.Len() == 0
	case reflect.Slice, reflect.Map:
		return reflectValue.IsNil() || reflectValue.Len() == 0
	case reflect.Pointer:
		if reflectValue.IsNil() {
			return true
		}

		elem := reflectValue.Elem()

		return isZeroReflection(elem)
	case reflect.String:
		// only alias types of string are checked.
		if reflectValue.Type().Name() != "string" {
			return reflectValue.Len() == 0
		}

		return false
	default:
		return false
	}
}
