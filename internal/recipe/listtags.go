package recipe

import (
	"fmt"
	"strings"

	"github.com/goccy/go-yaml/ast"
)

// A YAML tag standing where a recipe has a list, refused before the decoder
// meets it.
//
// The decoder takes anything with a tag for a list when a list is due, and
// dereferences nil when what follows the tag is not one: "targets: ! " or
// "damage: !!str all" (goccy/go-yaml v1.19.2). decodeStrict turns a crash in
// there into a refusal, and for this crash that is not enough. On Windows the
// system writes the exception onto the stack of the goroutine, and on a
// processor whose saved state is large - AVX-512, AMX - it does not fit, so the
// Go runtime ends the whole program and nothing gets to recover
// (golang/go#81238). A recipe is a file somebody else wrote, so it may not
// reach that point.

// tagWithoutAList is the sentence about the first tag that stands where a list
// belongs and has no list after it, or nothing when the document has none.
func tagWithoutAList(body ast.Node) string {
	if body == nil {
		return ""
	}
	found := &listTags{lists: listNames(), anchored: map[string]string{}}
	ast.Walk(found, body)
	// An alias is judged last, because the decoder reads the settings in the
	// order the recipe declares them and not in the order of the file - so an
	// alias may be read after an anchor that stands below it.
	for _, a := range found.aliases {
		if tag, ok := found.anchored[a.name]; ok {
			found.report(a.key, a.line, tag)
		}
	}
	return found.said
}

// listTags looks for such tags. It visits every node of the document.
type listTags struct {
	// lists are the names of the settings that hold a list.
	lists map[string]bool
	// anchored is the tag held by each anchor whose value is a tag with no list.
	anchored map[string]string
	// aliases are the ones standing where a list belongs.
	aliases []listAlias

	line int
	said string
}

type listAlias struct {
	key, name string
	line      int
}

// Visit is asked about every node, and about nil once a node is done.
func (l *listTags) Visit(n ast.Node) ast.Visitor {
	switch n := n.(type) {
	case *ast.AnchorNode:
		if tag, ok := bareTag(n.Value); ok && n.Name != nil {
			l.anchored[n.Name.GetToken().Value] = tag
		}
	case *ast.MappingValueNode:
		key, list := l.listKey(n.Key)
		if !list {
			break
		}
		line := n.GetToken().Position.Line
		if tag, ok := bareTag(n.Value); ok {
			l.report(key, line, tag)
		}
		if alias, ok := n.Value.(*ast.AliasNode); ok && alias.Value != nil {
			l.aliases = append(l.aliases, listAlias{key: key, name: alias.Value.GetToken().Value, line: line})
		}
	}
	return l
}

// report keeps the sentence about the place nearest the top of the file.
func (l *listTags) report(key string, line int, tag string) {
	if l.said != "" && l.line <= line {
		return
	}
	l.line = line
	l.said = fmt.Sprintf("line %d: %s holds a list, and the YAML tag %s stands there with no list after it. "+
		"Write the entries below it, each on a line starting with a hyphen, or take the tag out", line, key, tag)
}

// listKey is the name of a setting, and whether it holds a list.
//
// A key may carry an anchor, a tag or the ? marker of its own, so the name is
// looked for under them. A key that is an alias could be any name at all, and
// is taken for a list.
func (l *listTags) listKey(n ast.Node) (string, bool) {
	for {
		switch key := n.(type) {
		case *ast.MappingKeyNode:
			n = key.Value
		case *ast.AnchorNode:
			n = key.Value
		case *ast.TagNode:
			n = key.Value
		case *ast.AliasNode:
			return "this setting", true
		case nil:
			return "", false
		default:
			name := key.GetToken().Value
			return name, l.lists[name]
		}
	}
}

// bareTag is the tag a value starts with, when no list follows it.
//
// The question is the one the decoder asks, down to its type: a tag followed by
// an anchor followed by a list is refused here because it crashes there.
func bareTag(n ast.Node) (string, bool) {
	for {
		switch value := n.(type) {
		case *ast.AnchorNode:
			n = value.Value
		case *ast.TagNode:
			if _, list := value.Value.(ast.ArrayNode); !list {
				return value.Start.Value, true
			}
			n = value.Value
		default:
			return "", false
		}
	}
}

// listNames are the names of every setting of a recipe that holds a list, from
// the structures that read it - a list added there is covered here.
func listNames() map[string]bool {
	names := map[string]bool{}
	for key, list := range settings() {
		if list {
			names[key[strings.LastIndex(key, ".")+1:]] = true
		}
	}
	return names
}
