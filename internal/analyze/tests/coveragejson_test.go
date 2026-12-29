package tests

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/Git-Hospital/githealthcheck/internal/facts"
	"github.com/Git-Hospital/githealthcheck/internal/report"
)

// coverage.py 7.6.10, the same three files and one call as coverage.py.xml.
// The empty __init__.py has executed_lines [1] but no statements.
func TestCoveragePyJSON(t *testing.T) {
	data, err := os.ReadFile("testdata/coverage.py.json")
	if err != nil {
		t.Fatal(err)
	}
	xml, err := os.ReadFile("testdata/coverage.py.xml")
	if err != nil {
		t.Fatal(err)
	}
	rf := repoOf(
		facts.File{Path: "src/calc/__init__.py", Language: "python", Package: "src/calc"},
		facts.File{Path: "src/calc/ops.py", Language: "python", Package: "src/calc", Lines: 8},
		facts.File{Path: "src/calc/unused.py", Language: "python", Package: "src/calc", Lines: 3},
	)
	for _, tc := range []struct {
		name, format string
		data         []byte
		reason       report.NullReason
	}{
		{"XML", "cobertura", xml, ""},
		{"JSON", "coverage.py-json", data, ""},
		{"missing file", "coverage.py-json", bytes.Replace(data, []byte("unused.py"), []byte("gone.py"), 1), report.StaleCoverageReport},
		{"past EOF", "coverage.py-json", bytes.Replace(data, []byte("[6, 7, 8]"), []byte("[6, 7, 9]"), 1), report.StaleCoverageReport},
		{"other JSON", "", []byte(`{"files":{"example.py":{}}}`), report.InvalidCoverageReport},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rf.Coverage = &facts.Coverage{Name: "report", Data: tc.data}
			r := (Analyzer{}).Run(context.Background(), rf)
			m := r.Metrics[StatementCoverage]
			if r.Coverage == nil || r.Coverage.Format != tc.format || m.Reason != tc.reason {
				t.Fatalf("input %+v, measurement %+v", r.Coverage, m)
			}
			if tc.reason != "" {
				if !m.IsNull() || len(r.Findings) != 0 {
					t.Errorf("unexpected measurement or findings: %+v", r)
				}
				return
			}
			want := []string{LowCoverage + " src/calc", UncoveredFile + " src/calc/unused.py"}
			if value(t, m) != 1.0/3 || counts(r.Coverage) != [3]int{3, 3, 3} || !slices.Equal(ids(r.Findings), want) {
				t.Errorf("coverage %+v, findings %+v", m, r.Findings)
			}
		})
	}
}

func TestCoverageJSONBounds(t *testing.T) {
	const src = ` {"meta":{"version":"7.6.10"},"files":{"a.py":{"executed_lines":[1,2],"missing_lines":[3],"summary":{"num_statements":3,"covered_lines":2}}}}`
	nested := func(n int) string {
		return strings.Replace(src, `"files"`, `"other":`+strings.Repeat("[", n)+"0"+strings.Repeat("]", n)+`,"files"`, 1)
	}
	for _, tc := range []struct {
		name, data string
		valid      bool
	}{
		{"depth at limit", nested(maxDepth - 1), true},
		{"depth over limit", nested(maxDepth), false},
		{"long name", strings.Replace(src, "a.py", strings.Repeat("a", maxNameBytes+1), 1), false},
		{"line at limit", strings.Replace(src, "[3]", fmt.Sprintf("[%d]", maxLine), 1), true},
		{"line over limit", strings.Replace(src, "[3]", fmt.Sprintf("[%d]", maxLine+1), 1), false},
		{"line zero", strings.Replace(src, "[1,2]", "[0,2]", 1), false},
		{"duplicate", strings.Replace(src, "[1,2]", "[2,2]", 1), false},
		{"overlap", strings.Replace(src, "[3]", "[1]", 1), false},
		{"counts", strings.Replace(src, `"num_statements":3`, `"num_statements":1`, 1), false},
		{"missing count", strings.Replace(src, `,"covered_lines":2`, "", 1), false},
		{"missing array", strings.Replace(src, `"missing_lines":[3],`, "", 1), false},
		{"trailing JSON", src + "{}", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, err := parseCoverageJSON(t.Context(), []byte(tc.data), in("a.py"))
			if (err == nil) != tc.valid || (p != nil) != tc.valid {
				t.Errorf("profile %+v, err %v", p, err)
			}
		})
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if p, err := parseCoverageJSON(ctx, []byte(src), in("a.py")); p != nil || err != context.Canceled {
		t.Errorf("cancelled: %+v, err %v", p, err)
	}
}
