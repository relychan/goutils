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
	"cmp"
	"fmt"
	"reflect"
	"slices"
)

// ToAnySlice converts the a typed slice to any slice.
func ToAnySlice[T any](inputs []T) []any {
	results := make([]any, len(inputs))

	for i, value := range inputs {
		results[i] = value
	}

	return results
}

// ToNumberSlice converts the element type of a number slice.
func ToNumberSlice[T1, T2 ~int | ~int8 | ~int16 | ~int32 | ~int64 | ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~float32 | ~float64](
	inputs []T1,
) []T2 {
	results := make([]T2, len(inputs))

	for i, value := range inputs {
		results[i] = T2(value)
	}

	return results
}

// PtrToNumberSlice converts a slice of number pointers to a slice of values.
// Returns nil, nil if inputs is nil. Returns an error if any element in the slice is nil.
func PtrToNumberSlice[T1, T2 ~int | ~int8 | ~int16 | ~int32 | ~int64 | ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~float32 | ~float64](
	inputs []*T1,
) ([]T2, error) {
	if inputs == nil {
		return nil, nil
	}

	results := make([]T2, len(inputs))

	for i, value := range inputs {
		if value == nil {
			return nil, fmt.Errorf("element %d: %w", i, ErrNumberNull)
		}

		results[i] = T2(*value)
	}

	return results, nil
}

// EqualSlice checks if both slices' elements are matched.
func EqualSlice[T any](sliceA, sliceB []T, omitZero bool) bool {
	if sliceA == nil || sliceB == nil {
		if omitZero {
			return len(sliceA) == len(sliceB)
		}

		return sliceA == nil && sliceB == nil
	}

	if len(sliceA) != len(sliceB) {
		return false
	}

	// if both slices have the same pointer and length, they should be considered equal.
	if reflect.ValueOf(sliceA).UnsafePointer() == reflect.ValueOf(sliceB).UnsafePointer() {
		return true
	}

	for i, a := range sliceA {
		b := sliceB[i]
		if !DeepEqual(a, b, omitZero) {
			return false
		}
	}

	return true
}

// EqualSlicePtr checks if both slices' pointer elements are matched.
func EqualSlicePtr[T Equaler[T]](sliceA, sliceB []*T) bool {
	if len(sliceA) != len(sliceB) {
		return false
	}

	if len(sliceA) == 0 {
		return true
	}

	for i, a := range sliceA {
		b := sliceB[i]

		if a == nil && b == nil {
			continue
		}

		if a == nil || b == nil {
			return false
		}

		if !(*a).Equal(*b) {
			return false
		}
	}

	return true
}

// EqualSliceSorted checks if both slices have the same elements, regardless of their order.
// The input slices are not modified.
func EqualSliceSorted[T cmp.Ordered](sliceA, sliceB []T) bool {
	if len(sliceA) != len(sliceB) {
		return false
	}

	if len(sliceA) == 0 {
		return true
	}

	sliceA = slices.Clone(sliceA)
	sliceB = slices.Clone(sliceB)

	slices.Sort(sliceA)
	slices.Sort(sliceB)

	for i, a := range sliceA {
		b := sliceB[i]
		if a != b {
			return false
		}
	}

	return true
}

// Map applies a function to each element of a slice and returns a new slice
// with the results.
// T is the type of the input slice elements.
// M is the type of the output slice elements.
func Map[T, M any](input []T, f func(T) M) []M {
	output := make([]M, len(input))

	for i, v := range input {
		output[i] = f(v)
	}

	return output
}
