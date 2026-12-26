// SPDX-FileCopyrightText: 2026 The templig contributors.
// SPDX-License-Identifier: MPL-2.0

package templig

import (
	"errors"
	"testing"

	"go.yaml.in/yaml/v4"
)

func TestExpandAliasError(t *testing.T) {
	t.Parallel()

	// the target of the alias is not part of the tree, so its expansion fails at the alias
	invalid := yaml.Node{
		Kind: yaml.MappingNode,
		Content: []*yaml.Node{
			{Kind: yaml.ScalarNode, Tag: "!!merge", Value: "<<"},
			{Kind: yaml.ScalarNode, Tag: "!!int", Value: "1"},
		},
	}
	alias := yaml.Node{Kind: yaml.AliasNode, Alias: &invalid}
	e := expander{
		done:    make(map[*yaml.Node]*yaml.Node),
		active:  make(map[*yaml.Node]bool),
		targets: make(map[*yaml.Node]*yaml.Node),
	}

	if _, err := e.expand(&alias); !errors.Is(err, ErrInvalidMergeKey) {
		t.Errorf("expected ErrInvalidMergeKey, but got %v", err)
	}
}

func TestEqualNodes(t *testing.T) {
	t.Parallel()

	scalar := func(v string) *yaml.Node { return &yaml.Node{Kind: yaml.ScalarNode, Value: v} }
	seq := func(c ...*yaml.Node) *yaml.Node { return &yaml.Node{Kind: yaml.SequenceNode, Content: c} }

	cyclic := seq(scalar("a"))
	cyclic.Content = append(cyclic.Content, &yaml.Node{Kind: yaml.AliasNode, Alias: cyclic})

	cyclic2 := seq(scalar("a"))
	cyclic2.Content = append(cyclic2.Content, &yaml.Node{Kind: yaml.AliasNode, Alias: cyclic2})

	tests := []struct {
		name string
		a    *yaml.Node
		b    *yaml.Node
		want bool
	}{
		{name: "same", a: cyclic, b: cyclic, want: true},
		{name: "nil", a: scalar("a"), b: nil, want: false},
		{name: "equal scalars", a: scalar("a"), b: scalar("a"), want: true},
		{name: "different scalars", a: scalar("a"), b: scalar("b"), want: false},
		{name: "different children", a: seq(scalar("a")), b: seq(scalar("b")), want: false},
		{name: "different lengths", a: seq(scalar("a")), b: seq(), want: false},
		{name: "equal cycles", a: cyclic, b: cyclic2, want: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			if got := equalNodes(test.a, test.b, make(map[[2]*yaml.Node]bool)); got != test.want {
				t.Errorf("wanted %v, but got %v", test.want, got)
			}
		})
	}
}
