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
	"fmt"
	"io"

	"github.com/pb33f/go-yaml"
)

const (
	// YAMLNullTag represents a constant for a YAML null tag.
	YAMLNullTag = "!!null"
	// YAMLBoolTag represents a constant for a YAML boolean tag.
	YAMLBoolTag = "!!bool"
	// YAMLStrTag represents a constant for a YAML string tag.
	YAMLStrTag = "!!str"
	// YAMLIntTag represents a constant for a YAML integer tag.
	YAMLIntTag = "!!int"
	// YAMLFloatTag represents a constant for a YAML float tag.
	YAMLFloatTag = "!!float"
	// YAMLTimestampTag represents a constant for a YAML timestamp tag.
	YAMLTimestampTag = "!!timestamp"
	// YAMLSeqTag represents a constant for a YAML sequence tag.
	YAMLSeqTag = "!!seq"
	// YAMLMapTag represents a constant for a YAML map tag.
	YAMLMapTag = "!!map"
	// YAMLBinaryTag represents a constant for a YAML binary tag.
	YAMLBinaryTag = "!!binary"
	// YAMLMergeTag represents a constant for a YAML merge tag.
	YAMLMergeTag = "!!merge"
)

// GetStringValueFromYAMLMap gets the string value from a YAML map node.
func GetStringValueFromYAMLMap(node *yaml.Node, key string) (*string, error) {
	valueNode, err := GetNodeValueFromYAMLMap(node, key)
	if valueNode == nil || err != nil {
		return nil, err
	}

	switch valueNode.ShortTag() {
	case YAMLStrTag:
		return &valueNode.Value, nil
	case YAMLNullTag:
		return nil, nil
	default:
		return nil, fmt.Errorf(
			"%w. Expected value for key %q to be a string, got node kind %d with tag %q",
			ErrMalformedYAML,
			key,
			valueNode.Kind,
			valueNode.Tag,
		)
	}
}

// maxYAMLNodeDepth limits how many document, alias and merge key levels are followed,
// to protect against cyclic or deeply nested aliases.
const maxYAMLNodeDepth = 32

// GetNodeValueFromYAMLMap gets the node value from a YAML map node.
// Document and alias nodes are resolved, for both the map and the returned value.
// Keys that are not strings are skipped. Keys from merge keys (<<) are looked up
// if the map does not have the key itself, following the YAML merge key rules.
// Returns nil if the node is nil or the key does not exist.
func GetNodeValueFromYAMLMap(node *yaml.Node, key string) (*yaml.Node, error) {
	return getNodeValueFromYAMLMap(node, key, 0)
}

func getNodeValueFromYAMLMap(node *yaml.Node, key string, depth int) (*yaml.Node, error) {
	if depth > maxYAMLNodeDepth {
		return nil, fmt.Errorf("%w. Too many nested merge keys", ErrMalformedYAML)
	}

	node, err := resolveYAMLNode(node)
	if node == nil || err != nil {
		return nil, err
	}

	if node.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("%w. Expected an object, got %q", ErrMalformedYAML, node.ShortTag())
	}

	value, mergeValues, err := findYAMLMapValue(node, key)
	if value != nil || err != nil {
		return value, err
	}

	// Keys of the map itself take precedence over merged keys,
	// and earlier merged maps take precedence over later ones.
	for _, mergeValue := range mergeValues {
		value, err := getNodeValueFromYAMLMergeValue(mergeValue, key, depth)
		if value != nil || err != nil {
			return value, err
		}
	}

	return nil, nil
}

// findYAMLMapValue finds the value of the string key in the map node itself.
// If the key does not exist, returns the values of the merge keys of the map.
func findYAMLMapValue(node *yaml.Node, key string) (*yaml.Node, []*yaml.Node, error) {
	var mergeValues []*yaml.Node

	for i := 0; i+1 < len(node.Content); i += 2 {
		keyNode, err := resolveYAMLNode(node.Content[i])
		if err != nil {
			return nil, nil, err
		}

		if keyNode == nil || keyNode.Kind != yaml.ScalarNode {
			continue
		}

		switch keyNode.ShortTag() {
		case YAMLStrTag:
			if keyNode.Value == key {
				value, err := resolveYAMLNode(node.Content[i+1])

				return value, nil, err
			}
		case YAMLMergeTag:
			mergeValues = append(mergeValues, node.Content[i+1])
		default:
		}
	}

	return nil, mergeValues, nil
}

// getNodeValueFromYAMLMergeValue gets the node value from the value of a merge key,
// which is a map or a sequence of maps.
func getNodeValueFromYAMLMergeValue(
	mergeValue *yaml.Node,
	key string,
	depth int,
) (*yaml.Node, error) {
	mergeValue, err := resolveYAMLNode(mergeValue)
	if mergeValue == nil || err != nil {
		return nil, err
	}

	if mergeValue.Kind != yaml.SequenceNode {
		return getNodeValueFromYAMLMap(mergeValue, key, depth+1)
	}

	for _, item := range mergeValue.Content {
		value, err := getNodeValueFromYAMLMap(item, key, depth+1)
		if value != nil || err != nil {
			return value, err
		}
	}

	return nil, nil
}

// resolveYAMLNode unwraps document nodes and follows aliases.
func resolveYAMLNode(node *yaml.Node) (*yaml.Node, error) {
	for range maxYAMLNodeDepth {
		if node == nil {
			return nil, nil
		}

		switch node.Kind {
		case yaml.DocumentNode:
			if len(node.Content) == 0 {
				return nil, nil
			}

			node = node.Content[0]
		case yaml.AliasNode:
			node = node.Alias
		default:
			return node, nil
		}
	}

	return nil, fmt.Errorf("%w. Too many nested aliases", ErrMalformedYAML)
}

// LoadMultiYAMLDocumentStream loads multi-documents YAML from a reader stream.
func LoadMultiYAMLDocumentStream[T any](reader io.Reader) ([]T, error) {
	var results []T

	loader, err := yaml.NewLoader(reader)
	if err != nil {
		return nil, err
	}

	for {
		var doc T

		err := loader.Load(&doc)
		if err == io.EOF || errors.Is(err, io.EOF) { //nolint:errorlint
			break
		}

		if err != nil {
			return nil, fmt.Errorf(
				"failed to decode multi-documents from YAML at %d: %w",
				len(results),
				err,
			)
		}

		results = append(results, doc)
	}

	return results, nil
}
