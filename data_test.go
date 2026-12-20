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
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"
	"uuid"
)

func TestIsNil(t *testing.T) {
	var jsonValue any

	err := json.Unmarshal([]byte("null"), &jsonValue)
	if err != nil {
		t.Error(err)
	}

	if !IsNil(jsonValue) {
		t.Errorf("expected nil, got: %v", jsonValue)
	}

	if IsNil(any((*int)(new(1)))) {
		t.Error("expected not nil, got: nil")
	}
}

func TestIsZero(t *testing.T) {
	if IsZero(&testEqualer{}) {
		t.Error("expected non-zero")
	}

	if !IsZeroPtr[any](nil) {
		t.Error("expected zero")
	}

	if !IsZero[[]int](nil) {
		t.Error("expected zero")
	}

	if !IsZero[[]struct{}](nil) {
		t.Error("expected zero")
	}
}

func TestIsZero_Maps(t *testing.T) {
	t.Run("map[string]string", func(t *testing.T) {
		if !IsZero(map[string]string{}) {
			t.Error("expected zero for empty map")
		}
		if !IsZero(map[string]string(nil)) {
			t.Error("expected zero for nil map")
		}
		if IsZero(map[string]string{"a": "b"}) {
			t.Error("expected non-zero for non-empty map")
		}
	})

	t.Run("map[bool]any", func(t *testing.T) {
		if !IsZero(map[bool]any{}) {
			t.Error("expected zero for empty map")
		}
		if IsZero(map[bool]any{true: 1}) {
			t.Error("expected non-zero for non-empty map")
		}
	})

	t.Run("map[int]any", func(t *testing.T) {
		if !IsZero(map[int]any{}) {
			t.Error("expected zero for empty map")
		}
		if IsZero(map[int]any{1: "a"}) {
			t.Error("expected non-zero for non-empty map")
		}
	})

	t.Run("map[int8]any", func(t *testing.T) {
		if !IsZero(map[int8]any{}) {
			t.Error("expected zero for empty map")
		}
		if IsZero(map[int8]any{1: "a"}) {
			t.Error("expected non-zero for non-empty map")
		}
	})

	t.Run("map[int16]any", func(t *testing.T) {
		if !IsZero(map[int16]any{}) {
			t.Error("expected zero for empty map")
		}
		if IsZero(map[int16]any{1: "a"}) {
			t.Error("expected non-zero for non-empty map")
		}
	})

	t.Run("map[int32]any", func(t *testing.T) {
		if !IsZero(map[int32]any{}) {
			t.Error("expected zero for empty map")
		}
		if IsZero(map[int32]any{1: "a"}) {
			t.Error("expected non-zero for non-empty map")
		}
	})

	t.Run("map[int64]any", func(t *testing.T) {
		if !IsZero(map[int64]any{}) {
			t.Error("expected zero for empty map")
		}
		if IsZero(map[int64]any{1: "a"}) {
			t.Error("expected non-zero for non-empty map")
		}
	})

	t.Run("map[uint]any", func(t *testing.T) {
		if !IsZero(map[uint]any{}) {
			t.Error("expected zero for empty map")
		}
		if IsZero(map[uint]any{1: "a"}) {
			t.Error("expected non-zero for non-empty map")
		}
	})

	t.Run("map[uint8]any", func(t *testing.T) {
		if !IsZero(map[uint8]any{}) {
			t.Error("expected zero for empty map")
		}
		if IsZero(map[uint8]any{1: "a"}) {
			t.Error("expected non-zero for non-empty map")
		}
	})

	t.Run("map[uint16]any", func(t *testing.T) {
		if !IsZero(map[uint16]any{}) {
			t.Error("expected zero for empty map")
		}
		if IsZero(map[uint16]any{1: "a"}) {
			t.Error("expected non-zero for non-empty map")
		}
	})

	t.Run("map[uint32]any", func(t *testing.T) {
		if !IsZero(map[uint32]any{}) {
			t.Error("expected zero for empty map")
		}
		if IsZero(map[uint32]any{1: "a"}) {
			t.Error("expected non-zero for non-empty map")
		}
	})

	t.Run("map[uint64]any", func(t *testing.T) {
		if !IsZero(map[uint64]any{}) {
			t.Error("expected zero for empty map")
		}
		if IsZero(map[uint64]any{1: "a"}) {
			t.Error("expected non-zero for non-empty map")
		}
	})

	t.Run("map[float32]any", func(t *testing.T) {
		if !IsZero(map[float32]any{}) {
			t.Error("expected zero for empty map")
		}
		if IsZero(map[float32]any{1.5: "a"}) {
			t.Error("expected non-zero for non-empty map")
		}
	})

	t.Run("map[float64]any", func(t *testing.T) {
		if !IsZero(map[float64]any{}) {
			t.Error("expected zero for empty map")
		}
		if IsZero(map[float64]any{1.5: "a"}) {
			t.Error("expected non-zero for non-empty map")
		}
	})

	t.Run("map[complex64]any", func(t *testing.T) {
		if !IsZero(map[complex64]any{}) {
			t.Error("expected zero for empty map")
		}
		if IsZero(map[complex64]any{1 + 2i: "a"}) {
			t.Error("expected non-zero for non-empty map")
		}
	})

	t.Run("map[complex128]any", func(t *testing.T) {
		if !IsZero(map[complex128]any{}) {
			t.Error("expected zero for empty map")
		}
		if IsZero(map[complex128]any{1 + 2i: "a"}) {
			t.Error("expected non-zero for non-empty map")
		}
	})

	t.Run("map[string]any", func(t *testing.T) {
		if !IsZero(map[string]any{}) {
			t.Error("expected zero for empty map")
		}
		if IsZero(map[string]any{"a": 1}) {
			t.Error("expected non-zero for non-empty map")
		}
	})

	t.Run("map[any]any", func(t *testing.T) {
		if !IsZero(map[any]any{}) {
			t.Error("expected zero for empty map")
		}
		if IsZero(map[any]any{"a": 1}) {
			t.Error("expected non-zero for non-empty map")
		}
	})
}

func TestIsZero_Slices(t *testing.T) {
	t.Run("[]bool", func(t *testing.T) {
		if !IsZero([]bool{}) {
			t.Error("expected zero for empty slice")
		}
		if !IsZero([]bool(nil)) {
			t.Error("expected zero for nil slice")
		}
		if IsZero([]bool{true, false}) {
			t.Error("expected non-zero for non-empty slice")
		}
	})

	t.Run("[]string", func(t *testing.T) {
		if !IsZero([]string{}) {
			t.Error("expected zero for empty slice")
		}
		if !IsZero([]string(nil)) {
			t.Error("expected zero for nil slice")
		}
		if IsZero([]string{"a", "b"}) {
			t.Error("expected non-zero for non-empty slice")
		}
	})

	t.Run("[]int", func(t *testing.T) {
		if !IsZero([]int{}) {
			t.Error("expected zero for empty slice")
		}
		if IsZero([]int{1, 2, 3}) {
			t.Error("expected non-zero for non-empty slice")
		}
	})

	t.Run("[]int8", func(t *testing.T) {
		if !IsZero([]int8{}) {
			t.Error("expected zero for empty slice")
		}
		if IsZero([]int8{1, 2}) {
			t.Error("expected non-zero for non-empty slice")
		}
	})

	t.Run("[]int16", func(t *testing.T) {
		if !IsZero([]int16{}) {
			t.Error("expected zero for empty slice")
		}
		if IsZero([]int16{1, 2}) {
			t.Error("expected non-zero for non-empty slice")
		}
	})

	t.Run("[]int32", func(t *testing.T) {
		if !IsZero([]int32{}) {
			t.Error("expected zero for empty slice")
		}
		if IsZero([]int32{1, 2}) {
			t.Error("expected non-zero for non-empty slice")
		}
	})

	t.Run("[]int64", func(t *testing.T) {
		if !IsZero([]int64{}) {
			t.Error("expected zero for empty slice")
		}
		if IsZero([]int64{1, 2}) {
			t.Error("expected non-zero for non-empty slice")
		}
	})

	t.Run("[]uint", func(t *testing.T) {
		if !IsZero([]uint{}) {
			t.Error("expected zero for empty slice")
		}
		if IsZero([]uint{1, 2}) {
			t.Error("expected non-zero for non-empty slice")
		}
	})

	t.Run("[]uint8", func(t *testing.T) {
		if !IsZero([]uint8{}) {
			t.Error("expected zero for empty slice")
		}
		if IsZero([]uint8{1, 2}) {
			t.Error("expected non-zero for non-empty slice")
		}
	})

	t.Run("[]uint16", func(t *testing.T) {
		if !IsZero([]uint16{}) {
			t.Error("expected zero for empty slice")
		}
		if IsZero([]uint16{1, 2}) {
			t.Error("expected non-zero for non-empty slice")
		}
	})

	t.Run("[]uint32", func(t *testing.T) {
		if !IsZero([]uint32{}) {
			t.Error("expected zero for empty slice")
		}
		if IsZero([]uint32{1, 2}) {
			t.Error("expected non-zero for non-empty slice")
		}
	})

	t.Run("[]uint64", func(t *testing.T) {
		if !IsZero([]uint64{}) {
			t.Error("expected zero for empty slice")
		}
		if IsZero([]uint64{1, 2}) {
			t.Error("expected non-zero for non-empty slice")
		}
	})

	t.Run("[]float32", func(t *testing.T) {
		if !IsZero([]float32{}) {
			t.Error("expected zero for empty slice")
		}
		if IsZero([]float32{1.5, 2.5}) {
			t.Error("expected non-zero for non-empty slice")
		}
	})

	t.Run("[]float64", func(t *testing.T) {
		if !IsZero([]float64{}) {
			t.Error("expected zero for empty slice")
		}
		if IsZero([]float64{1.5, 2.5}) {
			t.Error("expected non-zero for non-empty slice")
		}
	})

	t.Run("[]complex64", func(t *testing.T) {
		if !IsZero([]complex64{}) {
			t.Error("expected zero for empty slice")
		}
		if IsZero([]complex64{1 + 2i}) {
			t.Error("expected non-zero for non-empty slice")
		}
	})

	t.Run("[]complex128", func(t *testing.T) {
		if !IsZero([]complex128{}) {
			t.Error("expected zero for empty slice")
		}
		if IsZero([]complex128{1 + 2i}) {
			t.Error("expected non-zero for non-empty slice")
		}
	})

	t.Run("[]time.Time", func(t *testing.T) {
		if !IsZero([]time.Time{}) {
			t.Error("expected zero for empty slice")
		}
		if IsZero([]time.Time{time.Now()}) {
			t.Error("expected non-zero for non-empty slice")
		}
	})

	t.Run("[]time.Duration", func(t *testing.T) {
		if !IsZero([]time.Duration{}) {
			t.Error("expected zero for empty slice")
		}
		if IsZero([]time.Duration{time.Second}) {
			t.Error("expected non-zero for non-empty slice")
		}
	})

	t.Run("[]uuid.UUID", func(t *testing.T) {
		if !IsZero([]uuid.UUID{}) {
			t.Error("expected zero for empty slice")
		}
		if IsZero([]uuid.UUID{uuid.New()}) {
			t.Error("expected non-zero for non-empty slice")
		}
	})

	t.Run("[]any", func(t *testing.T) {
		if !IsZero([]any{}) {
			t.Error("expected zero for empty slice")
		}
		if IsZero([]any{1, "test", true}) {
			t.Error("expected non-zero for non-empty slice")
		}
	})
}

func TestIsZero_TimeDuration(t *testing.T) {
	t.Run("zero duration", func(t *testing.T) {
		if !IsZero(time.Duration(0)) {
			t.Error("expected zero for zero duration")
		}
	})

	t.Run("non-zero duration", func(t *testing.T) {
		if IsZero(time.Second) {
			t.Error("expected non-zero for non-zero duration")
		}
		if IsZero(time.Millisecond * 100) {
			t.Error("expected non-zero for non-zero duration")
		}
	})
}

func TestIsZero_IsZeroer(t *testing.T) {
	t.Run("zero value", func(t *testing.T) {
		val := testIsZeroer{Value: 0}
		if !IsZero(val) {
			t.Error("expected zero for IsZeroer with zero value")
		}
	})

	t.Run("non-zero value", func(t *testing.T) {
		val := testIsZeroer{Value: 42}
		if IsZero(val) {
			t.Error("expected non-zero for IsZeroer with non-zero value")
		}
	})
}

func TestIsZero_Reflection(t *testing.T) {
	t.Run("array", func(t *testing.T) {
		var emptyArray [0]int
		if !IsZero(emptyArray) {
			t.Error("expected zero for empty array")
		}

		var nonEmptyArray [3]int
		if IsZero(nonEmptyArray) {
			t.Error("expected non-zero for non-empty array")
		}
	})

	t.Run("pointer to slice", func(t *testing.T) {
		var nilSlice *[]int
		if !IsZero(nilSlice) {
			t.Error("expected zero for nil pointer to slice")
		}

		emptySlice := []int{}
		if !IsZero(&emptySlice) {
			t.Error("expected zero for pointer to empty slice")
		}

		nonEmptySlice := []int{1, 2, 3}
		if IsZero(&nonEmptySlice) {
			t.Error("expected non-zero for pointer to non-empty slice")
		}
	})

	t.Run("pointer to map", func(t *testing.T) {
		var nilMap *map[string]int
		if !IsZero(nilMap) {
			t.Error("expected zero for nil pointer to map")
		}

		emptyMap := map[string]int{}
		if !IsZero(&emptyMap) {
			t.Error("expected zero for pointer to empty map")
		}

		nonEmptyMap := map[string]int{"a": 1}
		if IsZero(&nonEmptyMap) {
			t.Error("expected non-zero for pointer to non-empty map")
		}
	})

	t.Run("custom struct", func(t *testing.T) {
		type customStruct struct {
			Field1 string
			Field2 int
		}

		// Custom structs without IsZeroer interface should return false
		s := customStruct{Field1: "test", Field2: 42}
		if IsZero(s) {
			t.Error("expected non-zero for custom struct")
		}
	})
}

func TestIsZeroPtr(t *testing.T) {
	t.Run("nil pointer", func(t *testing.T) {
		var ptr *int
		if !IsZeroPtr(ptr) {
			t.Error("expected zero for nil pointer")
		}
	})

	t.Run("pointer to zero value", func(t *testing.T) {
		// IsZeroPtr checks if pointer is nil OR if the dereferenced value is zero
		// For primitive types like int, the zero value (0) is considered zero
		val := 0
		// This should return true because IsZero(0) returns true for primitive zero values
		// However, IsZero for int doesn't have a specific case, so it falls through to reflection
		// which returns false for non-zero-length types
		if IsZeroPtr(&val) {
			t.Error("expected non-zero for pointer to zero int value (reflection doesn't consider primitive zero)")
		}
	})

	t.Run("pointer to non-zero value", func(t *testing.T) {
		val := 42
		if IsZeroPtr(&val) {
			t.Error("expected non-zero for pointer to non-zero value")
		}
	})

	t.Run("pointer to empty slice", func(t *testing.T) {
		slice := []int{}
		if !IsZeroPtr(&slice) {
			t.Error("expected zero for pointer to empty slice")
		}
	})

	t.Run("pointer to non-empty slice", func(t *testing.T) {
		slice := []int{1, 2, 3}
		if IsZeroPtr(&slice) {
			t.Error("expected non-zero for pointer to non-empty slice")
		}
	})
}

func TestIsNil_Extended(t *testing.T) {
	t.Run("nil interface", func(t *testing.T) {
		var i interface{}
		if !IsNil(i) {
			t.Error("expected nil for nil interface")
		}
	})

	t.Run("nil pointer", func(t *testing.T) {
		var ptr *int
		if !IsNil(ptr) {
			t.Error("expected nil for nil pointer")
		}
	})

	t.Run("nil slice", func(t *testing.T) {
		var slice []int
		if !IsNil(slice) {
			t.Error("expected nil for nil slice")
		}
	})

	t.Run("nil map", func(t *testing.T) {
		var m map[string]int
		if !IsNil(m) {
			t.Error("expected nil for nil map")
		}
	})

	t.Run("nil channel", func(t *testing.T) {
		var ch chan int
		if !IsNil(ch) {
			t.Error("expected nil for nil channel")
		}
	})

	t.Run("nil function", func(t *testing.T) {
		var fn func()
		if !IsNil(fn) {
			t.Error("expected nil for nil function")
		}
	})

	t.Run("non-nil pointer", func(t *testing.T) {
		val := 42
		if IsNil(&val) {
			t.Error("expected not nil for non-nil pointer")
		}
	})

	t.Run("non-nil slice", func(t *testing.T) {
		slice := []int{1, 2, 3}
		if IsNil(slice) {
			t.Error("expected not nil for non-nil slice")
		}
	})

	t.Run("empty slice", func(t *testing.T) {
		slice := []int{}
		if IsNil(slice) {
			t.Error("expected not nil for empty slice (non-nil)")
		}
	})

	t.Run("non-nil map", func(t *testing.T) {
		m := map[string]int{"a": 1}
		if IsNil(m) {
			t.Error("expected not nil for non-nil map")
		}
	})

	t.Run("primitive types", func(t *testing.T) {
		if IsNil(42) {
			t.Error("expected not nil for int")
		}
		if IsNil("hello") {
			t.Error("expected not nil for string")
		}
		if IsNil(true) {
			t.Error("expected not nil for bool")
		}
	})
}

func TestUnwrapPointerFromReflectValue(t *testing.T) {
	t.Run("direct value", func(t *testing.T) {
		val := 42
		rv := reflect.ValueOf(val)
		unwrapped, ok := UnwrapPointerFromReflectValue(rv)
		if !ok {
			t.Error("expected valid unwrapped value")
		}
		if unwrapped.Int() != 42 {
			t.Errorf("expected 42, got %d", unwrapped.Int())
		}
	})

	t.Run("single pointer", func(t *testing.T) {
		val := 42
		ptr := &val
		rv := reflect.ValueOf(ptr)
		unwrapped, ok := UnwrapPointerFromReflectValue(rv)
		if !ok {
			t.Error("expected valid unwrapped value")
		}
		if unwrapped.Int() != 42 {
			t.Errorf("expected 42, got %d", unwrapped.Int())
		}
	})

	t.Run("double pointer", func(t *testing.T) {
		val := 42
		ptr := &val
		ptrPtr := &ptr
		rv := reflect.ValueOf(ptrPtr)
		unwrapped, ok := UnwrapPointerFromReflectValue(rv)
		if !ok {
			t.Error("expected valid unwrapped value")
		}
		if unwrapped.Int() != 42 {
			t.Errorf("expected 42, got %d", unwrapped.Int())
		}
	})

	t.Run("nil pointer", func(t *testing.T) {
		var ptr *int
		rv := reflect.ValueOf(ptr)
		_, ok := UnwrapPointerFromReflectValue(rv)
		if ok {
			t.Error("expected invalid for nil pointer")
		}
	})

	t.Run("nil slice", func(t *testing.T) {
		var slice []int
		rv := reflect.ValueOf(slice)
		_, ok := UnwrapPointerFromReflectValue(rv)
		if ok {
			t.Error("expected invalid for nil slice")
		}
	})

	t.Run("non-nil slice", func(t *testing.T) {
		slice := []int{1, 2, 3}
		rv := reflect.ValueOf(slice)
		unwrapped, ok := UnwrapPointerFromReflectValue(rv)
		if !ok {
			t.Error("expected valid for non-nil slice")
		}
		if unwrapped.Len() != 3 {
			t.Errorf("expected length 3, got %d", unwrapped.Len())
		}
	})

	t.Run("nil map", func(t *testing.T) {
		var m map[string]int
		rv := reflect.ValueOf(m)
		_, ok := UnwrapPointerFromReflectValue(rv)
		if ok {
			t.Error("expected invalid for nil map")
		}
	})

	t.Run("non-nil map", func(t *testing.T) {
		m := map[string]int{"a": 1}
		rv := reflect.ValueOf(m)
		unwrapped, ok := UnwrapPointerFromReflectValue(rv)
		if !ok {
			t.Error("expected valid for non-nil map")
		}
		if unwrapped.Len() != 1 {
			t.Errorf("expected length 1, got %d", unwrapped.Len())
		}
	})

	t.Run("nil interface", func(t *testing.T) {
		var i any
		rv := reflect.ValueOf(i)
		_, ok := UnwrapPointerFromReflectValue(rv)
		if ok {
			t.Error("expected invalid for nil interface")
		}
	})

	t.Run("non-nil interface", func(t *testing.T) {
		var i any = 42
		rv := reflect.ValueOf(i)
		unwrapped, ok := UnwrapPointerFromReflectValue(rv)
		if !ok {
			t.Error("expected valid for non-nil interface")
		}
		if unwrapped.Int() != 42 {
			t.Errorf("expected 42, got %d", unwrapped.Int())
		}
	})

	t.Run("channel", func(t *testing.T) {
		ch := make(chan int)
		rv := reflect.ValueOf(ch)
		_, ok := UnwrapPointerFromReflectValue(rv)
		if !ok {
			t.Error("expected not null for channel")
		}
	})

	t.Run("function", func(t *testing.T) {
		fn := func() {}
		rv := reflect.ValueOf(fn)
		_, ok := UnwrapPointerFromReflectValue(rv)
		if !ok {
			t.Error("expected not null for function")
		}
	})
}

func TestClone(t *testing.T) {
	testCases := []struct {
		Name  string
		Value any
	}{
		{Name: "nil", Value: nil},
		{Name: "string", Value: "foo"},
		{Name: "number", Value: 1.5},
		{Name: "nil map", Value: map[string]any(nil)},
		{Name: "nil slice", Value: []any(nil)},
		{Name: "nested", Value: map[string]any{
			"a": []any{1, nil, map[string]any{"b": "c"}},
			"d": map[string][]int{"e": {1, 2}},
		}},
	}

	for _, tc := range testCases {
		t.Run(tc.Name, func(t *testing.T) {
			result := Clone(tc.Value)
			if !reflect.DeepEqual(tc.Value, result) {
				t.Errorf("expected %#v, got %#v", tc.Value, result)
			}

			if reflect.TypeOf(tc.Value) != reflect.TypeOf(result) {
				t.Errorf("expected type %T, got %T", tc.Value, result)
			}
		})
	}
}

func TestCloneIndependence(t *testing.T) {
	t.Run("nested any", func(t *testing.T) {
		original := map[string]any{
			"a": []any{1, nil, map[string]any{"b": "c"}},
			"d": map[string][]int{"e": {1, 2}},
		}

		var value any = original

		cloned, ok := Clone(value).(map[string]any)
		if !ok {
			t.Fatalf("expected map[string]any, got %T", Clone(value))
		}

		cloned["a"].([]any)[2].(map[string]any)["b"] = "x" //nolint:forcetypeassert
		cloned["d"].(map[string][]int)["e"][0] = 9         //nolint:forcetypeassert
		cloned["new"] = true

		expected := map[string]any{
			"a": []any{1, nil, map[string]any{"b": "c"}},
			"d": map[string][]int{"e": {1, 2}},
		}

		if !reflect.DeepEqual(expected, original) {
			t.Errorf("original was mutated: %#v", original)
		}
	})

	t.Run("typed", func(t *testing.T) {
		original := map[string][]string{"a": {"b"}}
		cloned := Clone(original)
		cloned["a"][0] = "x"

		if original["a"][0] != "b" {
			t.Errorf("original was mutated: %v", original)
		}
	})

	t.Run("named type", func(t *testing.T) {
		type namedMap map[string]any

		original := namedMap{"a": []any{"b"}}
		cloned := Clone(original)
		cloned["a"].([]any)[0] = "x" //nolint:forcetypeassert

		if original["a"].([]any)[0] != "b" { //nolint:forcetypeassert
			t.Errorf("original was mutated: %v", original)
		}
	})

	t.Run("scalar slice", func(t *testing.T) {
		original := []byte("abc")
		cloned := Clone(original)
		cloned[0] = 'x'

		if string(original) != "abc" {
			t.Errorf("original was mutated: %s", original)
		}
	})

	t.Run("array", func(t *testing.T) {
		original := map[string]any{"a": [2][]int{{1}, {2}}}
		cloned := Clone(original)
		cloned["a"].([2][]int)[0][0] = 9 //nolint:forcetypeassert

		if original["a"].([2][]int)[0][0] != 1 { //nolint:forcetypeassert
			t.Errorf("original was mutated: %v", original)
		}
	})

	t.Run("interface with methods", func(t *testing.T) {
		original := []fmt.Stringer{testStringerSlice{"a"}}
		cloned := Clone(original)
		cloned[0].(testStringerSlice)[0] = "x" //nolint:forcetypeassert

		if original[0].String() != "a" {
			t.Errorf("original was mutated: %v", original)
		}
	})

	t.Run("nil interface type", func(t *testing.T) {
		var original fmt.Stringer

		if cloned := Clone(original); cloned != nil {
			t.Errorf("expected nil, got %#v", cloned)
		}
	})

	t.Run("non-collection types", func(t *testing.T) {
		duration := Duration(time.Second)
		if cloned := Clone(duration); cloned != duration {
			t.Errorf("expected %v, got %v", duration, cloned)
		}

		type testStruct struct{ Items []int }

		original := testStruct{Items: []int{1}}
		if cloned := Clone(original); &cloned.Items[0] != &original.Items[0] {
			t.Error("expected struct fields to be shared")
		}
	})

	t.Run("typed slice of any maps", func(t *testing.T) {
		original := []map[string]any{{"a": []any{"b"}}}
		cloned := Clone(original)
		cloned[0]["a"].([]any)[0] = "x" //nolint:forcetypeassert

		if original[0]["a"].([]any)[0] != "b" { //nolint:forcetypeassert
			t.Errorf("original was mutated: %v", original)
		}
	})

	t.Run("cloner pointer receiver", func(t *testing.T) {
		shared := &testCloneOptions{Tags: []string{"shared"}}
		original := &testCloneConfig{
			Name:    "a",
			Options: &testCloneOptions{Tags: []string{"b"}},
			Shared:  shared,
		}

		cloned := Clone(original)
		if cloned == original || cloned.Options == original.Options {
			t.Fatal("expected Clone method to copy the config and its options")
		}

		cloned.Options.Tags[0] = "x"

		if original.Options.Tags[0] != "b" {
			t.Errorf("original was mutated: %v", original.Options.Tags)
		}

		if cloned.Shared != shared {
			t.Error("expected the Clone method to keep the shared field")
		}
	})

	t.Run("cloner value receiver", func(t *testing.T) {
		items := []int{1}
		original := testCloneValue{Items: &items}
		cloned := Clone(original)
		(*cloned.Items)[0] = 9

		if items[0] != 1 {
			t.Errorf("original was mutated: %v", items)
		}
	})

	t.Run("nested cloners", func(t *testing.T) {
		newConfig := func() *testCloneConfig {
			return &testCloneConfig{Options: &testCloneOptions{Tags: []string{"b"}}}
		}

		original := map[string]any{
			"map":   map[string]*testCloneConfig{"a": newConfig()},
			"slice": []any{newConfig()},
			"array": [1]*testCloneConfig{newConfig()},
			"value": testCloneValue{Items: &[]int{1}},
		}

		cloned := Clone(original)
		cloned["map"].(map[string]*testCloneConfig)["a"].Options.Tags[0] = "x" //nolint:forcetypeassert
		cloned["slice"].([]any)[0].(*testCloneConfig).Options.Tags[0] = "x"    //nolint:forcetypeassert
		cloned["array"].([1]*testCloneConfig)[0].Options.Tags[0] = "x"         //nolint:forcetypeassert
		(*cloned["value"].(testCloneValue).Items)[0] = 9                       //nolint:forcetypeassert

		tags := []string{
			original["map"].(map[string]*testCloneConfig)["a"].Options.Tags[0], //nolint:forcetypeassert
			original["slice"].([]any)[0].(*testCloneConfig).Options.Tags[0],    //nolint:forcetypeassert
			original["array"].([1]*testCloneConfig)[0].Options.Tags[0],         //nolint:forcetypeassert
		}

		for i, tag := range tags {
			if tag != "b" {
				t.Errorf("original %d was mutated: %s", i, tag)
			}
		}

		if (*original["value"].(testCloneValue).Items)[0] != 1 { //nolint:forcetypeassert
			t.Error("original value was mutated")
		}
	})

	t.Run("nil cloner is not called", func(t *testing.T) {
		var original *testCloneConfig

		if cloned := Clone(original); cloned != nil {
			t.Errorf("expected nil, got %#v", cloned)
		}

		originalMap := map[string]*testCloneConfig{"a": nil}
		if cloned := Clone(originalMap); cloned["a"] != nil {
			t.Errorf("expected nil, got %#v", cloned["a"])
		}

		if cloned := Clone([]any{original}); cloned[0] != original {
			t.Errorf("expected typed nil, got %#v", cloned[0])
		}
	})

	t.Run("mismatched clone method is ignored", func(t *testing.T) {
		original := []testWrongClone{{Items: []int{1}}}
		cloned := Clone(original)

		if cloned[0].Items == nil || &cloned[0].Items[0] != &original[0].Items[0] {
			t.Error("expected struct fields to be shared")
		}
	})

	t.Run("pointers are shared", func(t *testing.T) {
		inner := []int{1}
		original := map[string]*[]int{"a": &inner}
		cloned := Clone(original)

		if cloned["a"] != original["a"] {
			t.Error("expected pointer to be shared")
		}
	})
}

func BenchmarkClone(b *testing.B) {
	document := map[string]any{
		"name":  "x",
		"n":     1.5,
		"ok":    true,
		"tags":  []any{"a", "b", "c"},
		"inner": map[string]any{"k": []any{1.0, 2.0, map[string]any{"z": "y"}}},
	}

	b.Run("string", func(b *testing.B) {
		for b.Loop() {
			_ = Clone("hello")
		}
	})

	b.Run("any string", func(b *testing.B) {
		var value any = "hello"

		for b.Loop() {
			_ = Clone(value)
		}
	})

	b.Run("any document", func(b *testing.B) {
		var value any = document

		for b.Loop() {
			_ = Clone(value)
		}
	})

	b.Run("cloner", func(b *testing.B) {
		value := &testCloneConfig{Options: &testCloneOptions{Tags: []string{"a"}}}

		for b.Loop() {
			_ = Clone(value)
		}
	})

	b.Run("nested cloners", func(b *testing.B) {
		value := []any{
			&testCloneConfig{Options: &testCloneOptions{Tags: []string{"a"}}},
			"b",
			1.5,
		}

		for b.Loop() {
			_ = Clone(value)
		}
	})

	b.Run("typed slice", func(b *testing.B) {
		value := []map[string][]int{{"a": {1, 2, 3}}, {"b": {4, 5}}}

		for b.Loop() {
			_ = Clone(value)
		}
	})
}

type testCloneOptions struct {
	Tags []string
}

type testCloneConfig struct {
	Name    string
	Options *testCloneOptions
	Shared  *testCloneOptions
}

// Clone copies Options and keeps Shared. It dereferences c, so calling it on nil panics.
func (c *testCloneConfig) Clone() *testCloneConfig {
	result := *c

	if c.Options != nil {
		result.Options = &testCloneOptions{Tags: Clone(c.Options.Tags)}
	}

	return &result
}

type testCloneValue struct {
	Items *[]int
}

func (v testCloneValue) Clone() testCloneValue {
	items := Clone(*v.Items)

	return testCloneValue{Items: &items}
}

type testWrongClone struct {
	Items []int
}

func (testWrongClone) Clone() any {
	panic("Clone with a different return type must not be called")
}

type testStringerSlice []string

func (s testStringerSlice) String() string {
	return strings.Join(s, ",")
}
