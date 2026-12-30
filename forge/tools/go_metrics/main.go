// card: C1-9
// C1-9: Go cyclomatic complexity, exact CRAP and statement coverage.
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"math/big"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type limits struct{ crap, cyclomatic, coverage int }
type row struct {
	Unit    string `json:"unit"`
	Ceiling *int   `json:"ceiling"`
	Floor   *int   `json:"floor"`
}
type position struct{ line, col int }
type block struct {
	start, end        position
	statements, count int
}
type function struct {
	name       string
	start, end position
	complexity int
	defaults   int
	nonempty   bool
}

// showDefaults is the -defaults flag: crap4go counts a default clause as one more
// complexity (measured 15.12.2026: CheckArgs 11 vs 10), so the cross-check needs the count.
var showDefaults bool

func readLimits(path string) (limits, error) {
	var data struct {
		Rows map[string]row `json:"rows"`
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return limits{}, err
	}
	if err = json.Unmarshal(b, &data); err != nil {
		return limits{}, err
	}
	c, a, v := data.Rows["crap_limit"], data.Rows["go_cyclomatic"], data.Rows["go_coverage"]
	if c.Unit != "limit" || a.Unit != "limit" || v.Unit != "limit" || c.Ceiling == nil || a.Ceiling == nil || v.Floor == nil || *c.Ceiling < 0 || *a.Ceiling < 0 || *v.Floor < 0 || *v.Floor > 100 {
		return limits{}, errors.New("budgets require nonnegative crap_limit and go_cyclomatic ceilings and go_coverage floor (0..100), all unit limit")
	}
	return limits{*c.Ceiling, *a.Ceiling, *v.Floor}, nil
}

var profileLine = regexp.MustCompile(`^(.+):([0-9]+)\.([0-9]+),([0-9]+)\.([0-9]+) ([0-9]+) ([0-9]+)$`)

// parseBlock reads one profile row into its module-relative path and block.
func parseBlock(line, module string) (string, block, error) {
	m := profileLine.FindStringSubmatch(line)
	if m == nil {
		return "", block{}, fmt.Errorf("invalid profile row %q", line)
	}
	if !strings.HasPrefix(m[1], module+"/") {
		return "", block{}, fmt.Errorf("profile file outside module: %s", m[1])
	}
	rel := strings.TrimPrefix(m[1], module+"/")
	if filepath.IsAbs(rel) || strings.HasPrefix(rel, "../") || filepath.ToSlash(filepath.Clean(rel)) != rel {
		return "", block{}, fmt.Errorf("invalid profile path %s", rel)
	}
	n := make([]int, 6)
	for i := range n {
		v, err := strconv.Atoi(m[i+2])
		if err != nil {
			return "", block{}, err
		}
		n[i] = v
	}
	b := block{position{n[0], n[1]}, position{n[2], n[3]}, n[4], n[5]}
	if b.start.line < 1 || b.start.col < 1 || b.end.line < 1 || b.end.col < 1 || before(b.end, b.start) {
		return "", block{}, fmt.Errorf("invalid profile block %s", line)
	}
	return rel, b, nil
}

func readProfile(path, module string) (map[string][]block, error) {
	// Read whole: a read-only file has no close error worth keeping, and no
	// handle is left to close (errcheck R2 of the PR 103 re-review).
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	s := bufio.NewScanner(bytes.NewReader(data))
	s.Buffer(make([]byte, 4096), 1024*1024)
	if !s.Scan() || (s.Text() != "mode: set" && s.Text() != "mode: count" && s.Text() != "mode: atomic") {
		return nil, errors.New("invalid coverage profile header")
	}
	files := map[string][]block{}
	for s.Scan() {
		rel, b, err := parseBlock(s.Text(), module)
		if err != nil {
			return nil, err
		}
		files[rel] = append(files[rel], b)
	}
	if err := s.Err(); err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, errors.New("empty coverage profile")
	}
	return files, nil
}

func before(a, b position) bool { return a.line < b.line || a.line == b.line && a.col < b.col }
func pos(fs *token.FileSet, p token.Pos) position {
	v := fs.Position(p)
	return position{v.Line, v.Column}
}

// Match gocyclo's syntax rules: decisions in nested literals count in their
// enclosing declaration, as do the coverage blocks inside those literals.
// The second result counts the clauses the first skips: a switch or type switch
// default (CaseClause with no list) and a select default (CommClause with no comm);
// one walk, so the two cannot drift apart.
func complexity(body *ast.BlockStmt) (n, defaults int) {
	n = 1
	ast.Inspect(body, func(node ast.Node) bool {
		switch x := node.(type) {
		case *ast.IfStmt, *ast.ForStmt, *ast.RangeStmt:
			n++
		case *ast.CaseClause:
			if x.List != nil {
				n++
			} else {
				defaults++
			}
		case *ast.CommClause:
			if x.Comm != nil {
				n++
			} else {
				defaults++
			}
		case *ast.BinaryExpr:
			if x.Op == token.LAND || x.Op == token.LOR {
				n++
			}
		}
		return true
	})
	return n, defaults
}

// defaultsSuffix is empty without -defaults, so every output byte stays as before.
func defaultsSuffix(fn function) string {
	if !showDefaults {
		return ""
	}
	return fmt.Sprintf(" defaults %d", fn.defaults)
}

// crapSuffix adds crap4go's CRAP, score() at c+n, so go_checks holds no copy of the formula.
func crapSuffix(fn function, hit, all int) string {
	if !showDefaults {
		return ""
	}
	return defaultsSuffix(fn) + fmt.Sprintf(" crap4go-crap %.12g", score(fn.complexity+fn.defaults, hit, all))
}

func functions(path string) ([]function, error) {
	fs := token.NewFileSet()
	tree, err := parser.ParseFile(fs, path, nil, 0)
	if err != nil {
		return nil, err
	}
	var result []function
	for _, decl := range tree.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok {
			// gocognit starts at named declarations. A package initializer
			// containing a closure would have no enclosing function to score.
			var literal token.Pos
			ast.Inspect(decl, func(node ast.Node) bool {
				if f, found := node.(*ast.FuncLit); found {
					literal = f.Pos()
				}
				return !literal.IsValid()
			})
			if literal.IsValid() {
				return nil, fmt.Errorf("%s: cannot measure package-level function literal; use a named function", fs.Position(literal))
			}
			continue
		}
		if fn.Body == nil {
			continue
		}
		name := fn.Name.Name
		if fn.Recv != nil {
			name = fmt.Sprint(fs.Position(fn.Pos()).Line) + ":" + name
		}
		c, d := complexity(fn.Body)
		result = append(result, function{name, pos(fs, fn.Body.Lbrace), pos(fs, fn.Body.Rbrace), c, d, len(fn.Body.List) != 0})
	}
	return result, nil
}

func moduleName(root string) (string, error) {
	b, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		return "", err
	}
	for _, line := range strings.Split(string(b), "\n") {
		f := strings.Fields(line)
		if len(f) >= 2 && f[0] == "module" {
			return strings.Trim(f[1], `"`), nil
		}
	}
	return "", errors.New("go.mod has no module directive")
}

// skipsDir names the directories the walk never enters: hidden ones, vendor,
// testdata and nested modules.
func skipsDir(path string, entry os.DirEntry) bool {
	if strings.HasPrefix(entry.Name(), ".") || entry.Name() == "vendor" || entry.Name() == "testdata" {
		return true
	}
	_, err := os.Stat(filepath.Join(path, "go.mod"))
	return err == nil
}

func sourceFiles(root string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path == root {
			return nil
		}
		if entry.IsDir() && skipsDir(path, entry) {
			return filepath.SkipDir
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		rel, e := filepath.Rel(root, path)
		if e == nil {
			files = append(files, filepath.ToSlash(rel))
		}
		return e
	})
	sort.Strings(files)
	return files, err
}

func score(complexity, covered, total int) float64 {
	if total == 0 {
		return float64(complexity)
	}
	miss := float64(total-covered) / float64(total)
	return float64(complexity*complexity)*miss*miss*miss + float64(complexity)
}

// Compare the unrounded CRAP value using integer arithmetic, including at the
// ceiling: c + c²*(uncovered/total)³ > ceiling.
func exceedsCRAP(c, covered, total, ceiling int) bool {
	if c > ceiling {
		return true
	}
	if total == 0 {
		return false
	}
	miss := big.NewInt(int64(total - covered))
	t := big.NewInt(int64(total))
	lhs := new(big.Int).Exp(miss, big.NewInt(3), nil)
	lhs.Mul(lhs, big.NewInt(int64(c)))
	lhs.Mul(lhs, big.NewInt(int64(c)))
	rhs := new(big.Int).Exp(t, big.NewInt(3), nil)
	rhs.Mul(rhs, big.NewInt(int64(ceiling-c)))
	return lhs.Cmp(rhs) > 0
}

// attribute sums the coverage blocks that start inside fn's body.
func attribute(fn function, bs []block) (count, all, hit int) {
	for _, b := range bs {
		if before(b.start, fn.start) || !before(b.start, fn.end) {
			continue
		}
		count++
		all += b.statements
		if b.count > 0 {
			hit += b.statements
		}
	}
	return count, all, hit
}

func load(root, profile, budget string) (limits, map[string][]block, []string, error) {
	lim, err := readLimits(budget)
	if err != nil {
		return lim, nil, nil, err
	}
	module, err := moduleName(root)
	if err != nil {
		return lim, nil, nil, err
	}
	blocks, err := readProfile(profile, module)
	if err != nil {
		return lim, nil, nil, err
	}
	files, err := sourceFiles(root)
	if err == nil && len(files) == 0 {
		err = errors.New("no Go source files")
	}
	return lim, blocks, files, err
}

// cyclomaticFinding is the one builder of the line both roads print, the full run and -cyclomatic; a function at the limit passes.
func cyclomaticFinding(file string, fn function, ceiling int) (string, bool) {
	if fn.complexity <= ceiling {
		return "", false
	}
	return fmt.Sprintf("%s::%s cyclomatic %d > %d%s", file, fn.name, fn.complexity, ceiling, defaultsSuffix(fn)), true
}

// judgeFile scores one source file against its profile blocks.
func judgeFile(root, file string, bs []block, exists bool, lim limits) (findings []string, total, covered int, err error) {
	fns, err := functions(filepath.Join(root, filepath.FromSlash(file)))
	if err != nil {
		return nil, 0, 0, err
	}
	if !exists && len(fns) > 0 {
		return nil, 0, 0, fmt.Errorf("coverage missing for %s", file)
	}
	for _, b := range bs {
		total += b.statements
		if b.count > 0 {
			covered += b.statements
		}
	}
	for _, fn := range fns {
		count, all, hit := attribute(fn, bs)
		if count == 0 && fn.nonempty {
			return nil, 0, 0, fmt.Errorf("coverage missing for %s::%s", file, fn.name)
		}
		if line, over := cyclomaticFinding(file, fn, lim.cyclomatic); over {
			findings = append(findings, line)
		}
		if exceedsCRAP(fn.complexity, hit, all, lim.crap) {
			findings = append(findings, fmt.Sprintf("%s::%s crap %.12g > %d (complexity %d, covered %d/%d)%s", file, fn.name, score(fn.complexity, hit, all), lim.crap, fn.complexity, hit, all, crapSuffix(fn, hit, all)))
		}
	}
	return findings, total, covered, nil
}

func judge(root, profile, budget string, out io.Writer) (int, error) {
	lim, blocks, files, err := load(root, profile, budget)
	if err != nil {
		return 0, err
	}
	var findings []string
	total, covered := 0, 0
	for _, file := range files {
		bs, exists := blocks[file]
		found, t, c, err := judgeFile(root, file, bs, exists, lim)
		if err != nil {
			return 0, err
		}
		delete(blocks, file)
		findings = append(findings, found...)
		total += t
		covered += c
	}
	if len(blocks) != 0 {
		return 0, fmt.Errorf("coverage contains unknown source files: %v", blocks)
	}
	if total == 0 {
		return 0, errors.New("coverage has no statements")
	}
	if covered*100 < total*lim.coverage {
		findings = append(findings, fmt.Sprintf("coverage %d/%d (%.12g%%) < %d%%", covered, total, float64(covered)*100/float64(total), lim.coverage))
	}
	head := fmt.Sprintf("go-crap: %d findings; coverage %d/%d (%.12g%%)", len(findings), covered, total, float64(covered)*100/float64(total))
	return len(findings), writeReport(out, head, findings)
}

func writeReport(out io.Writer, head string, findings []string) error {
	var report strings.Builder
	fmt.Fprintln(&report, head)
	for _, finding := range findings {
		fmt.Fprintln(&report, "new:", finding)
	}
	// A failed write must end the run: a lost report would read as a pass.
	_, err := io.WriteString(out, report.String())
	return err
}

// judgeCyclomatic judges the sources of judge by the parse alone, with no profile and so no test run.
func judgeCyclomatic(root, budget string, out io.Writer) (int, error) {
	lim, err := readLimits(budget)
	if err != nil {
		return 0, err
	}
	files, err := sourceFiles(root)
	if err != nil {
		return 0, err
	}
	var findings []string
	read := 0
	for _, file := range files {
		fns, err := functions(filepath.Join(root, filepath.FromSlash(file)))
		if err != nil {
			return 0, err
		}
		read += len(fns)
		for _, fn := range fns {
			if line, over := cyclomaticFinding(file, fn, lim.cyclomatic); over {
				findings = append(findings, line)
			}
		}
	}
	// Nothing read must never pass as nothing found.
	if read == 0 {
		return 0, errors.New("no functions read")
	}
	return len(findings), writeReport(out, fmt.Sprintf("go-cyclomatic: %d findings; %d functions", len(findings), read), findings)
}

// run is main without the process: exit code 0 green, 1 findings, 2 cannot judge.
// It is split out so the argument and exit paths are tested, not budgeted (L-446PGG round 2).
func run(args []string, stdout, stderr io.Writer) int {
	fl := flag.NewFlagSet("go_metrics", flag.ContinueOnError)
	fl.SetOutput(stderr)
	profile := fl.String("profile", "", "go test coverage profile")
	budget := fl.String("budgets", "", "budgets.json")
	fl.BoolVar(&showDefaults, "defaults", false, "append the default-clause count, and crap4go's CRAP at c+n on crap lines, to each finding line")
	cyclomatic := fl.Bool("cyclomatic", false, "judge cyclomatic complexity alone, from the parse; -profile is refused")
	if err := fl.Parse(args); err != nil {
		return 2
	}
	usage := "profile and budgets are required"
	if *cyclomatic {
		usage = "-cyclomatic needs budgets and takes no -profile"
	}
	if (*profile == "") != *cyclomatic || *budget == "" || fl.NArg() != 0 {
		// Exit 2 either way: a dead stderr cannot make the run pass.
		if _, werr := fmt.Fprintln(stderr, usage); werr != nil {
			return 2
		}
		return 2
	}
	var n int
	var err error
	if *cyclomatic {
		n, err = judgeCyclomatic(".", *budget, stdout)
	} else {
		n, err = judge(".", *profile, *budget, stdout)
	}
	if err != nil {
		if _, werr := fmt.Fprintln(stderr, "cannot judge: "+err.Error()); werr != nil {
			return 2
		}
		return 2
	}
	if n > 0 {
		return 1
	}
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
