package mcp

import "testing"

func TestHintsHelperRefusesAtLoad(t *testing.T) {
	for name, tool := range map[string]*Tool{
		"no hints":              {Name: "a", Title: "A tool", Class: ReadOnly},
		"no title":              {Name: "a", Class: ReadOnly, Hints: hints(true, false, true, false)},
		"read-only destructive": {Name: "a", Title: "A tool", Class: ReadOnly, Hints: hints(true, true, true, false)},
		"class disagrees":       {Name: "a", Title: "A tool", Class: Approval, Hints: hints(true, false, true, false)},
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s: loaded", name)
				}
			}()
			tool.verify()
		}()
	}
}
