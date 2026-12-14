package registry

import (
	"fmt"

	"github.com/SETA1609/riftweave-core/backend/internal/adapter"
	"strings"
)

// Rewrite copies a schema with every $ref pointing into $defs, and drops $schema. `local` is the
// prefix a `#/definitions/` ref gets in the file it came from.
func Rewrite(node any, local string) any {
	switch value := node.(type) {
	case map[string]any:
		var copied = make(map[string]any, len(value))
		for key, child := range value {
			if key == keywordSchema {
				continue
			}
			if target, isText := child.(string); isText && key == keywordRef {
				copied[key] = retarget(target, local)
				continue
			}
			copied[key] = Rewrite(child, local)
		}
		return copied
	case []any:
		var copied = make([]any, len(value))
		for index, child := range value {
			copied[index] = Rewrite(child, local)
		}
		return copied
	}
	return node
}

// The schema keywords Rewrite treats, and the prefixes of the refs it retargets.
const (
	keywordSchema = "$schema"
	keywordRef    = "$ref"
)

func retarget(target, local string) string {
	if into, known := adapter.Retarget(target, local, defsPrefix); known {
		return into
	}
	return target
}

// Standalone adds to a schema, under $defs, every definition it reaches: from pool, or own first.
func Standalone(schema, pool, own map[string]any) (map[string]any, error) {
	var defs = map[string]any{}
	var pending = []any{schema}
	for len(pending) > 0 {
		var node = pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		children, err := reach(node, pool, own, defs)
		if err != nil {
			return nil, err
		}
		pending = append(pending, children...)
	}
	var copied = make(map[string]any, len(schema)+1)
	for key, value := range schema {
		copied[key] = value
	}
	if len(defs) > 0 {
		copied["$defs"] = defs
	}
	return copied, nil
}

// reach returns the children to visit next, and records the definition a $ref names.
func reach(node any, pool, own, defs map[string]any) ([]any, error) {
	switch value := node.(type) {
	case map[string]any:
		var children []any
		if target, ok := value["$ref"].(string); ok {
			definition, isNew, err := resolve(target, pool, own, defs)
			if err != nil {
				return nil, err
			}
			if isNew {
				children = append(children, definition)
			}
		}
		for _, child := range value {
			children = append(children, child)
		}
		return children, nil
	case []any:
		return value, nil
	}
	return nil, nil
}

// resolve finds the definition a $ref names and records it in defs; isNew is false when it was
// already recorded.
func resolve(target string, pool, own, defs map[string]any) (definition any, isNew bool, err error) {
	name, local := strings.CutPrefix(target, defsPrefix)
	if !local {
		return nil, false, fmt.Errorf("$ref %q points outside the contract and schema.json", target)
	}
	if _, seen := defs[name]; seen {
		return nil, false, nil
	}
	definition, found := own[name]
	if !found {
		definition, found = pool[name]
	}
	if !found {
		return nil, false, fmt.Errorf("$ref %q names no definition", target)
	}
	defs[name] = definition
	return definition, true, nil
}
