package tests

import (
	"context"
	"os"
	"testing"
)

func FuzzParseCoverageJSON(f *testing.F) {
	fixture, err := os.ReadFile("testdata/coverage.py.json")
	if err != nil {
		f.Fatal(err)
	}
	f.Add(fixture)
	for _, seed := range []string{"", "{}", `{"meta":{"version":"7.6.10"},"files":{}}`, `{"files":{"a.py":{}}}`} {
		f.Add([]byte(seed))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		lookups := 0
		resolve := func(name string) (string, bool) {
			lookups++
			return name, true
		}
		p, err := parseCoverageJSON(context.Background(), data, resolve)
		if lookups > maxLookups {
			t.Fatalf("%d lookups", lookups)
		}
		if err != nil {
			if p != nil {
				t.Fatal("partial coverage after an error")
			}
			return
		}
		if p == nil || p.mode != "set" || p.inModules < len(p.blocks) || p.files < p.inModules {
			t.Fatalf("invalid profile: %+v", p)
		}
		for _, blocks := range p.blocks {
			for k, b := range blocks {
				if k.startLine < 1 || k.endLine > maxLine || k.endLine < k.startLine || b == nil || b.stmts < 1 || b.stmts > maxLine {
					t.Fatalf("invalid block: %+v, %+v", k, b)
				}
			}
		}
	})
}
