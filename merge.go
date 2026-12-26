// SPDX-FileCopyrightText: 2026 The templig contributors.
// SPDX-License-Identifier: MPL-2.0

package templig

import (
	"errors"
	"fmt"
	"reflect"
	"slices"

	"go.yaml.in/yaml/v4"
)

var (

	// ErrNodeNil is an error returned when a provided node is nil.
	ErrNodeNil = errors.New("node is nil")

	// ErrNodeKindMismatch is an error returned when two nodes have incompatible kinds during an operation.
	ErrNodeKindMismatch = errors.New("node kind mismatch")

	// ErrNodeTypeUnhandled is an error returned when a node has an unhandled or unsupported type during processing.
	ErrNodeTypeUnhandled = errors.New("node type unhandled")

	// ErrUnexpectedDocumentNodeConfiguration is an error returned
	// when a document node has an unexpected or invalid configuration.
	ErrUnexpectedDocumentNodeConfiguration = errors.New("unexpected document node configuration")

	// ErrUnequalNameAnchors is an error returned when operations on named anchors fail
	// due to unequal anchor definitions.
	ErrUnequalNameAnchors = errors.New("unequal named anchors not yet supported")

	// ErrInvalidReplaceTag is an error returned when the replace tag (`!replace`) is used on a node
	// other than a sequence or a mapping.
	ErrInvalidReplaceTag = errors.New("replace tag is only valid on sequences and mappings")

	// ErrInvalidMergeKey is an error returned when the value of a merge key (`<<`) cannot be merged.
	ErrInvalidMergeKey = errors.New("invalid merge key")
)

// replaceTag marks sequences and mappings, that replace the nodes they overlay instead of being merged with them.
const replaceTag = "!replace"

// MergeYAMLNodes merges the given nodes, each one overlaying the previous ones.
// Elements with the same name and of the same kind are merged recursively, sequences are
// concatenated. Empty nodes, e.g. from empty documents, are skipped. The input nodes are not modified.
//
// Aliases refer to the merged nodes: if an anchored node is merged, all aliases of the
// result referring to it refer to the merged node afterward.
//
// Merge keys (`<<`) are resolved with the merged content of the mappings they refer to,
// with the precedence of the node they are defined in: later nodes take precedence over earlier
// ones and, within a node, explicitly given keys over merged ones. The result does not
// contain merge keys anymore.
//
// Sequences and mappings tagged with `!replace` replace the nodes they overlay, regardless of their kind,
// instead of being merged with them. The tag is removed from the result. It is not valid on other nodes.
func MergeYAMLNodes(nodes ...*yaml.Node) (*yaml.Node, error) {
	if len(nodes) == 0 {
		return nil, fmt.Errorf("no nodes given: %w", ErrNodeNil)
	}

	sources := make([]*yaml.Node, 0, len(nodes))

	for _, node := range nodes {
		if node == nil {
			return nil, ErrNodeNil
		}

		// an empty node (e.g. from an empty document) does not contribute anything
		if node.Kind != 0 {
			sources = append(sources, node)
		}
	}

	if len(sources) == 0 {
		ret := *nodes[0]

		return &ret, nil
	}

	// The content of a mapping referred to by a merge key is only known after merging all sources,
	// but it is needed to merge them. So the merge is repeated with the results of the previous
	// iteration, until they do not change anymore. The first iteration ignores merge keys.
	var finals map[*yaml.Node]*yaml.Node

	for iteration := 0; ; iteration++ {
		exp := expander{
			finals:  finals,
			done:    make(map[*yaml.Node]*yaml.Node),
			active:  make(map[*yaml.Node]bool),
			targets: make(map[*yaml.Node]*yaml.Node),
			replace: make(map[*yaml.Node]bool),
		}

		res, mrg, resErr := mergeExpanded(sources, &exp)

		if resErr != nil {
			return nil, resErr
		}

		if len(exp.targets) == 0 {
			// without merge keys, there is nothing to iterate on
			return res, nil
		}

		newFinals := mrg.finals(exp.targets)

		if finals != nil && equalFinals(finals, newFinals) {
			return res, nil
		}

		// acyclic dependencies between merge keys converge after at most one iteration per mapping
		if iteration > len(exp.targets) {
			return nil, fmt.Errorf("%w: merge keys do not converge, e.g. due to cyclic references", ErrInvalidMergeKey)
		}

		finals = newFinals
	}
}

// mergeExpanded resolves the merge keys of all sources using the given expander and merges them.
// There must be at least one source.
func mergeExpanded(sources []*yaml.Node, exp *expander) (*yaml.Node, *merger, error) {
	mrg := &merger{replace: exp.replace}

	first, firstErr := exp.expand(sources[0])

	if firstErr != nil {
		return nil, nil, firstErr
	}

	// the result must not be one of the inputs
	tmp := *first
	res := &tmp
	mrg.record(first, res)

	for _, source := range sources[1:] {
		expanded, expandErr := exp.expand(source)

		if expandErr != nil {
			return nil, nil, expandErr
		}

		var mergeErr error

		if res, mergeErr = mrg.merge(res, expanded); mergeErr != nil {
			return nil, nil, mergeErr
		}
	}

	return mrg.redirectAliases(res), mrg, nil
}

// merger holds the state of a single merge operation.
type merger struct {
	// replaced maps anchored input nodes to the nodes replacing them in the merge result.
	replaced map[*yaml.Node]*yaml.Node

	// redirected maps the nodes of the merge result to their copies with redirected aliases.
	redirected map[*yaml.Node]*yaml.Node

	// replace contains the input nodes, that replace the nodes they overlay instead of being merged with them.
	replace map[*yaml.Node]bool
}

// finals maps the given merge targets to their nodes in the final merge result.
// The keys of targets are the original nodes, its values the expanded ones taking part in the merge.
func (m *merger) finals(targets map[*yaml.Node]*yaml.Node) map[*yaml.Node]*yaml.Node {
	finals := make(map[*yaml.Node]*yaml.Node, len(targets))

	for target, expanded := range targets {
		node := m.follow(expanded)

		if redirected, ok := m.redirected[node]; ok {
			node = redirected
		}

		finals[target] = node
	}

	return finals
}

// follow returns the node finally replacing the given one, as nodes can be replaced
// repeatedly when merging multiple sources. Nodes are always replaced by newly created
// ones, so the chain of replacements cannot contain cycles.
func (m *merger) follow(node *yaml.Node) *yaml.Node {
	for replacement, ok := m.replaced[node]; ok; replacement, ok = m.replaced[node] {
		node = replacement
	}

	return node
}

// record notes that the anchored input node `in` is replaced by `out` in the merge result.
func (m *merger) record(in, out *yaml.Node) {
	if in.Kind == yaml.AliasNode || len(in.Anchor) == 0 {
		return
	}

	if m.replaced == nil {
		m.replaced = make(map[*yaml.Node]*yaml.Node)
	}

	m.replaced[in] = out
}

// merge recursively merges nodeB into nodeA, see [MergeYAMLNodes].
// The inputs are expanded trees, which do not contain nil or empty nodes.
func (m *merger) merge(nodeA, nodeB *yaml.Node) (*yaml.Node, error) {
	// aliases are resolved before comparing the kinds of both sides
	resolvedA := resolveAlias(nodeA)
	resolvedB := resolveAlias(nodeB)

	if resolvedA == nil || resolvedB == nil {
		return nil, fmt.Errorf("alias without target: %w", ErrNodeNil)
	}

	// only an anchor defined on nodeB itself is taken over, not the one of an alias target,
	// as that one is already defined elsewhere in the document
	anchorB := nodeB.Anchor

	// null replaces and is replaced by any kind of node, regardless of their anchors,
	// so that null always can be used to clear a node; the same holds for nodes tagged to replace
	replacing := isNullNode(resolvedA) || isNullNode(resolvedB) || m.replace[resolvedB]

	if !replacing && len(nodeA.Anchor) > 0 && len(anchorB) > 0 && nodeA.Anchor != anchorB {
		return nil, fmt.Errorf("%w (source %v, merge %v)",
			ErrUnequalNameAnchors,
			nodeA.Anchor,
			anchorB)
	}

	var res *yaml.Node
	var resErr error

	switch {
	case replacing:
		res = copyResolved(nodeB)
	case resolvedA.Kind != resolvedB.Kind:
		return nil, ErrNodeKindMismatch
	default:
		base := nodeA

		if nodeA.Kind == yaml.AliasNode {
			// the content of the alias target is merged into a copy, so the target stays unchanged
			// and its anchor remains at its original place
			tmp := *resolvedA
			tmp.Anchor = ""
			base = &tmp
		}

		res, resErr = m.mergeByKind(base, resolvedB)
	}

	if resErr != nil {
		return nil, resErr
	}

	// the anchor is set on the result only, the inputs must not be modified,
	// as they may still be referenced by other (intermediate) results
	if len(nodeA.Anchor) > 0 {
		res.Anchor = nodeA.Anchor
	} else {
		res.Anchor = anchorB
	}

	m.record(nodeA, res)
	m.record(nodeB, res)

	return res, nil
}

// redirectAliases returns a copy of root, in which all aliases referring to replaced nodes
// refer to their replacements. Unchanged parts of root are shared, not copied.
func (m *merger) redirectAliases(root *yaml.Node) *yaml.Node {
	if len(m.replaced) == 0 {
		return root
	}

	done := make(map[*yaml.Node]*yaml.Node)
	active := make(map[*yaml.Node]bool)
	m.redirected = done

	var visit func(node *yaml.Node) *yaml.Node

	visit = func(node *yaml.Node) *yaml.Node {
		if res, ok := done[node]; ok {
			return res
		}

		// guard against nodes containing aliases to themselves
		if active[node] {
			return node
		}

		active[node] = true
		defer delete(active, node)

		res := node

		switch {
		case node.Kind != yaml.AliasNode:
			res, _ = mapContent(node, func(child *yaml.Node) (*yaml.Node, error) { return visit(child), nil })
		case node.Alias != nil:
			if target := visit(m.follow(node.Alias)); target != node.Alias {
				tmp := *node
				tmp.Alias = target
				res = &tmp
			}
		}

		done[node] = res

		return res
	}

	return visit(root)
}

// mergeByKind dispatches the merge of nodeA and nodeB to the function handling their kind.
// Both nodes are no aliases and of the same kind.
func (m *merger) mergeByKind(nodeA, nodeB *yaml.Node) (*yaml.Node, error) {
	switch nodeA.Kind {
	case yaml.DocumentNode:
		return m.mergeDocumentNodes(nodeA, nodeB)
	case yaml.SequenceNode:
		return mergeSequenceNodes(nodeA, nodeB), nil
	case yaml.MappingNode:
		return m.mergeMappingNodes(nodeA, nodeB)
	case yaml.ScalarNode:
		ret := *nodeB

		return &ret, nil
	default:
		return nil, fmt.Errorf("unhandled node type %v: %w", nodeA.Kind, ErrNodeTypeUnhandled)
	}
}

// resolveAlias follows the alias chain of node and returns the first non-alias node.
func resolveAlias(node *yaml.Node) *yaml.Node {
	for node != nil && node.Kind == yaml.AliasNode {
		node = node.Alias
	}

	return node
}

// isNullNode reports whether node "is" or "is an alias to", a null scalar.
func isNullNode(node *yaml.Node) bool {
	node = resolveAlias(node)

	return node != nil && node.Kind == yaml.ScalarNode && node.ShortTag() == "!!null"
}

// copyResolved returns a copy of the node, resolving it first if it is an alias.
// The anchor of a resolved alias target is not copied, as it remains at its original place.
func copyResolved(node *yaml.Node) *yaml.Node {
	resolved := resolveAlias(node)

	if resolved == nil || resolved == node {
		ret := *node

		return &ret
	}

	ret := *resolved
	ret.Anchor = ""

	return &ret
}

func (m *merger) mergeDocumentNodes(nodeA, nodeB *yaml.Node) (*yaml.Node, error) {
	// this is the top level, the YAML library does not support multiple documents in one file
	if len(nodeA.Content) == 1 && len(nodeB.Content) == 1 {
		ret := *nodeA
		ret.Content = make([]*yaml.Node, 1)

		merged, mergedErr := m.merge(nodeA.Content[0], nodeB.Content[0])

		if mergedErr != nil {
			return nil, mergedErr
		}

		ret.Content[0] = merged

		return &ret, nil
	}

	return nil, ErrUnexpectedDocumentNodeConfiguration
}

func mergeSequenceNodes(nodeA, nodeB *yaml.Node) *yaml.Node {
	ret := *nodeA
	ret.Content = slices.Concat(nodeA.Content, nodeB.Content)

	return &ret
}

// rawScalarKey is the fallback representation of a scalar key that cannot be decoded
// into a comparable value.
type rawScalarKey struct {
	tag   string
	value string
}

// scalarKeyValue returns a comparable representation of a mapping key, resolving aliases.
// Two keys are equal if their decoded values are of the same type and value, e.g. `1` and `0x1`,
// but not `1` and `"1"`. The second return value is false for keys that are not scalars,
// as those cannot be decoded into Go types anyway.
func scalarKeyValue(node *yaml.Node) (any, bool) {
	node = resolveAlias(node)

	if node == nil || node.Kind != yaml.ScalarNode {
		return nil, false
	}

	var value any

	// the comparability check only guards against panics on ==, scalars decode to comparable types
	if err := node.Decode(&value); err != nil || (value != nil && !reflect.TypeOf(value).Comparable()) {
		return rawScalarKey{tag: node.ShortTag(), value: node.Value}, true
	}

	return value, true
}

// mergeAddValue merges value into all values of node whose keys are equal to key.
// If there is no such key, key and value are appended to node.
// YAML forbids equal keys in a mapping, but the parser accepts keys equal only after
// decoding, e.g. `1` and `0x1`. All of them are merged, so none keeps an outdated value.
func (m *merger) mergeAddValue(node, key, value *yaml.Node) error {
	matched := false
	keyValue, keyIsScalar := scalarKeyValue(key)

	for i := 0; keyIsScalar && i+1 < len(node.Content); i += 2 {
		if nodeKeyValue, ok := scalarKeyValue(node.Content[i]); ok && nodeKeyValue == keyValue {
			merged, mergedErr := m.merge(node.Content[i+1], value)

			if mergedErr != nil {
				return mergedErr
			}

			node.Content[i+1] = merged
			matched = true
		}
	}

	if !matched {
		node.Content = append(node.Content, key, value)
	}

	return nil
}

// isMergeKey reports whether node is a merge key (`<<`).
func isMergeKey(node *yaml.Node) bool {
	node = resolveAlias(node)

	return node != nil && node.Kind == yaml.ScalarNode && node.ShortTag() == "!!merge"
}

// hasMergeKey reports whether the mapping node contains a merge key.
func hasMergeKey(node *yaml.Node) bool {
	for i := 0; i+1 < len(node.Content); i += 2 {
		if isMergeKey(node.Content[i]) {
			return true
		}
	}

	return false
}

// mergeKeySources returns the mappings referenced by the value of a merge key,
// in the order of their precedence.
func mergeKeySources(value *yaml.Node) ([]*yaml.Node, error) {
	value = resolveAlias(value)

	switch {
	case value == nil:
		return nil, ErrNodeNil
	case isNullNode(value):
		return nil, nil
	case value.Kind == yaml.MappingNode:
		return []*yaml.Node{value}, nil
	case value.Kind == yaml.SequenceNode:
		sources := make([]*yaml.Node, 0, len(value.Content))

		for _, v := range value.Content {
			if v = resolveAlias(v); v == nil || v.Kind != yaml.MappingNode {
				return nil, fmt.Errorf("%w: sequence elements must be mappings", ErrInvalidMergeKey)
			}

			sources = append(sources, v)
		}

		return sources, nil
	default:
		return nil, fmt.Errorf("%w: value must be a mapping or a sequence of mappings", ErrInvalidMergeKey)
	}
}

// hasKey reports whether the key-value list content contains a key equal to key.
func hasKey(content []*yaml.Node, key *yaml.Node) bool {
	keyValue, keyIsScalar := scalarKeyValue(key)

	for i := 0; keyIsScalar && i+1 < len(content); i += 2 {
		if contentKeyValue, ok := scalarKeyValue(content[i]); ok && contentKeyValue == keyValue {
			return true
		}
	}

	return false
}

// expander replaces the merge keys of a node tree by the key-value pairs they provide.
// Unchanged parts of the tree are shared, not copied.
type expander struct {
	// finals maps the mappings referred to by merge keys to their content to merge,
	// if nil, merge keys are dropped.
	finals map[*yaml.Node]*yaml.Node

	// done maps the already handled nodes to their expanded versions.
	done map[*yaml.Node]*yaml.Node

	// active contains the nodes currently being expanded, i.e. the ancestors of the current node.
	active map[*yaml.Node]bool

	// targets maps the mappings referred to by merge keys to their expanded versions.
	targets map[*yaml.Node]*yaml.Node

	// replace contains the expanded nodes, that were tagged to replace the nodes they overlay.
	replace map[*yaml.Node]bool
}

// expand returns the node with all merge keys of it and its descendants resolved
// and replace tags removed.
func (e *expander) expand(node *yaml.Node) (*yaml.Node, error) {
	if node == nil {
		return nil, ErrNodeNil
	}

	if res, ok := e.done[node]; ok {
		return res, nil
	}

	// only reachable through an alias to an ancestor, merging an ancestor is checked in expandMapping
	if e.active[node] {
		return node, nil
	}

	replacing := node.Tag == replaceTag

	if replacing && node.Kind != yaml.SequenceNode && node.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("%w (line %v, column %v)", ErrInvalidReplaceTag, node.Line, node.Column)
	}

	e.active[node] = true
	defer delete(e.active, node)

	var res *yaml.Node
	var resErr error

	switch {
	case node.Kind == yaml.AliasNode:
		res, resErr = e.expandAlias(node)
	case node.Kind == yaml.MappingNode && hasMergeKey(node):
		res, resErr = e.expandMapping(node)
	default:
		res, resErr = mapContent(node, e.expand)
	}

	if resErr != nil {
		return nil, resErr
	}

	if replacing {
		if res == node {
			tmp := *node
			res = &tmp
		}

		res.Tag = ""
		e.replace[res] = true
	}

	e.done[node] = res

	return res, nil
}

// expandAlias lets the alias refer to the expanded version of its target.
func (e *expander) expandAlias(node *yaml.Node) (*yaml.Node, error) {
	if node.Alias == nil {
		return node, nil
	}

	target, targetErr := e.expand(node.Alias)

	if targetErr != nil {
		return nil, targetErr
	}

	if target == node.Alias {
		return node, nil
	}

	ret := *node
	ret.Alias = target

	return &ret, nil
}

// mapContent applies f to all children of node. If any child changes, a copy of node
// with the changed children is returned, otherwise node itself.
func mapContent(node *yaml.Node, f func(*yaml.Node) (*yaml.Node, error)) (*yaml.Node, error) {
	var content []*yaml.Node

	for idx, child := range node.Content {
		mapped, mapErr := f(child)

		if mapErr != nil {
			return nil, mapErr
		}

		if mapped != child {
			if content == nil {
				content = slices.Clone(node.Content)
			}

			content[idx] = mapped
		}
	}

	if content == nil {
		return node, nil
	}

	ret := *node
	ret.Content = content

	return &ret, nil
}

// expandMapping replaces the merge keys of the mapping node by the key-value pairs they provide.
// Following the YAML merge key specification, keys defined in the mapping itself take precedence
// over merged ones, and earlier merged mappings over later ones.
func (e *expander) expandMapping(node *yaml.Node) (*yaml.Node, error) {
	ret := *node
	ret.Content = make([]*yaml.Node, 0, len(node.Content))

	var sources []*yaml.Node

	for idx := 0; idx+1 < len(node.Content); idx += 2 {
		if isMergeKey(node.Content[idx]) {
			s, sErr := mergeKeySources(node.Content[idx+1])

			if sErr != nil {
				return nil, sErr
			}

			sources = append(sources, s...)

			continue
		}

		key, keyErr := e.expand(node.Content[idx])

		if keyErr != nil {
			return nil, keyErr
		}

		value, valueErr := e.expand(node.Content[idx+1])

		if valueErr != nil {
			return nil, valueErr
		}

		ret.Content = append(ret.Content, key, value)
	}

	for _, source := range sources {
		if e.active[source] {
			return nil, fmt.Errorf("%w: mapping merges itself", ErrInvalidMergeKey)
		}

		expanded, expandErr := e.expand(source)

		if expandErr != nil {
			return nil, expandErr
		}

		e.targets[source] = expanded

		entries, entriesErr := e.entries(source)

		if entriesErr != nil {
			return nil, entriesErr
		}

		for i := 0; i+1 < len(entries); i += 2 {
			if !hasKey(ret.Content, entries[i]) {
				ret.Content = append(ret.Content, entries[i], entries[i+1])
			}
		}
	}

	return &ret, nil
}

// entries returns the key-value pairs the merge target provides.
// Without known final content, e.g. in the first iteration, there are none.
func (e *expander) entries(target *yaml.Node) ([]*yaml.Node, error) {
	final := resolveAlias(e.finals[target])

	switch {
	case final == nil || isNullNode(final):
		return nil, nil
	case final.Kind == yaml.MappingNode:
		return final.Content, nil
	default:
		return nil, fmt.Errorf("%w: merged node is not a mapping anymore", ErrInvalidMergeKey)
	}
}

// equalFinals reports whether both maps of merge targets have equal content.
// Both maps contain the same targets, as all iterations work on the same sources.
func equalFinals(a, b map[*yaml.Node]*yaml.Node) bool {
	seen := make(map[[2]*yaml.Node]bool)

	for k, v := range a {
		if !equalNodes(v, b[k], seen) {
			return false
		}
	}

	return true
}

// equalNodes reports whether both nodes are structurally equal, following aliases.
func equalNodes(nodeA, nodeB *yaml.Node, seen map[[2]*yaml.Node]bool) bool {
	if nodeA == nodeB {
		return true
	}

	if nodeA == nil || nodeB == nil {
		return false
	}

	// pairs already compared or being compared are considered equal, guarding against cycles
	if seen[[2]*yaml.Node{nodeA, nodeB}] {
		return true
	}

	seen[[2]*yaml.Node{nodeA, nodeB}] = true

	if nodeA.Kind != nodeB.Kind ||
		nodeA.ShortTag() != nodeB.ShortTag() ||
		nodeA.Value != nodeB.Value ||
		nodeA.Anchor != nodeB.Anchor ||
		len(nodeA.Content) != len(nodeB.Content) ||
		!equalNodes(nodeA.Alias, nodeB.Alias, seen) {

		return false
	}

	for i := range nodeA.Content {
		if !equalNodes(nodeA.Content[i], nodeB.Content[i], seen) {
			return false
		}
	}

	return true
}

func (m *merger) mergeMappingNodes(nodeA, nodeB *yaml.Node) (*yaml.Node, error) {
	ret := *nodeA
	ret.Content = make([]*yaml.Node, 0, len(nodeA.Content)+len(nodeB.Content))
	ret.Content = append(ret.Content, nodeA.Content...)

	for i := 0; i+1 < len(nodeB.Content); i += 2 {
		if mergeErr := m.mergeAddValue(&ret, nodeB.Content[i], nodeB.Content[i+1]); mergeErr != nil {
			return nil, mergeErr
		}
	}

	return &ret, nil
}
