// Command score rates the unit tests of a Go module from 0 to 100 and prints the report to the terminal.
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
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	strength = "Strength"
	hygiene  = "Hygiene"

	strengthWeight = 11.0
	hygieneWeight  = 6.0
	flakyCap       = 40.0
	coreFloor      = 40.0
	fixLimit       = 10
)

type check struct {
	id, dim, title string
	weight         float64
}

var checks = []check{
	{"coverage", strength, "Coverage against target", 2.0},
	{"exported", strength, "Exported names tested (core)", 1.0},
	{"assertions", strength, "Tests assert a result", 0.8},
	{"fuzz", strength, "Fuzz test where input is parsed", 0.3},
	{"determinism", hygiene, "Same result on rerun", 1.0},
	{"clock", hygiene, "No sleep, time.Now, net.Dial", 0.8},
	{"speed", hygiene, "Suite speed", 0.6},
	{"parallel", hygiene, "Tests run in parallel", 0.5},
	{"helpers", hygiene, "Helpers call t.Helper", 0.4},
}

var targets = map[string]float64{"core": 80, "service": 60, "adapter": 60, "infra": 30, "config": 30}

type pkg struct {
	Dir, ImportPath, Name                        string
	GoFiles, CgoFiles, TestGoFiles, XTestGoFiles []string
	Imports                                      []string

	rel, role string
}

func (p *pkg) testFiles() []string {
	return append(append([]string{}, p.TestGoFiles...), p.XTestGoFiles...)
}

type outcome struct {
	coverage            float64
	measured            bool
	failed, flaky, race bool
}

type result struct {
	check, where, fix string
	value             float64
}

type report struct {
	results           []result
	untested          []string
	failing           []string
	flaky             []string
	weakCore          []string
	coverage          []covRow
	tests, testedPkgs int
	pkgs              int
}

type covRow struct {
	rel, role   string
	got, target float64
}

func main() {
	dir := flag.String("C", ".", "directory of the Go module")
	core := flag.String("core", "", "comma-separated package directories to treat as core domain")
	flag.Parse()
	patterns := flag.Args()
	if len(patterns) == 0 {
		patterns = []string{"./..."}
	}
	if err := run(os.Stdout, *dir, splitList(*core), patterns); err != nil {
		fmt.Fprintln(os.Stderr, "score:", err)
		os.Exit(1)
	}
}

func run(w io.Writer, dir string, core, patterns []string) error {
	root, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	if root, err = filepath.EvalSymlinks(root); err != nil {
		return err
	}
	pkgs, err := listPackages(root, core, patterns)
	if err != nil {
		return err
	}
	outcomes, took, err := runTests(root, patterns)
	if err != nil {
		return err
	}
	r, err := evaluate(pkgs, outcomes, took)
	if err != nil {
		return err
	}
	r.print(w, filepath.Base(root))
	return nil
}

func splitList(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.Trim(strings.TrimPrefix(strings.TrimSpace(p), "./"), "/"); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func listPackages(root string, core, patterns []string) ([]*pkg, error) {
	cmd := exec.Command("go", append([]string{"list", "-json"}, patterns...)...)
	cmd.Dir = root
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("go list: %w\n%s", err, stderr.String())
	}
	var pkgs []*pkg
	seen := map[string]bool{}
	for dec := json.NewDecoder(bytes.NewReader(out)); ; {
		p := &pkg{}
		if err := dec.Decode(p); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			return nil, fmt.Errorf("go list output: %w", err)
		}
		if p.rel, err = filepath.Rel(root, p.Dir); err != nil {
			return nil, err
		}
		p.rel = filepath.ToSlash(p.rel)
		p.role = roleOf(p, core)
		seen[p.rel] = true
		pkgs = append(pkgs, p)
	}
	if len(pkgs) == 0 {
		return nil, errors.New("no Go packages found")
	}
	for _, c := range core {
		if !seen[c] {
			return nil, fmt.Errorf("-core %s: no such package", c)
		}
	}
	return pkgs, nil
}

var segments = map[string]string{}

func init() {
	for role, words := range map[string]string{
		"skip":    "mock mocks testutil testutils testing testdata fixture fixtures fake fakes stub stubs testhelper testhelpers gen generated pb proto swagger openapi docs",
		"core":    "domain entity entities model models core",
		"service": "usecase usecases service services app application workflow workflows orchestrator",
		"adapter": "handler handlers http rest api controller controllers delivery deliveries transport grpc graphql routes router client clients presenter presenters repository repositories repo repos store storage db database postgres mysql dao persistence sql sqlc gorm redis cache mongo query queries consumer consumers producer producers publisher subscriber kafka pubsub queue messaging events listener worker workers adapter adapters",
		"infra":   "cmd pkg util utils helper helpers common infra infrastructure platform middleware middlewares logger log metrics tracing telemetry migration migrations scripts tools setup bootstrap wire di server",
		"config":  "config configs cfg env settings constant constants",
	} {
		for _, word := range strings.Fields(words) {
			segments[word] = role
		}
	}
}

// roleOf guesses a package's role from its path; the innermost directory that names a layer decides.
func roleOf(p *pkg, core []string) string {
	for _, c := range core {
		if p.rel == c {
			return "core"
		}
	}
	parts := strings.Split(strings.ToLower(p.rel), "/")
	for _, s := range parts {
		if segments[s] == "skip" {
			return "skip"
		}
	}
	if len(p.GoFiles)+len(p.CgoFiles) == 0 || allGenerated(p) {
		return "skip"
	}
	if p.Name == "main" {
		return "infra"
	}
	for i := len(parts) - 1; i >= 0; i-- {
		if role := segments[parts[i]]; role != "" {
			return role
		}
	}
	return "service"
}

var generatedLine = regexp.MustCompile(`(?m)^// Code generated .* DO NOT EDIT\.\r?$`)

func allGenerated(p *pkg) bool {
	for _, f := range p.GoFiles {
		src, err := os.ReadFile(filepath.Join(p.Dir, f))
		if err != nil || !generatedLine.Match(src) {
			return false
		}
	}
	return true
}

type event struct {
	Action, Package, Test, Output string
}

var coverageLine = regexp.MustCompile(`coverage: ([0-9.]+)% of statements`)

// runTests runs the unit suite once, then reruns the failed packages once to tell flaky from broken.
func runTests(root string, patterns []string) (map[string]*outcome, time.Duration, error) {
	start := time.Now()
	out, err := goTest(root, patterns)
	took := time.Since(start)
	if err != nil {
		return nil, 0, err
	}
	var failed []string
	for ip, o := range out {
		if o.failed {
			failed = append(failed, ip)
		}
	}
	if len(failed) == 0 {
		return out, took, nil
	}
	sort.Strings(failed)
	again, err := goTest(root, failed)
	if err != nil {
		return nil, 0, err
	}
	for _, ip := range failed {
		if second := again[ip]; second != nil && !second.failed {
			out[ip].failed, out[ip].flaky = false, true
		}
	}
	return out, took, nil
}

func goTest(root string, packages []string) (map[string]*outcome, error) {
	cmd := exec.Command("go", append([]string{"test", "-json", "-short", "-count=1", "-race", "-cover"}, packages...)...)
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "CGO_ENABLED=1")
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	runErr := cmd.Run()
	out := map[string]*outcome{}
	sc := bufio.NewScanner(&stdout)
	sc.Buffer(make([]byte, 0, 1<<20), 1<<28)
	for sc.Scan() {
		var e event
		if json.Unmarshal(sc.Bytes(), &e) != nil || e.Package == "" {
			continue
		}
		o := out[e.Package]
		if o == nil {
			o = &outcome{}
			out[e.Package] = o
		}
		if strings.Contains(e.Output, "WARNING: DATA RACE") {
			o.race = true
		}
		if e.Test != "" {
			continue
		}
		if e.Action == "fail" {
			o.failed = true
		}
		if m := coverageLine.FindStringSubmatch(e.Output); m != nil {
			o.coverage, _ = strconv.ParseFloat(m[1], 64)
			o.measured = true
		}
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("go test output: %w", err)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("go test wrote no results: %v\n%s", runErr, stderr.String())
	}
	return out, nil
}

func evaluate(pkgs []*pkg, outcomes map[string]*outcome, took time.Duration) (*report, error) {
	r := &report{}
	for _, p := range pkgs {
		if p.role == "skip" {
			continue
		}
		r.pkgs++
		if len(p.testFiles()) == 0 {
			r.untested = append(r.untested, fmt.Sprintf("%s (%s)", p.rel, p.role))
		} else {
			r.testedPkgs++
		}
		if err := r.addPackage(p, outcomes[p.ImportPath]); err != nil {
			return nil, err
		}
	}
	if r.tests > 0 {
		secs := took.Seconds()
		r.add("speed", ".", piecewise(secs, [][2]float64{{30, 1}, {120, 0.7}, {600, 0.3}}), fmt.Sprintf("suite took %.0fs with build; bring it under 30s", secs))
	}
	return r, nil
}

func (r *report) add(id, where string, value float64, fix string) {
	r.results = append(r.results, result{check: id, where: where, value: value, fix: fix})
}

func (r *report) addPackage(p *pkg, o *outcome) error {
	fset := token.NewFileSet()
	var tests []testFunc
	for _, name := range p.testFiles() {
		f, err := parser.ParseFile(fset, filepath.Join(p.Dir, name), nil, 0)
		if err != nil {
			return fmt.Errorf("parse %s: %w", name, err)
		}
		tests = append(tests, r.addTestFile(p, fset, f, name, o)...)
	}
	r.tests += len(tests)

	if o != nil && len(p.testFiles()) > 0 {
		switch {
		case o.failed:
			r.failing = append(r.failing, p.rel)
		case o.flaky:
			r.flaky = append(r.flaky, p.rel)
			r.add("determinism", p.rel, 0, "a test failed, then passed on rerun; find the order or time dependence")
		default:
			r.add("determinism", p.rel, 1, "")
		}
		if o.measured {
			target := targets[p.role]
			r.coverage = append(r.coverage, covRow{p.rel, p.role, o.coverage, target})
			r.add("coverage", p.rel, math.Min(1, o.coverage/target), fmt.Sprintf("coverage %.0f%%, target %.0f%%", o.coverage, target))
		}
	}
	exported, parses, err := scanSource(p)
	if err != nil {
		return err
	}
	if p.role == "core" && len(exported) > 0 {
		if o != nil && o.measured && !o.failed && o.coverage < coreFloor {
			r.weakCore = append(r.weakCore, fmt.Sprintf("%s (%.0f%%)", p.rel, o.coverage))
		}
		used := map[string]bool{}
		for _, t := range tests {
			ast.Inspect(t.body, func(n ast.Node) bool {
				if id, ok := n.(*ast.Ident); ok {
					used[id.Name] = true
				}
				return true
			})
		}
		var missing []string
		for _, name := range exported {
			if !used[name] {
				missing = append(missing, name)
			}
		}
		r.add("exported", p.rel, 1-float64(len(missing))/float64(len(exported)),
			fmt.Sprintf("%d of %d exported names not used in a test: %s", len(missing), len(exported), shorten(missing, 3)))
	}
	if parses {
		value := 0.0
		for _, t := range tests {
			if strings.HasPrefix(t.name, "Fuzz") {
				value = 1
			}
		}
		r.add("fuzz", p.rel, value, "parses input; add a FuzzXxx test")
	}
	return nil
}

type testFunc struct {
	name string
	body *ast.BlockStmt
}

func (r *report) addTestFile(p *pkg, fset *token.FileSet, f *ast.File, name string, o *outcome) []testFunc {
	path := strings.TrimPrefix(p.rel+"/"+name, "./")
	var tests []testFunc
	var weak, serial, clock, helpers []string
	parallelTests := 0
	at := func(n ast.Node) string { return strconv.Itoa(fset.Position(n.Pos()).Line) }

	for _, d := range f.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		kind, param := classify(fn)
		if kind == helperFunc && !calls(fn.Body, param, "Helper") {
			helpers = append(helpers, fn.Name.Name+":"+at(fn))
		}
		if (kind != testFn && kind != suiteFn) || calls(fn.Body, "suite", "Run") {
			continue
		}
		tests = append(tests, testFunc{fn.Name.Name, fn.Body})
		if !assertsResult(fn.Body) {
			weak = append(weak, fn.Name.Name+":"+at(fn))
		}
		if kind == testFn && strings.HasPrefix(fn.Name.Name, "Test") {
			parallelTests++
			if !calls(fn.Body, param, "Parallel") {
				serial = append(serial, fn.Name.Name)
			}
		}
	}
	ast.Inspect(f, func(n ast.Node) bool {
		if c, ok := n.(*ast.CallExpr); ok {
			recv, method := callee(c)
			if recv == "time" && (method == "Sleep" || method == "Now") || recv == "net" && strings.HasPrefix(method, "Dial") {
				clock = append(clock, recv+"."+method+":"+at(c))
			}
		}
		return true
	})

	if n := float64(len(tests)); n > 0 {
		r.add("assertions", path, 1-float64(len(weak))/n, "no result asserted in "+shorten(weak, 3))
		r.add("clock", path, piecewise(float64(len(clock))*100/n, [][2]float64{{0, 1}, {5, 0.5}, {20, 0}}), "inject the clock or connection: "+shorten(clock, 3))
	}
	if parallelTests > 0 {
		if o != nil && o.race {
			r.add("parallel", path, 0, "data race in this package")
		} else if !hasGlobalState(p) {
			r.add("parallel", path, 1-float64(len(serial))/float64(parallelTests), "add t.Parallel() to "+shorten(serial, 3))
		}
	}
	if len(tests) > 0 || len(helpers) > 0 {
		value := 1.0
		if len(helpers) > 0 {
			value = 0
		}
		r.add("helpers", path, value, "call t.Helper() first in "+shorten(helpers, 3))
	}
	return tests
}

type funcKind int

const (
	otherFunc funcKind = iota
	testFn
	suiteFn
	helperFunc
)

// classify tells a test, a testify suite method and a helper apart, and names the testing parameter.
func classify(fn *ast.FuncDecl) (funcKind, string) {
	name, params := fn.Name.Name, fn.Type.Params.List
	named := strings.HasPrefix(name, "Test") || strings.HasPrefix(name, "Fuzz")
	if fn.Recv != nil && named && len(params) == 0 {
		return suiteFn, ""
	}
	for _, p := range params {
		t := p.Type
		if s, ok := t.(*ast.StarExpr); ok {
			t = s.X
		}
		sel, ok := t.(*ast.SelectorExpr)
		if !ok || len(p.Names) == 0 {
			continue
		}
		if x, ok := sel.X.(*ast.Ident); !ok || x.Name != "testing" {
			continue
		}
		switch sel.Sel.Name {
		case "T", "B", "F", "TB":
		default:
			continue
		}
		if fn.Recv == nil && named && len(params) == 1 {
			return testFn, p.Names[0].Name
		}
		if strings.HasPrefix(name, "Benchmark") {
			return otherFunc, ""
		}
		return helperFunc, p.Names[0].Name
	}
	return otherFunc, ""
}

// callee gives the receiver and method of a call, and for s.Require().Equal() the receiver Require.
func callee(c *ast.CallExpr) (string, string) {
	sel, ok := c.Fun.(*ast.SelectorExpr)
	if !ok {
		return "", ""
	}
	switch x := sel.X.(type) {
	case *ast.Ident:
		return x.Name, sel.Sel.Name
	case *ast.CallExpr:
		_, method := callee(x)
		return method, sel.Sel.Name
	}
	return "", sel.Sel.Name
}

func calls(body ast.Node, recv, method string) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		if c, ok := n.(*ast.CallExpr); ok {
			if r, m := callee(c); r == recv && m == method {
				found = true
			}
		}
		return !found
	})
	return found
}

var (
	assertReceiver = regexp.MustCompile(`^(assert|require|Assert|Require|t|b|f|tt|tb|st|subT|suite|s|is)$`)
	assertMethod   = regexp.MustCompile(`^(Error|Fatal|Fail|Equal|NotEqual|Nil|True|False|Len|Contains|NotContains|Empty|NotEmpty|Zero|NotZero|Same|NotSame|Greater|Less|Panics|NotPanics|ElementsMatch|Subset|Regexp|JSONEq|YAMLEq|Eventually|Never|InDelta|InEpsilon|IsType|Implements|Condition|Exactly|WithinDuration|Positive|Negative|Expect)`)
)

// assertsResult is false for a test whose only checks are NoError and NotNil.
func assertsResult(body ast.Node) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		if c, ok := n.(*ast.CallExpr); ok {
			if recv, method := callee(c); assertReceiver.MatchString(recv) && assertMethod.MatchString(method) {
				found = true
			}
			if id, ok := c.Fun.(*ast.Ident); ok && id.Name == "Expect" {
				found = true
			}
		}
		return !found
	})
	return found
}

var parserImport = regexp.MustCompile(`^encoding/|/parser|validator|yaml|toml|/xml|/csv`)

// scanSource lists the exported functions, methods and types, and tells whether the package parses input.
func scanSource(p *pkg) (exported []string, parses bool, err error) {
	seen := map[string]bool{}
	add := func(id *ast.Ident) {
		if id.IsExported() && !seen[id.Name] {
			seen[id.Name] = true
			exported = append(exported, id.Name)
		}
	}
	err = eachDecl(p, func(d ast.Decl) {
		switch d := d.(type) {
		case *ast.FuncDecl:
			add(d.Name)
		case *ast.GenDecl:
			for _, s := range d.Specs {
				if t, ok := s.(*ast.TypeSpec); ok {
					add(t.Name)
				}
			}
		}
	})
	for _, i := range p.Imports {
		parses = parses || parserImport.MatchString(i)
	}
	return exported, parses, err
}

// hasGlobalState reports a package-level var other than an error, a compiled regexp or a blank check.
func hasGlobalState(p *pkg) bool {
	found := false
	err := eachDecl(p, func(d ast.Decl) {
		g, ok := d.(*ast.GenDecl)
		if !ok || g.Tok != token.VAR {
			return
		}
		for _, s := range g.Specs {
			v := s.(*ast.ValueSpec)
			for i, id := range v.Names {
				if id.Name == "_" {
					continue
				}
				if i < len(v.Values) {
					if c, ok := v.Values[i].(*ast.CallExpr); ok {
						recv, method := callee(c)
						if recv == "errors" && method == "New" || recv == "fmt" && method == "Errorf" || recv == "regexp" && method == "MustCompile" {
							continue
						}
					}
				}
				found = true
			}
		}
	})
	return found || err != nil
}

func eachDecl(p *pkg, visit func(ast.Decl)) error {
	for _, name := range append(append([]string{}, p.GoFiles...), p.CgoFiles...) {
		f, err := parser.ParseFile(token.NewFileSet(), filepath.Join(p.Dir, name), nil, 0)
		if err != nil {
			return fmt.Errorf("parse %s: %w", name, err)
		}
		for _, d := range f.Decls {
			visit(d)
		}
	}
	return nil
}

func piecewise(x float64, points [][2]float64) float64 {
	if x <= points[0][0] {
		return points[0][1]
	}
	for i := 1; i < len(points); i++ {
		a, b := points[i-1], points[i]
		if x <= b[0] {
			return a[1] + (b[1]-a[1])*(x-a[0])/(b[0]-a[0])
		}
	}
	return points[len(points)-1][1]
}

func shorten(names []string, n int) string {
	if len(names) <= n {
		return strings.Join(names, ", ")
	}
	return fmt.Sprintf("%s and %d more", strings.Join(names[:n], ", "), len(names)-n)
}

func checkOf(id string) check {
	for _, c := range checks {
		if c.id == id {
			return c
		}
	}
	panic("unknown check " + id)
}

// weightOf sums the weights of a dimension's results, the denominator of its score.
func (r *report) weightOf(dim string) float64 {
	total := 0.0
	for _, res := range r.results {
		if c := checkOf(res.check); c.dim == dim {
			total += c.weight
		}
	}
	return total
}

func (r *report) dimension(dim string) (score float64, capped bool) {
	total := r.weightOf(dim)
	if total == 0 {
		return 0, false
	}
	for _, res := range r.results {
		if c := checkOf(res.check); c.dim == dim {
			score += 100 * c.weight * res.value / total
		}
	}
	if dim == hygiene && len(r.flaky) > 0 && score > flakyCap {
		return flakyCap, true
	}
	return score, false
}

func (r *report) score() float64 {
	if r.tests == 0 {
		return 0
	}
	s, _ := r.dimension(strength)
	h, _ := r.dimension(hygiene)
	return (s*strengthWeight + h*hygieneWeight) / (strengthWeight + hygieneWeight)
}

type fix struct {
	result
	gain float64
}

func (r *report) fixes() []fix {
	var out []fix
	for _, res := range r.results {
		c := checkOf(res.check)
		share := strengthWeight
		if c.dim == hygiene {
			share = hygieneWeight
		}
		gain := 100 * c.weight * (1 - res.value) / r.weightOf(c.dim) * share / (strengthWeight + hygieneWeight)
		if gain > 0 {
			out = append(out, fix{res, gain})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].gain > out[j].gain })
	return out
}

func bar(v float64) string {
	n := int(math.Round(v / 10))
	return strings.Repeat("█", n) + strings.Repeat("░", 10-n)
}

func (r *report) print(w io.Writer, name string) {
	p := func(format string, args ...interface{}) { fmt.Fprintf(w, format+"\n", args...) }
	p("UNIT TEST SCORE  %s", name)
	p("%s  %.1f / 100", bar(r.score()), r.score())
	p("%d tests, %d of %d packages have tests", r.tests, r.testedPkgs, r.pkgs)
	if r.tests == 0 {
		p("\nNo unit tests found.")
		return
	}
	for _, dim := range []string{strength, hygiene} {
		score, capped := r.dimension(dim)
		note := ""
		if capped {
			note = "  (capped: flaky test)"
		}
		p("\n%-33s %s %5.1f%s", strings.ToUpper(dim), bar(score), score, note)
		for _, c := range checks {
			if c.dim != dim {
				continue
			}
			sum, n := 0.0, 0
			for _, res := range r.results {
				if res.check == c.id {
					sum += res.value
					n++
				}
			}
			if n == 0 {
				p("  %-31s %s   n/a", c.title, strings.Repeat("·", 10))
				continue
			}
			avg := 100 * sum / float64(n)
			p("  %-31s %s %5.1f  weight %.1f", c.title, bar(avg), avg, c.weight)
		}
	}

	r.list(p, "FAILING PACKAGES (fix before you trust the score)", r.failing)
	r.list(p, "FLAKY PACKAGES", r.flaky)
	r.list(p, "CORE PACKAGES UNDER 40% COVERAGE", r.weakCore)

	var below []covRow
	for _, c := range r.coverage {
		if c.got < c.target {
			below = append(below, c)
		}
	}
	sort.SliceStable(below, func(i, j int) bool { return below[i].got-below[i].target < below[j].got-below[j].target })
	if len(below) > 0 {
		p("\nBELOW COVERAGE TARGET (%d)", len(below))
		for _, c := range below {
			p("  %5.1f%% of %.0f%%  %s (%s)", c.got, c.target, c.rel, c.role)
		}
	}
	r.list(p, "NO TESTS (not in the score)", r.untested)

	fixes := r.fixes()
	if len(fixes) > 0 {
		p("\nFIX FIRST (points gained)")
		for i, f := range fixes {
			if i == fixLimit {
				p("  ... %d more", len(fixes)-fixLimit)
				break
			}
			p("  +%.2f  %s: %s", f.gain, f.where, f.fix)
		}
	}
	p("\nNot measured: mutation score, integration tests.")
}

func (r *report) list(p func(string, ...interface{}), title string, items []string) {
	if len(items) == 0 {
		return
	}
	p("\n%s (%d)", title, len(items))
	for _, i := range items {
		p("  %s", i)
	}
}
