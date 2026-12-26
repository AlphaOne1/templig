// SPDX-FileCopyrightText: 2026 The templig contributors.
// SPDX-License-Identifier: MPL-2.0

package templig_test

import (
	"bytes"
	"errors"
	"reflect"
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"

	"github.com/AlphaOne1/templig"
)

func TestMerge(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		a       string
		b       string
		want    string
		wantErr bool
	}{
		{ // 0
			name:    "sequence concat",
			a:       `["a", 2, 3, 4]`,
			b:       `["b", 5, 6]`,
			want:    `["a", 2, 3, 4, "b", 5, 6]`,
			wantErr: false,
		},
		{ // 1
			name:    "mapping concat",
			a:       `{"a": 2, "b": 3, "c": 4}`,
			b:       `{"d": 5, "e": 6}`,
			want:    `{"a": 2, "b": 3, "c": 4, "d": 5, "e": 6}`,
			wantErr: false,
		},
		{ // 2
			name:    "mapping concat with overlap",
			a:       `{"a": 2, "b": 3, "c": 4}`,
			b:       `{"b": 5, "c": 6, "d": 7}`,
			want:    `{"a": 2, "b": 5, "c": 6, "d": 7}`,
			wantErr: false,
		},
		{ // 3
			name:    "mapping recursive",
			a:       `{"a": {"a": 1, "b": 2}}`,
			b:       `{"a": {"a": 2, "c": 3}}`,
			want:    `{"a": {"a": 2, "b": 2, "c": 3}}`,
			wantErr: false,
		},
		{ // 4
			name:    "mapping recursive",
			a:       `{"a": {"a": 1, "b": 2}}`,
			b:       `{"a": ["a", 2]}`,
			want:    ``,
			wantErr: true,
		},
		{ // 5
			name: "alias contained",
			a: `
a: &ref
    a: 3
b: *ref`,
			b: `
a:
    a: 4`,
			want: `a: &ref
    a: 4
b: *ref`,
			wantErr: false,
		},
		{ // 6
			name: "alias modified",
			a: `
a: &ref
    a: 3
b: *ref`,
			b: `
b:
    a: 5`,
			want: `a: &ref
    a: 3
b:
    a: 5`,
			wantErr: false,
		},
		{ // 7
			name: "alias in merge",
			a: `
a: &ref
    a: 3
b: *ref`,
			b: `
x-blah: &blah
    a: 5
b: *blah`,
			want: `a: &ref
    a: 3
b:
    a: 5
x-blah: &blah
    a: 5`,
			wantErr: false,
		},
		{ // 8
			name: "anchor mismatch",
			a: `
a: &ref0
    a: 3`,
			b: `
a: &ref1
    a: 3`,
			want:    ``,
			wantErr: true,
		},
		{ // 9
			name: "null replaced by mapping",
			a: `
a:
b: 1`,
			b: `
a:
    x: 1`,
			want: `a:
    x: 1
b: 1`,
			wantErr: false,
		},
		{ // 10
			name: "null replaced by sequence",
			a: `
a: ~`,
			b: `
a:
    - 1`,
			want: `a:
    - 1`,
			wantErr: false,
		},
		{ // 11
			name: "mapping replaced by null",
			a: `
a:
    x: 1
b: 1`,
			b: `
a: null`,
			want: `a: null
b: 1`,
			wantErr: false,
		},
		{ // 12
			name: "null replaced by alias",
			a: `
a: null`,
			b: `
r: &r
    k: 1
a: *r`,
			want: `a:
    k: 1
r: &r
    k: 1`,
			wantErr: false,
		},
		{ // 13
			name: "empty override",
			a: `
a: 1`,
			b:       ``,
			want:    `a: 1`,
			wantErr: false,
		},
		{ // 14
			name:    "empty base",
			a:       `# only a comment`,
			b:       `a: 1`,
			want:    `a: 1`,
			wantErr: false,
		},
		{ // 15
			name:    "keys of different type",
			a:       `1: a`,
			b:       `"1": b`,
			want:    "1: a\n\"1\": b",
			wantErr: false,
		},
		{ // 16
			name:    "int keys in different notation",
			a:       `1: a`,
			b:       `0x1: b`,
			want:    `1: b`,
			wantErr: false,
		},
		{ // 17
			name:    "bool keys in different notation",
			a:       `true: a`,
			b:       `True: b`,
			want:    `true: b`,
			wantErr: false,
		},
		{ // 18
			name: "alias as key",
			a:    `a: 1`,
			b: `
k: &k a
*k : 2`,
			want:    "a: 2\nk: &k a",
			wantErr: false,
		},
		{ // 19
			name:    "non-scalar keys are not matched",
			a:       `[x]: 1`,
			b:       `[x]: 2`,
			want:    "? [x]\n: 1\n? [x]\n: 2",
			wantErr: false,
		},
		{ // 20
			name:    "undecodable keys compared by tag and value",
			a:       `!!int abc: 1`,
			b:       `!!int abc: 2`,
			want:    `!!int abc: 2`,
			wantErr: false,
		},
		{ // 21
			name: "kind mismatch through alias",
			a:    `a: [1]`,
			b: `
r: &r {k: 1}
a: *r`,
			want:    ``,
			wantErr: true,
		},
		{ // 22
			name:    "scalar anchor of base is kept",
			a:       `a: &x 1`,
			b:       `a: 2`,
			want:    `a: &x 2`,
			wantErr: false,
		},
		{ // 23
			name:    "anchor of overlay is taken over",
			a:       `a: {k: 1}`,
			b:       `a: &x {k: 2}`,
			want:    `a: &x {k: 2}`,
			wantErr: false,
		},
		{ // 24
			name:    "replace tag is removed from the result",
			a:       `a: [1]`,
			b:       `a: !replace [2]`,
			want:    `a: [2]`,
			wantErr: false,
		},
		{ // 25
			name:    "nested replace tags in replacement are removed",
			a:       `a: {l: [0]}`,
			b:       `a: !replace {l: !replace [1]}`,
			want:    `a: {l: [1]}`,
			wantErr: false,
		},
		{ // 26
			name: "alias in overlay does not conflict with anchor of base",
			a:    `a: &x 1`,
			b: `
r: &y 2
a: *y`,
			want:    "a: &x 2\nr: &y 2",
			wantErr: false,
		},
	}

	for testNum, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			var nodeA yaml.Node
			var nodeB yaml.Node

			test.want += "\n"

			if aErr := yaml.Unmarshal([]byte(test.a), &nodeA); aErr != nil {
				t.Errorf("%v - %v: could not unmarshal a: %v", testNum, test.name, aErr)
			}

			if bErr := yaml.Unmarshal([]byte(test.b), &nodeB); bErr != nil {
				t.Errorf("%v - %v: could not unmarshal b: %v", testNum, test.name, bErr)
			}

			result, resultErr := templig.MergeYAMLNodes(&nodeA, &nodeB)

			if !test.wantErr && resultErr != nil {
				t.Errorf("%v - %v: could not merge: %v", testNum, test.name, resultErr)

				return
			}

			if test.wantErr && resultErr == nil {
				t.Errorf("%v - %v: should not have been able to merge", testNum, test.name)

				return
			}

			if resultErr != nil {
				return
			}

			buf := bytes.Buffer{}

			buf.Reset()

			if err := yaml.NewEncoder(&buf).Encode(result.Content[0]); err != nil {
				t.Errorf("%v - %v: could not marshal document to yaml: %v",
					testNum, test.name, err)
			}

			if buf.String() != test.want {
				t.Errorf("%v - %v: result mismatch, wanted:\n%v\nbut got:\n%v",
					testNum, test.name, test.want, buf.String())
			}
		})
	}
}

func TestStrangeDocumentNodes(t *testing.T) {
	t.Parallel()

	nodeA := yaml.Node{
		Kind: yaml.DocumentNode,
	}
	nodeB := yaml.Node{
		Kind: yaml.DocumentNode,
		Content: []*yaml.Node{
			{
				Kind: yaml.ScalarNode,
			},
		},
	}

	res, resErr := templig.MergeYAMLNodes(&nodeA, &nodeB)

	if res != nil {
		t.Errorf("merging strange document nodes must produce nil")
	}

	if resErr == nil {
		t.Errorf("expected an error merging strange document nodes")
	}
}

func TestUnknownNodeKind(t *testing.T) {
	t.Parallel()

	// Kind 0 denotes an empty node, so an otherwise undefined kind is used
	a := yaml.Node{
		Kind: yaml.Kind(255),
	}
	b := yaml.Node{
		Kind: yaml.Kind(255),
	}

	res, resErr := templig.MergeYAMLNodes(&a, &b)

	if res != nil {
		t.Errorf("merging unknown node kind must produce nil")
	}

	if resErr == nil {
		t.Errorf("expected an error merging unknown node kind")
	}
}

func TestAliasWithoutTarget(t *testing.T) {
	t.Parallel()

	a := yaml.Node{
		Kind:  yaml.ScalarNode,
		Value: "a",
	}
	b := yaml.Node{
		Kind: yaml.AliasNode,
	}

	res, resErr := templig.MergeYAMLNodes(&a, &b)

	if res != nil {
		t.Errorf("merging an alias without target must produce nil")
	}

	if !errors.Is(resErr, templig.ErrNodeNil) {
		t.Errorf("expected ErrNodeNil merging an alias without target, but got %v", resErr)
	}
}

func TestAnchorMismatchOverMultipleMerges(t *testing.T) {
	t.Parallel()

	docs := []string{
		`a: {k: 1}`,
		`a: &x {k: 2}`,
		`a: &y {k: 3}`,
	}

	nodes := make([]yaml.Node, len(docs))

	for i, doc := range docs {
		if err := yaml.Unmarshal([]byte(doc), &nodes[i]); err != nil {
			t.Fatalf("could not unmarshal document %v: %v", i, err)
		}
	}

	intermediate, intermediateErr := templig.MergeYAMLNodes(&nodes[0], &nodes[1])

	if intermediateErr != nil {
		t.Fatalf("could not merge first overlay: %v", intermediateErr)
	}

	// the inputs must not be modified by the merge
	if anchor := nodes[0].Content[0].Content[1].Anchor; anchor != "" {
		t.Errorf("base node was modified, got anchor %q", anchor)
	}

	res, resErr := templig.MergeYAMLNodes(intermediate, &nodes[2])

	if res != nil {
		t.Errorf("merging unequal anchors must produce nil")
	}

	if !errors.Is(resErr, templig.ErrUnequalNameAnchors) {
		t.Errorf("expected ErrUnequalNameAnchors, but got %v", resErr)
	}
}

// TestOverlayDecoded checks the decoded result of overlays. Some properties, like the targets of aliases,
// are only visible after decoding, as the encoded form of an alias is just its name.
func TestOverlayDecoded(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		sources []string
		want    string
		wantErr error
	}{
		{
			name:    "alias follows overlay of its anchor",
			sources: []string{"a: &ref {x: 1}\nb: *ref", "a: {x: 2}"},
			want:    "{a: {x: 2}, b: {x: 2}}",
		},
		{
			name:    "alias follows overlays over multiple sources",
			sources: []string{"a: &ref {x: 1}\nb: *ref", "a: {y: 2}", "a: {x: 3}"},
			want:    "{a: {x: 3, y: 2}, b: {x: 3, y: 2}}",
		},
		{
			name:    "alias of overlay refers to merged node",
			sources: []string{"a: {k: 1, m: 1}", "a: &x {k: 2}\nb: *x"},
			want:    "{a: {k: 2, m: 1}, b: {k: 2, m: 1}}",
		},
		{
			name:    "overlay of alias detaches it",
			sources: []string{"a: &ref {x: 1}\nb: *ref", "b: {y: 2}"},
			want:    "{a: {x: 1}, b: {x: 1, y: 2}}",
		},
		{
			name:    "alias follows null replacing its anchor",
			sources: []string{"a: &ref {x: 1}\nb: *ref", "a: ~"},
			want:    "{a: null, b: null}",
		},
		{
			name:    "null with other anchor replaces anchored node",
			sources: []string{"a: &ref {x: 1}\nb: *ref", "a: &other ~\nc: *other"},
			want:    "{a: null, b: null, c: null}",
		},
		{
			name:    "anchored null replaced by node with other anchor",
			sources: []string{"a: &n ~\nb: *n", "a: &other {x: 1}\nc: *other"},
			want:    "{a: {x: 1}, b: {x: 1}, c: {x: 1}}",
		},
		{
			name:    "merge key of base follows overlay",
			sources: []string{"d: &d {k: 1, m: 1}\ns: {<<: *d}", "d: {k: 2}"},
			want:    "{d: {k: 2, m: 1}, s: {k: 2, m: 1}}",
		},
		{
			name:    "merge key of overlay takes precedence over base",
			sources: []string{"k: 1", "o: &o {k: 2}\n<<: *o"},
			want:    "{k: 2, o: {k: 2}}",
		},
		{
			name:    "explicit key of overlay takes precedence over its merge key",
			sources: []string{"k: 1", "o: &o {k: 2}\n<<: *o\nk: 3"},
			want:    "{k: 3, o: {k: 2}}",
		},
		{
			name:    "merge key sequence of overlay, earlier mappings take precedence",
			sources: []string{"k: 0", "p: &p {k: 1}\nq: &q {k: 2, j: 2}\n<<: [*p, *q]"},
			want:    "{k: 1, j: 2, p: {k: 1}, q: {k: 2, j: 2}}",
		},
		{
			name:    "nested merge keys of overlay",
			sources: []string{"k: 0", "p: &p {k: 1}\nq: &q {<<: *p, j: 2}\n<<: *q"},
			want:    "{k: 1, j: 2, p: {k: 1}, q: {k: 1, j: 2}}",
		},
		{
			name:    "null merge key of overlay",
			sources: []string{"k: 0", "<<: ~\nj: 1"},
			want:    "{k: 0, j: 1}",
		},
		{
			name:    "all equal keys are overwritten",
			sources: []string{"1: a\n0x1: b", "1: c"},
			want:    "{1: c}",
		},
		{
			name:    "merge key of overlay sees later overlays, base has the mapping",
			sources: []string{"s: {k: 0}", "d: &d {k: 1}\ns: {<<: *d}", "d: {k: 2}"},
			want:    "{d: {k: 2}, s: {k: 2}}",
		},
		{
			name:    "merge key of overlay sees later overlays, base lacks the mapping",
			sources: []string{"x: 0", "d: &d {k: 1}\ns: {<<: *d}", "d: {k: 2}"},
			want:    "{x: 0, d: {k: 2}, s: {k: 2}}",
		},
		{
			name:    "explicit key of later overlay takes precedence over earlier merge key",
			sources: []string{"s: {k: 0}", "d: &d {k: 1}\ns: {<<: *d}", "d: {k: 2}\ns: {k: 5}"},
			want:    "{d: {k: 2}, s: {k: 5}}",
		},
		{
			name:    "merge key of overlay is merged deeply",
			sources: []string{"s: {k: {a: 1, b: 2}}", "d: &d {k: {a: 3}}\ns: {<<: *d}"},
			want:    "{d: {k: {a: 3}}, s: {k: {a: 3, b: 2}}}",
		},
		{
			name:    "inline mapping as merge key value",
			sources: []string{"k: 0", "<<: {k: 1, j: 1}"},
			want:    "{k: 1, j: 1}",
		},
		{
			name: "merge keys depending on each other across sources",
			sources: []string{
				"a: &a {x: 1}\nb: {<<: *a}",
				"b: &b2 {y: 1}\na: {<<: *b2}",
			},
			want: "{a: {x: 1, y: 1}, b: {x: 1, y: 1}}",
		},
		{
			name: "merge keys not converging",
			sources: []string{
				"a: &a {l: [1]}\nb: {<<: *a}",
				"b: &b2 {l: [2]}\na: {<<: *b2}",
			},
			wantErr: templig.ErrInvalidMergeKey,
		},
		{
			name:    "merged mapping replaced by a scalar",
			sources: []string{"d: &d {k: 1}\ns: {<<: *d}", "d: ~", "d: 5"},
			wantErr: templig.ErrInvalidMergeKey,
		},
		{
			name:    "merged mapping replaced by null",
			sources: []string{"d: &d {k: 1}\ns: {<<: *d, j: 1}", "d: ~"},
			want:    "{d: null, s: {j: 1}}",
		},
		{
			name:    "alias to mapping with merge key",
			sources: []string{"e: &e {k: 1}\nd: &d {<<: *e, j: 2}\nx: *d", "e: {k: 3}"},
			want:    "{e: {k: 3}, d: {k: 3, j: 2}, x: {k: 3, j: 2}}",
		},
		{
			name:    "invalid merge key in value of mapping with merge key",
			sources: []string{"k: 0", "<<: {k: 1}\na: {<<: 1}"},
			wantErr: templig.ErrInvalidMergeKey,
		},
		{
			name:    "invalid merge key in key of mapping with merge key",
			sources: []string{"k: 0", "<<: {k: 1}\n? {<<: 1}\n: 2"},
			wantErr: templig.ErrInvalidMergeKey,
		},
		{
			name:    "invalid merge key in merged mapping",
			sources: []string{"k: 0", "<<: {<<: 1}"},
			wantErr: templig.ErrInvalidMergeKey,
		},
		{
			name:    "replace sequence",
			sources: []string{"l: [1, 2]\nk: [1]", "l: !replace [3]\nk: [2]"},
			want:    "{l: [3], k: [1, 2]}",
		},
		{
			name:    "replace mapping",
			sources: []string{"m: {a: 1, b: 2}", "m: !replace {c: 3}"},
			want:    "{m: {c: 3}}",
		},
		{
			name:    "replace nested in merged mapping",
			sources: []string{"s: {n: x, p: [1, 2]}", "s: {p: !replace [3]}"},
			want:    "{s: {n: x, p: [3]}}",
		},
		{
			name:    "replace changes the kind",
			sources: []string{"a: [1]\nb: {x: 1}\nc: 1", "a: !replace {x: 1}\nb: !replace [1]\nc: !replace [1]"},
			want:    "{a: {x: 1}, b: [1], c: [1]}",
		},
		{
			name:    "replace in base has no effect",
			sources: []string{"l: !replace [1]", "l: [2]"},
			want:    "{l: [1, 2]}",
		},
		{
			name:    "replace in single source has no effect",
			sources: []string{"l: !replace [1]"},
			want:    "{l: [1]}",
		},
		{
			name:    "replace on new key",
			sources: []string{"x: 0", "l: !replace [1]"},
			want:    "{x: 0, l: [1]}",
		},
		{
			name:    "aliases follow replaced node",
			sources: []string{"a: &r [1]\nb: *r", "a: !replace [2]"},
			want:    "{a: [2], b: [2]}",
		},
		{
			name:    "alias to node tagged to replace",
			sources: []string{"a: [1]\nc: [9]", "x: &n !replace [2]\nc: *n"},
			want:    "{a: [1], c: [2], x: [2]}",
		},
		{
			name:    "replace with other anchor",
			sources: []string{"a: &x [1]", "a: &y !replace [2]"},
			want:    "{a: [2]}",
		},
		{
			name:    "merge key sees replaced mapping",
			sources: []string{"d: &d {k: 1, m: 1}\ns: {<<: *d}", "d: !replace {k: 2}"},
			want:    "{d: {k: 2}, s: {k: 2}}",
		},
		{
			name:    "replace on scalar in overlay",
			sources: []string{"n: 1", "n: !replace 5"},
			wantErr: templig.ErrInvalidReplaceTag,
		},
		{
			name:    "replace on scalar in base",
			sources: []string{"n: !replace 5", "m: 1"},
			wantErr: templig.ErrInvalidReplaceTag,
		},
		{
			name:    "replace on scalar in single source",
			sources: []string{"n: !replace 5"},
			wantErr: templig.ErrInvalidReplaceTag,
		},
		{
			name:    "replace on null",
			sources: []string{"n: 1", "n: !replace ~"},
			wantErr: templig.ErrInvalidReplaceTag,
		},
		{
			name:    "invalid merge key value",
			sources: []string{"k: 0", "<<: 1"},
			wantErr: templig.ErrInvalidMergeKey,
		},
		{
			name:    "invalid merge key sequence element",
			sources: []string{"k: 0", "<<: [1]"},
			wantErr: templig.ErrInvalidMergeKey,
		},
		{
			name:    "mapping merging itself",
			sources: []string{"a: {k: 0}", "a: &a {<<: *a}"},
			wantErr: templig.ErrInvalidMergeKey,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			opts := make([]templig.Option, 0, len(test.sources))

			for _, source := range test.sources {
				opts = append(opts, templig.WithReader(strings.NewReader(source)))
			}

			config, configErr := templig.New[any](opts...)

			if test.wantErr != nil {
				if !errors.Is(configErr, test.wantErr) {
					t.Errorf("expected error %v, but got %v", test.wantErr, configErr)
				}

				return
			}

			if configErr != nil {
				t.Fatalf("could not read configuration: %v", configErr)
			}

			var want any

			if err := yaml.Unmarshal([]byte(test.want), &want); err != nil {
				t.Fatalf("could not unmarshal expected result: %v", err)
			}

			if !reflect.DeepEqual(*config.Get(), want) {
				t.Errorf("result mismatch, wanted:\n%v\nbut got:\n%v", want, *config.Get())
			}
		})
	}
}

func TestMergeSelfReferencingAlias(t *testing.T) {
	t.Parallel()

	var nodeA yaml.Node
	var nodeB yaml.Node

	if err := yaml.Unmarshal([]byte("a: &a [1, *a]"), &nodeA); err != nil {
		t.Fatalf("could not unmarshal a: %v", err)
	}

	if err := yaml.Unmarshal([]byte("a: [2]"), &nodeB); err != nil {
		t.Fatalf("could not unmarshal b: %v", err)
	}

	// must terminate, even though the alias is contained in its own target
	if _, err := templig.MergeYAMLNodes(&nodeA, &nodeB); err != nil {
		t.Errorf("could not merge: %v", err)
	}
}

func TestMergeKeyAliasWithoutTarget(t *testing.T) {
	t.Parallel()

	a := yaml.Node{Kind: yaml.MappingNode}
	b := yaml.Node{
		Kind: yaml.MappingNode,
		Content: []*yaml.Node{
			{Kind: yaml.ScalarNode, Tag: "!!merge", Value: "<<"},
			{Kind: yaml.AliasNode},
		},
	}

	if _, err := templig.MergeYAMLNodes(&a, &b); !errors.Is(err, templig.ErrNodeNil) {
		t.Errorf("expected ErrNodeNil merging a merge key alias without target, but got %v", err)
	}
}

func TestMergeYAMLNodesVariadic(t *testing.T) {
	t.Parallel()

	parse := func(t *testing.T, docs ...string) []*yaml.Node {
		t.Helper()

		nodes := make([]*yaml.Node, len(docs))

		for i, doc := range docs {
			nodes[i] = new(yaml.Node)

			if err := yaml.Unmarshal([]byte(doc), nodes[i]); err != nil {
				t.Fatalf("could not unmarshal document %v: %v", i, err)
			}
		}

		return nodes
	}

	decode := func(t *testing.T, node *yaml.Node) any {
		t.Helper()

		var res any

		if err := node.Decode(&res); err != nil {
			t.Fatalf("could not decode result: %v", err)
		}

		return res
	}

	t.Run("no nodes", func(t *testing.T) {
		t.Parallel()

		if _, err := templig.MergeYAMLNodes(); !errors.Is(err, templig.ErrNodeNil) {
			t.Errorf("expected ErrNodeNil, but got %v", err)
		}
	})

	t.Run("nil among nodes", func(t *testing.T) {
		t.Parallel()

		nodes := parse(t, "a: 1", "a: 2")

		if _, err := templig.MergeYAMLNodes(nodes[0], nil, nodes[1]); !errors.Is(err, templig.ErrNodeNil) {
			t.Errorf("expected ErrNodeNil, but got %v", err)
		}
	})

	t.Run("only empty nodes", func(t *testing.T) {
		t.Parallel()

		res, err := templig.MergeYAMLNodes(&yaml.Node{}, &yaml.Node{})

		if err != nil || res == nil || res.Kind != 0 {
			t.Errorf("expected an empty node, but got %v, %v", res, err)
		}
	})

	t.Run("single node resolves merge keys", func(t *testing.T) {
		t.Parallel()

		nodes := parse(t, "d: &d {k: 1}\ns: {<<: *d, j: 2}")
		res, err := templig.MergeYAMLNodes(nodes...)

		if err != nil {
			t.Fatalf("could not merge: %v", err)
		}

		buf := bytes.Buffer{}

		if err := yaml.NewEncoder(&buf).Encode(res); err != nil {
			t.Fatalf("could not encode result: %v", err)
		}

		if strings.Contains(buf.String(), "<<") {
			t.Errorf("result must not contain merge keys, but got:\n%v", buf.String())
		}

		want := map[string]any{"d": map[string]any{"k": 1}, "s": map[string]any{"j": 2, "k": 1}}

		if got := decode(t, res); !reflect.DeepEqual(got, want) {
			t.Errorf("wanted %v, but got %v", want, got)
		}
	})

	t.Run("anchor mismatch over three nodes", func(t *testing.T) {
		t.Parallel()

		nodes := parse(t, "a: {k: 1}", "a: &x {k: 2}", "a: &y {k: 3}")

		if _, err := templig.MergeYAMLNodes(nodes...); !errors.Is(err, templig.ErrUnequalNameAnchors) {
			t.Errorf("expected ErrUnequalNameAnchors, but got %v", err)
		}
	})
}

func TestMergeNilChild(t *testing.T) {
	t.Parallel()

	a := yaml.Node{
		Kind:    yaml.MappingNode,
		Content: []*yaml.Node{{Kind: yaml.ScalarNode, Value: "a"}, nil},
	}
	b := yaml.Node{
		Kind:    yaml.MappingNode,
		Content: []*yaml.Node{{Kind: yaml.ScalarNode, Value: "a"}, {Kind: yaml.ScalarNode, Value: "1"}},
	}

	if _, err := templig.MergeYAMLNodes(&a, &b); !errors.Is(err, templig.ErrNodeNil) {
		t.Errorf("expected ErrNodeNil merging a node with a nil child, but got %v", err)
	}
}
