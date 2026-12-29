package tests

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"io"
	"path"
	"strings"
)

// coverage.py 7.6.10 (format 3). Regions repeat the file's lines and
// percent_covered can include branches, so read only the file-level fields.
type jsonCoverageFile struct {
	Executed []int `json:"executed_lines"`
	Missing  []int `json:"missing_lines"`
	Summary  struct {
		Statements *int `json:"num_statements"`
		Covered    *int `json:"covered_lines"`
	} `json:"summary"`
}

// Check the nesting limit even inside fields we don't use, such as contexts.
func checkJSONDepth(ctx context.Context, data []byte) error {
	d := jsontext.NewDecoder(bytes.NewReader(data))
	for n := 0; ; n++ {
		if n%4096 == 0 && ctx.Err() != nil {
			return ctx.Err()
		}
		_, err := d.ReadToken()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if d.StackDepth() > maxDepth {
			return fmt.Errorf("JSON nested more than %d deep", maxDepth)
		}
	}
}

func parseCoverageJSON(ctx context.Context, data []byte, resolve pathResolver) (*profile, error) {
	if err := checkJSONDepth(ctx, data); err != nil {
		return nil, err
	}
	var doc struct {
		Meta struct {
			Version string `json:"version"`
		} `json:"meta"`
		Files map[string]jsonCoverageFile `json:"files"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	if doc.Meta.Version == "" || doc.Files == nil {
		return nil, fmt.Errorf("missing coverage.py metadata or files")
	}

	p := &profile{mode: "set", files: len(doc.Files), blocks: map[string]map[blockKey]*block{}}
	budget := maxLookups
	for name, file := range doc.Files {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if name == "" || len(name) > maxNameBytes {
			return nil, fmt.Errorf("missing or overlong file name")
		}
		blocks, err := file.blocks()
		if err != nil {
			return nil, err
		}
		name = path.Clean(strings.ReplaceAll(name, `\`, "/"))
		rel, ok := find(name, nil, resolve, &budget)
		if budget < 0 {
			return nil, fmt.Errorf("more than %d file lookups", maxLookups)
		}
		if !ok {
			p.inModules++
			continue
		}
		if _, exists := p.blocks[rel]; exists {
			return nil, fmt.Errorf("multiple entries for %q", rel)
		}
		p.blocks[rel] = blocks
	}
	p.inModules += len(p.blocks)
	return p, nil
}

// executed_lines can include lines without a statement, even line 1 of an
// empty module. The summary counts statements. Keep the last line of each
// group for the freshness check in tallies, which tests the end of each block.
func (f jsonCoverageFile) blocks() (map[blockKey]*block, error) {
	total, covered := f.Summary.Statements, f.Summary.Covered
	if total == nil || covered == nil || f.Executed == nil || f.Missing == nil ||
		*covered < 0 || *covered > len(f.Executed) || *total != *covered+len(f.Missing) {
		return nil, fmt.Errorf("invalid coverage.py statement counts")
	}
	if err := f.checkLines(); err != nil {
		return nil, err
	}
	blocks := map[blockKey]*block{}
	if *covered > 0 {
		lines := f.Executed
		blocks[blockKey{lines[0], 0, lines[len(lines)-1], 0}] = &block{stmts: *covered, covered: true}
	}
	if lines := f.Missing; len(lines) > 0 {
		blocks[blockKey{lines[0], 0, lines[len(lines)-1], 0}] = &block{stmts: len(lines)}
	}
	return blocks, nil
}

// The arrays emitted by coverage.py are sorted, disjoint sets of line numbers.
func (f jsonCoverageFile) checkLines() error {
	for _, lines := range [][]int{f.Executed, f.Missing} {
		last := 0
		for _, n := range lines {
			if n <= last || n > maxLine {
				return fmt.Errorf("invalid coverage.py line number")
			}
			last = n
		}
	}
	executed := f.Executed
	for _, n := range f.Missing {
		for len(executed) > 0 && executed[0] < n {
			executed = executed[1:]
		}
		if len(executed) > 0 && executed[0] == n {
			return fmt.Errorf("line both executed and missing")
		}
	}
	return nil
}
