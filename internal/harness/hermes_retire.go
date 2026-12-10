package harness

import (
	"bytes"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

const hermesPluginID = "ryoku-oni"

type yamlCut struct {
	start, end int
	text       string
}

// retireHermesPlugin removes only our activation entries. YAML is parsed to
// locate values, but never re-encoded: unrelated bytes, comments and order stay.
func retireHermesPlugin(rec Record, home string) error {
	path := filepath.Join(hermesHome(rec, home), "config.yaml")
	before, err := readState(path)
	if err != nil || !before.exists {
		return err
	}
	after, err := dropHermesActivation(before.data)
	if err != nil {
		return conflictf("%s: cannot safely remove Oni's plugin registration: %v", path, err)
	}
	if bytes.Equal(before.data, after) {
		return nil
	}
	return publishFile(path, before, after)
}

func dropHermesActivation(content []byte) ([]byte, error) {
	var doc yaml.Node
	decoder := yaml.NewDecoder(bytes.NewReader(content))
	if err := decoder.Decode(&doc); err == io.EOF {
		return content, nil
	} else if err != nil {
		return nil, err
	}
	var extra yaml.Node
	if err := decoder.Decode(&extra); err != io.EOF {
		return nil, fmt.Errorf("expected one YAML document")
	}
	if len(doc.Content) == 0 {
		return content, nil
	}
	_, plugins, shared, err := yamlLookup(doc.Content[0], "plugins", map[*yaml.Node]bool{})
	if err != nil || plugins == nil {
		return content, err
	}
	lines := splitLines(content)
	var cuts []yamlCut
	for _, field := range []string{"enabled", "disabled"} {
		key, list, inherited, err := yamlLookup(plugins, field, map[*yaml.Node]bool{})
		if err != nil {
			return nil, err
		}
		if list == nil || !yamlHasPlugin(list, map[*yaml.Node]bool{}) {
			continue
		}
		if shared || inherited || plugins.Anchor != "" || list.Anchor != "" || list.Kind != yaml.SequenceNode || list.Style&yaml.TaggedStyle != 0 {
			return nil, fmt.Errorf("plugins.%s uses an alias, anchor or unsupported sequence", field)
		}
		var owned []int
		for i, item := range list.Content {
			if yamlHasPlugin(item, map[*yaml.Node]bool{}) {
				if item.Kind != yaml.ScalarNode || item.Tag != "!!str" || item.Value != hermesPluginID || item.Anchor != "" || item.Style&yaml.TaggedStyle != 0 {
					return nil, fmt.Errorf("plugins.%s contains a shared or non-scalar Oni entry", field)
				}
				owned = append(owned, i)
			}
		}
		if list.Style&yaml.FlowStyle != 0 {
			commas, err := yamlFlowCommas(content, yamlOffset(lines, list))
			if err != nil || len(commas) < len(list.Content)-1 {
				return nil, fmt.Errorf("unsupported flow sequence at plugins.%s", field)
			}
			used := map[int]bool{}
			for _, i := range owned {
				start, end, err := yamlScalarSpan(content, lines, list.Content[i])
				if err != nil {
					return nil, err
				}
				cuts = append(cuts, yamlCut{start: start, end: end})
				comma := -1
				if i < len(list.Content)-1 {
					comma = commas[i]
				} else if i > 0 {
					comma = commas[i-1]
				}
				if comma >= 0 && !used[comma] {
					cuts = append(cuts, yamlCut{start: comma, end: comma + 1})
					used[comma] = true
				}
			}
		} else {
			if len(owned) == len(list.Content) {
				_, end, err := yamlScalarSpan(content, lines, key)
				if err != nil {
					return nil, err
				}
				for end < len(content) && (content[end] == ' ' || content[end] == '\t') {
					end++
				}
				if end >= len(content) || content[end] != ':' {
					return nil, fmt.Errorf("cannot locate plugins.%s key", field)
				}
				cuts = append(cuts, yamlCut{start: end + 1, end: end + 1, text: " []"})
			}
			for _, i := range owned {
				item := list.Content[i]
				start, end, err := yamlScalarSpan(content, lines, item)
				if err != nil {
					return nil, err
				}
				line := lines[item.Line-1]
				prefix := content[line.start:start]
				if strings.TrimSpace(string(prefix)) != "-" {
					return nil, fmt.Errorf("unsupported block sequence at plugins.%s", field)
				}
				tail := strings.TrimSpace(string(content[end : line.start+len(line.text)]))
				if tail == "" {
					cuts = append(cuts, yamlCut{start: line.start, end: line.end})
				} else if strings.HasPrefix(tail, "#") {
					dash := line.start + bytes.IndexByte(prefix, '-')
					cuts = append(cuts, yamlCut{start: dash, end: end})
				} else {
					return nil, fmt.Errorf("unsupported plugin entry suffix")
				}
			}
		}
		list.Content = slices.DeleteFunc(list.Content, func(item *yaml.Node) bool {
			return item.Kind == yaml.ScalarNode && item.Tag == "!!str" && item.Value == hermesPluginID
		})
	}
	if len(cuts) == 0 {
		return content, nil
	}
	sort.Slice(cuts, func(i, j int) bool { return cuts[i].start > cuts[j].start })
	after := bytes.Clone(content)
	for _, cut := range cuts {
		after = slices.Replace(after, cut.start, cut.end, []byte(cut.text)...)
	}
	var checked yaml.Node
	if err := yaml.Unmarshal(after, &checked); err != nil {
		return nil, fmt.Errorf("removal would change the YAML structure: %w", err)
	}
	if !sameYAMLValue(&doc, &checked) {
		return nil, fmt.Errorf("removal would change unrelated YAML values")
	}
	return after, nil
}

func sameYAMLValue(a, b *yaml.Node) bool {
	if a.Kind != b.Kind || a.Tag != b.Tag || a.Value != b.Value || a.Anchor != b.Anchor || len(a.Content) != len(b.Content) {
		return false
	}
	for i, child := range a.Content {
		if !sameYAMLValue(child, b.Content[i]) {
			return false
		}
	}
	return true
}

// yamlLookup follows merge/alias nodes for detection only. A value reached that
// way is shared, and callers refuse to mutate it. Cycles are conflicts.
func yamlLookup(node *yaml.Node, key string, seen map[*yaml.Node]bool) (*yaml.Node, *yaml.Node, bool, error) {
	if node == nil {
		return nil, nil, false, nil
	}
	if seen[node] {
		return nil, nil, false, fmt.Errorf("cyclic YAML alias")
	}
	seen[node] = true
	defer delete(seen, node)
	if node.Kind == yaml.AliasNode {
		k, v, _, err := yamlLookup(node.Alias, key, seen)
		return k, v, true, err
	}
	if node.Kind != yaml.MappingNode {
		return nil, nil, false, nil
	}
	var foundKey, found *yaml.Node
	for i := 0; i < len(node.Content); i += 2 {
		k, v := node.Content[i], node.Content[i+1]
		if k.Value == key {
			if found != nil {
				return nil, nil, false, fmt.Errorf("duplicate YAML key %s", key)
			}
			foundKey, found = k, v
		}
	}
	if found != nil {
		return foundKey, found, node.Anchor != "" || node.Style&yaml.TaggedStyle != 0, nil
	}
	for i := 0; i < len(node.Content); i += 2 {
		if node.Content[i].Tag != "!!merge" {
			continue
		}
		merge := node.Content[i+1]
		values := []*yaml.Node{merge}
		if merge.Kind == yaml.SequenceNode {
			values = merge.Content
		}
		for _, value := range values {
			k, v, _, err := yamlLookup(value, key, seen)
			if err != nil || v != nil {
				return k, v, true, err
			}
		}
	}
	return nil, nil, false, nil
}

func yamlHasPlugin(node *yaml.Node, seen map[*yaml.Node]bool) bool {
	if node == nil || seen[node] {
		return false
	}
	seen[node] = true
	if node.Kind == yaml.ScalarNode && node.Tag == "!!str" && node.Value == hermesPluginID {
		return true
	}
	if node.Kind == yaml.AliasNode && yamlHasPlugin(node.Alias, seen) {
		return true
	}
	for _, child := range node.Content {
		if yamlHasPlugin(child, seen) {
			return true
		}
	}
	return false
}

func yamlOffset(lines []textLine, node *yaml.Node) int {
	line := lines[node.Line-1]
	column := 1
	for offset := range line.text {
		if column == node.Column {
			return line.start + offset
		}
		column++
	}
	return line.start + len(line.text)
}

func yamlScalarSpan(content []byte, lines []textLine, node *yaml.Node) (int, int, error) {
	start := yamlOffset(lines, node)
	end := start
	if node.Kind != yaml.ScalarNode || node.Anchor != "" || node.Style&yaml.TaggedStyle != 0 {
		return 0, 0, fmt.Errorf("unsupported YAML scalar")
	}
	lineEnd := lines[node.Line-1].start + len(lines[node.Line-1].text)
	if node.Style&(yaml.SingleQuotedStyle|yaml.DoubleQuotedStyle) != 0 {
		quote := content[start]
		for end = start + 1; end < lineEnd; end++ {
			if quote == '"' && content[end] == '\\' {
				end++
			} else if content[end] == quote {
				if quote == '\'' && end+1 < lineEnd && content[end+1] == quote {
					end++
					continue
				}
				return start, end + 1, nil
			}
		}
		return 0, 0, fmt.Errorf("multiline YAML plugin entry")
	}
	if node.Style != 0 || !bytes.HasPrefix(content[start:], []byte(node.Value)) {
		return 0, 0, fmt.Errorf("unsupported YAML plugin entry")
	}
	return start, start + len(node.Value), nil
}

func yamlFlowCommas(content []byte, start int) ([]int, error) {
	if content[start] != '[' {
		return nil, fmt.Errorf("unsupported flow sequence")
	}
	var commas []int
	depth := 0
	var quote byte
	for i := start; i < len(content); i++ {
		c := content[i]
		if quote != 0 {
			if quote == '"' && c == '\\' {
				i++
			} else if c == quote {
				if quote == '\'' && i+1 < len(content) && content[i+1] == quote {
					i++
				} else {
					quote = 0
				}
			}
			continue
		}
		switch c {
		case '\'', '"':
			quote = c
		case '#':
			if i > start && !strings.ContainsRune(" \t\r\n,[]{}", rune(content[i-1])) {
				continue
			}
			for i < len(content) && content[i] != '\n' {
				i++
			}
		case '[', '{':
			depth++
		case ']', '}':
			depth--
			if depth == 0 {
				return commas, nil
			}
		case ',':
			if depth == 1 {
				commas = append(commas, i)
			}
		}
	}
	return nil, fmt.Errorf("unterminated flow sequence")
}
