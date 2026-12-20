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
	"sync"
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
	return value == nil || isNilReflectValue(reflect.ValueOf(value))
}

// Cloner is implemented by types that know how to deep-copy themselves. Clone calls it for values
// of any kind, at the top level and inside maps, slices, arrays and interface values, so a type
// decides which of its fields are copied and which, such as clients or loggers, stay shared.
//
// The method must be in the type's method set and return the same type: for a pointer receiver,
// implement Clone() *T on *T. Clone is not called on nil pointers, maps or slices. An
// implementation must not pass its own receiver to the package-level Clone, which would call the
// method again and recurse forever; clone the fields instead.
type Cloner[T any] interface {
	// Clone returns a deep copy of the instance.
	Clone() T
}

// Clone returns a deep copy of value, so the copy can be mutated without affecting the original.
// Values that implement Cloner are copied by their Clone method. Otherwise maps, slices and
// arrays are copied recursively, including those held in interface values. Nil maps and slices
// stay nil, and named types are preserved. Cloned slices have a capacity equal to their length.
//
// Clone does not traverse pointers, structs, channels or functions that do not implement Cloner:
// they are copied as-is, so any maps or slices reachable through them are shared with the
// original. Map keys are not cloned. Value must not contain cycles (a map or slice that contains
// itself, directly or through interface values), otherwise Clone recurses until the stack
// overflows.
func Clone[T any](value T) T {
	typ := reflect.TypeFor[T]()

	// Checking the method set first avoids boxing value into an interface, which allocates.
	// Interface types are skipped: the dynamic value is checked by cloneAny instead.
	if typ.Kind() != reflect.Interface && typ.NumMethod() > 0 &&
		typ.Implements(reflect.TypeFor[Cloner[T]]()) {
		return cloneWithMethod(value)
	}

	// Scalars, structs, pointers and other non-collection types need no copy. Interface types
	// are cloneable kinds, so their dynamic values always go to cloneAny.
	if !isCloneableKind(typ.Kind()) {
		return value
	}

	result, ok := cloneAny(value).(T)
	if !ok {
		// Only reached when T is an interface type and value is nil: there is nothing to copy.
		return value
	}

	return result
}

// cloneWithMethod copies value with its Clone method. Nil values are returned as-is.
func cloneWithMethod[T any](value T) T {
	cloner, ok := any(value).(Cloner[T])
	if !ok || IsNil(cloner) {
		return value
	}

	return cloner.Clone()
}

// cloneMethodIndexes caches, per reflect.Type, the index of the type's Clone method that matches
// Cloner, or -1 if it has none.
var cloneMethodIndexes sync.Map

// cloneMethodIndex returns the index of the Clone() method of typ that returns typ, if there is
// one. typ must not be an interface type.
func cloneMethodIndex(typ reflect.Type) (int, bool) {
	if typ.NumMethod() == 0 {
		return -1, false
	}

	if cached, ok := cloneMethodIndexes.Load(typ); ok {
		index, isInt := cached.(int)

		return index, isInt && index >= 0
	}

	index := -1

	method, ok := typ.MethodByName("Clone")
	if ok && method.Type.NumIn() == 1 && method.Type.NumOut() == 1 &&
		method.Type.Out(0) == typ {
		index = method.Index
	}

	cloneMethodIndexes.Store(typ, index)

	return index, index >= 0
}

// needsClone reports whether values of typ may hold data that Clone copies.
func needsClone(typ reflect.Type) bool {
	if isCloneableKind(typ.Kind()) {
		return true
	}

	_, ok := cloneMethodIndex(typ)

	return ok
}

// cloneAny deep-copies value. The JSON-like shapes map[string]any and []any are copied with
// plain loops; other values go through reflection.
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
		if value == nil || !needsClone(reflect.TypeOf(value)) {
			return value
		}

		return cloneReflectValue(reflect.ValueOf(value)).Interface()
	}
}

// isNilReflectValue reports whether rv is a nil pointer, map, slice, interface, channel or
// function.
func isNilReflectValue(rv reflect.Value) bool {
	switch rv.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return rv.IsNil()
	default:
		return false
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

// callCloneMethod copies rv with its Clone method, if its type implements Cloner. Nil values are
// returned as-is without calling the method.
func callCloneMethod(rv reflect.Value) (reflect.Value, bool) {
	if rv.Kind() == reflect.Interface {
		return rv, false
	}

	index, ok := cloneMethodIndex(rv.Type())
	if !ok {
		return rv, false
	}

	if isNilReflectValue(rv) {
		return rv, true
	}

	return rv.Method(index).Call(nil)[0], true
}

func cloneReflectValue(rv reflect.Value) reflect.Value {
	if result, ok := callCloneMethod(rv); ok {
		return result
	}

	switch rv.Kind() {
	case reflect.Interface:
		if rv.IsNil() || !needsClone(rv.Elem().Type()) {
			return rv
		}

		result := reflect.New(rv.Type()).Elem()
		result.Set(reflect.ValueOf(cloneAny(rv.Interface())))

		return result
	case reflect.Map:
		return cloneReflectMap(rv)
	case reflect.Slice:
		if rv.IsNil() {
			return rv
		}

		result := reflect.MakeSlice(rv.Type(), rv.Len(), rv.Len())

		if !needsClone(rv.Type().Elem()) {
			reflect.Copy(result, rv)

			return result
		}

		for i := range rv.Len() {
			result.Index(i).Set(cloneReflectValue(rv.Index(i)))
		}

		return result
	case reflect.Array:
		result := reflect.New(rv.Type()).Elem()

		if !needsClone(rv.Type().Elem()) {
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

func cloneReflectMap(rv reflect.Value) reflect.Value {
	if rv.IsNil() {
		return rv
	}

	result := reflect.MakeMapWithSize(rv.Type(), rv.Len())
	deep := needsClone(rv.Type().Elem())

	iter := rv.MapRange()
	for iter.Next() {
		if deep {
			result.SetMapIndex(iter.Key(), cloneReflectValue(iter.Value()))
		} else {
			result.SetMapIndex(iter.Key(), iter.Value())
		}
	}

	return result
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
