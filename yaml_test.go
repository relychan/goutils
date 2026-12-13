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
	"errors"
	"testing"

	"github.com/pb33f/go-yaml"
)

func buildYAMLMappingNode(pairs ...string) *yaml.Node {
	node := &yaml.Node{Kind: yaml.MappingNode, Tag: YAMLMapTag}
	for i := 0; i < len(pairs)-1; i += 2 {
		key := &yaml.Node{Kind: yaml.ScalarNode, Tag: YAMLStrTag, Value: pairs[i]}
		value := &yaml.Node{Kind: yaml.ScalarNode, Tag: YAMLStrTag, Value: pairs[i+1]}
		node.Content = append(node.Content, key, value)
	}
	return node
}

var rawYamlStr = `foo: bar
baz: qux`

type yamlStringMap struct {
	Foo string `yaml:"foo"`
	Baz string `yaml:"baz"`
}

func (ysm *yamlStringMap) UnmarshalYAML(value *yaml.Node) error {
	foo, err := GetStringValueFromYAMLMap(value, "foo")
	if err != nil {
		return err
	}

	if foo != nil {
		ysm.Foo = *foo
	}

	baz, err := GetStringValueFromYAMLMap(value, "baz")
	if err != nil {
		return err
	}

	if baz != nil {
		ysm.Baz = *baz
	}

	return nil
}

func TestGetStringValueFromYAMLMap(t *testing.T) {
	t.Run("returns string value for matching key", func(t *testing.T) {
		node := buildYAMLMappingNode("foo", "bar", "baz", "qux")
		result, err := GetStringValueFromYAMLMap(node, "foo")
		assertNilError(t, err)
		if result == nil {
			t.Fatal("expected non-nil result")
		}
		assertEqual(t, "bar", *result)
	})

	t.Run("returns second key value", func(t *testing.T) {
		node := buildYAMLMappingNode("foo", "bar", "baz", "qux")
		result, err := GetStringValueFromYAMLMap(node, "baz")
		assertNilError(t, err)
		if result == nil {
			t.Fatal("expected non-nil result")
		}
		assertEqual(t, "qux", *result)
	})

	t.Run("returns nil for missing key", func(t *testing.T) {
		node := buildYAMLMappingNode("foo", "bar")
		result, err := GetStringValueFromYAMLMap(node, "missing")
		assertNilError(t, err)
		if result != nil {
			t.Fatalf("expected nil result, got %q", *result)
		}
	})

	t.Run("returns nil for empty mapping node", func(t *testing.T) {
		node := &yaml.Node{Kind: yaml.MappingNode, Tag: YAMLMapTag}
		result, err := GetStringValueFromYAMLMap(node, "key")
		assertNilError(t, err)
		if result != nil {
			t.Fatalf("expected nil result, got %q", *result)
		}
	})

	t.Run("returns nil when value tag is null", func(t *testing.T) {
		node := &yaml.Node{Kind: yaml.MappingNode, Tag: YAMLMapTag}
		node.Content = []*yaml.Node{
			{Kind: yaml.ScalarNode, Tag: YAMLStrTag, Value: "key"},
			{Kind: yaml.ScalarNode, Tag: YAMLNullTag, Value: "null"},
		}
		result, err := GetStringValueFromYAMLMap(node, "key")
		assertNilError(t, err)
		if result != nil {
			t.Fatalf("expected nil result, got %q", *result)
		}
	})

	t.Run("returns nil when node is nil", func(t *testing.T) {
		result, err := GetStringValueFromYAMLMap(nil, "key")
		assertNilError(t, err)
		if result != nil {
			t.Fatalf("expected nil result, got %q", *result)
		}
	})

	t.Run("returns error when node is not a mapping node", func(t *testing.T) {
		node := &yaml.Node{Kind: yaml.ScalarNode, Tag: YAMLStrTag, Value: "scalar"}
		_, err := GetStringValueFromYAMLMap(node, "key")
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if !errors.Is(err, ErrMalformedYAML) {
			t.Fatalf("expected ErrInvalidYAMLSyntax, got %v", err)
		}
	})

	t.Run("returns error when value is not a string tag", func(t *testing.T) {
		node := &yaml.Node{Kind: yaml.MappingNode, Tag: YAMLMapTag}
		node.Content = []*yaml.Node{
			{Kind: yaml.ScalarNode, Tag: YAMLStrTag, Value: "count"},
			{Kind: yaml.ScalarNode, Tag: YAMLIntTag, Value: "42"},
		}
		_, err := GetStringValueFromYAMLMap(node, "count")
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if !errors.Is(err, ErrMalformedYAML) {
			t.Fatalf("expected ErrInvalidYAMLSyntax, got %v", err)
		}
	})

	t.Run("returns error when value is a bool tag", func(t *testing.T) {
		node := &yaml.Node{Kind: yaml.MappingNode, Tag: YAMLMapTag}
		node.Content = []*yaml.Node{
			{Kind: yaml.ScalarNode, Tag: YAMLStrTag, Value: "flag"},
			{Kind: yaml.ScalarNode, Tag: YAMLBoolTag, Value: "true"},
		}
		_, err := GetStringValueFromYAMLMap(node, "flag")
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if !errors.Is(err, ErrMalformedYAML) {
			t.Fatalf("expected ErrInvalidYAMLSyntax, got %v", err)
		}
	})

	t.Run("YAML unmarshal integration test", func(t *testing.T) {
		var result yamlStringMap
		err := yaml.Load([]byte(rawYamlStr), &result)
		assertNilError(t, err)
		assertEqual(t, "bar", result.Foo)
		assertEqual(t, "qux", result.Baz)
	})
}

func loadYAMLNode(t *testing.T, input string) *yaml.Node {
	t.Helper()

	var node yaml.Node

	err := yaml.Load([]byte(input), &node)
	if err != nil {
		t.Fatalf("failed to load YAML: %v", err)
	}

	return &node
}

func TestGetNodeValueFromYAMLMap(t *testing.T) {
	t.Run("document_node", func(t *testing.T) {
		node := loadYAMLNode(t, "foo: bar")
		if node.Kind != yaml.DocumentNode {
			t.Fatalf("expected a document node, got kind %d", node.Kind)
		}

		result, err := GetStringValueFromYAMLMap(node, "foo")
		assertNilError(t, err)

		if result == nil || *result != "bar" {
			t.Fatalf("expected bar, got %v", result)
		}
	})

	t.Run("non_string_keys_are_skipped", func(t *testing.T) {
		node := loadYAMLNode(t, "1: one\ntrue: yes\n[a]: seq\nfoo: bar\n\"2\": two")

		result, err := GetStringValueFromYAMLMap(node, "foo")
		assertNilError(t, err)

		if result == nil || *result != "bar" {
			t.Fatalf("expected bar, got %v", result)
		}

		// Only string keys match: the integer key 1 is not the string "1".
		value, err := GetNodeValueFromYAMLMap(node, "1")
		assertNilError(t, err)

		if value != nil {
			t.Fatalf("expected nil for the integer key, got %q", value.Value)
		}

		result, err = GetStringValueFromYAMLMap(node, "2")
		assertNilError(t, err)

		if result == nil || *result != "two" {
			t.Fatalf("expected two for the quoted key, got %v", result)
		}
	})

	t.Run("key_without_tag", func(t *testing.T) {
		node := &yaml.Node{Kind: yaml.MappingNode, Content: []*yaml.Node{
			{Kind: yaml.ScalarNode, Value: "foo"},
			{Kind: yaml.ScalarNode, Value: "bar"},
		}}

		result, err := GetStringValueFromYAMLMap(node, "foo")
		assertNilError(t, err)

		if result == nil || *result != "bar" {
			t.Fatalf("expected bar, got %v", result)
		}
	})

	t.Run("dangling_key", func(t *testing.T) {
		node := &yaml.Node{Kind: yaml.MappingNode, Content: []*yaml.Node{
			{Kind: yaml.ScalarNode, Tag: YAMLStrTag, Value: "foo"},
		}}

		value, err := GetNodeValueFromYAMLMap(node, "foo")
		assertNilError(t, err)

		if value != nil {
			t.Fatalf("expected nil, got %v", value)
		}
	})

	t.Run("alias_value", func(t *testing.T) {
		node := loadYAMLNode(t, "base: &b hello\nfoo: *b")

		result, err := GetStringValueFromYAMLMap(node, "foo")
		assertNilError(t, err)

		if result == nil || *result != "hello" {
			t.Fatalf("expected hello, got %v", result)
		}
	})

	t.Run("alias_map", func(t *testing.T) {
		root := loadYAMLNode(t, "base: &b\n  foo: bar\nother: *b")

		other, err := GetNodeValueFromYAMLMap(root, "other")
		assertNilError(t, err)

		result, err := GetStringValueFromYAMLMap(other, "foo")
		assertNilError(t, err)

		if result == nil || *result != "bar" {
			t.Fatalf("expected bar, got %v", result)
		}
	})

	t.Run("merge_keys", func(t *testing.T) {
		root := loadYAMLNode(t, `
base: &base
  a: from-base
  b: from-base
other: &other
  b: from-other
  c: from-other
single:
  <<: *base
  b: own
multiple:
  <<: [*base, *other]
  a: own
`)

		cases := []struct {
			Map      string
			Key      string
			Expected *string
		}{
			{Map: "single", Key: "a", Expected: new("from-base")},
			{Map: "single", Key: "b", Expected: new("own")},
			{Map: "single", Key: "c"},
			{Map: "multiple", Key: "a", Expected: new("own")},
			{Map: "multiple", Key: "b", Expected: new("from-base")},
			{Map: "multiple", Key: "c", Expected: new("from-other")},
			{Map: "multiple", Key: "d"},
		}

		for _, tc := range cases {
			mapNode, err := GetNodeValueFromYAMLMap(root, tc.Map)
			assertNilError(t, err)

			result, err := GetStringValueFromYAMLMap(mapNode, tc.Key)
			assertNilError(t, err)

			if !EqualComparablePtr(result, tc.Expected) {
				t.Errorf("%s.%s: expected %v, got %v", tc.Map, tc.Key, tc.Expected, result)
			}
		}
	})

	t.Run("merge_non_map", func(t *testing.T) {
		node := &yaml.Node{Kind: yaml.MappingNode, Content: []*yaml.Node{
			{Kind: yaml.ScalarNode, Tag: YAMLMergeTag, Value: "<<"},
			{Kind: yaml.ScalarNode, Tag: YAMLStrTag, Value: "scalar"},
		}}

		_, err := GetNodeValueFromYAMLMap(node, "foo")
		if !errors.Is(err, ErrMalformedYAML) {
			t.Fatalf("expected ErrMalformedYAML, got %v", err)
		}
	})

	t.Run("cyclic_alias", func(t *testing.T) {
		alias := &yaml.Node{Kind: yaml.AliasNode}
		alias.Alias = alias

		_, err := GetNodeValueFromYAMLMap(alias, "foo")
		if !errors.Is(err, ErrMalformedYAML) {
			t.Fatalf("expected ErrMalformedYAML, got %v", err)
		}
	})

	t.Run("cyclic_merge", func(t *testing.T) {
		node := &yaml.Node{Kind: yaml.MappingNode}
		node.Content = []*yaml.Node{
			{Kind: yaml.ScalarNode, Tag: YAMLMergeTag, Value: "<<"},
			{Kind: yaml.AliasNode, Alias: node},
		}

		_, err := GetNodeValueFromYAMLMap(node, "foo")
		if !errors.Is(err, ErrMalformedYAML) {
			t.Fatalf("expected ErrMalformedYAML, got %v", err)
		}
	})

	t.Run("nested_merge_within_limit", func(t *testing.T) {
		// Each map merges the next one; the last map has the key.
		node := buildYAMLMappingNode("foo", "deep")

		for range maxYAMLNodeDepth {
			node = &yaml.Node{Kind: yaml.MappingNode, Content: []*yaml.Node{
				{Kind: yaml.ScalarNode, Tag: YAMLMergeTag, Value: "<<"},
				node,
			}}
		}

		result, err := GetStringValueFromYAMLMap(node, "foo")
		assertNilError(t, err)

		if result == nil || *result != "deep" {
			t.Fatalf("expected deep, got %v", result)
		}
	})
}
