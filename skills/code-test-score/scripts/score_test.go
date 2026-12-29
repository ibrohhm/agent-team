package main

import (
	"bytes"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func scoreModule(t *testing.T, files map[string]string, core ...string) (*report, string) {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	files["go.mod"] = "module example.com/m\n\ngo 1.21\n"
	for name, src := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	pkgs, err := listPackages(root, core, []string{"./..."})
	if err != nil {
		t.Fatal(err)
	}
	outcomes, took, err := runTests(root, []string{"./..."})
	if err != nil {
		t.Fatal(err)
	}
	r, err := evaluate(pkgs, outcomes, took)
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	r.print(&b, "m")
	return r, b.String()
}

func value(t *testing.T, r *report, check, where string) float64 {
	t.Helper()
	for _, res := range r.results {
		if res.check == check && res.where == where {
			return res.value
		}
	}
	t.Fatalf("no %s result for %s in %+v", check, where, r.results)
	return 0
}

const add = "package domain\n\nfunc Add(a, b int) int { return a + b }\n\nfunc Sub(a, b int) int { return a - b }\n"

func TestGoodTestsBeatTestsThatAssertNothing(t *testing.T) {
	t.Parallel()
	good, _ := scoreModule(t, map[string]string{
		"domain/a.go":      add,
		"domain/a_test.go": "package domain\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tt.Parallel()\n\tif Add(1, 2) != 3 || Sub(3, 1) != 2 {\n\t\tt.Fatal(\"wrong\")\n\t}\n}\n",
	})
	empty, _ := scoreModule(t, map[string]string{
		"domain/a.go":      add,
		"domain/a_test.go": "package domain\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tAdd(1, 2)\n\tSub(1, 2)\n}\n",
	})
	if got := value(t, good, "assertions", "domain/a_test.go"); got != 1 {
		t.Errorf("good assertions = %v, want 1", got)
	}
	if got := value(t, empty, "assertions", "domain/a_test.go"); got != 0 {
		t.Errorf("empty assertions = %v, want 0", got)
	}
	if value(t, empty, "coverage", "domain") != 1 {
		t.Error("both suites run every line, so only the assertion check can tell them apart")
	}
	if good.score() <= empty.score() {
		t.Errorf("good %v must beat empty %v", good.score(), empty.score())
	}
}

func TestCoverageIsScoredAgainstTheRoleTarget(t *testing.T) {
	t.Parallel()
	half := func(name string) map[string]string {
		return map[string]string{
			"x/" + name + "/a.go":      strings.Replace(add, "package domain", "package "+name, 1),
			"x/" + name + "/a_test.go": "package " + name + "\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(1, 2) != 3 {\n\t\tt.Fatal()\n\t}\n}\n",
		}
	}
	for name, want := range map[string]float64{"domain": 50.0 / 80, "service": 50.0 / 60, "logger": 1} {
		r, _ := scoreModule(t, half(name))
		if got := value(t, r, "coverage", "x/"+name); math.Abs(got-want) > 0.001 {
			t.Errorf("%s = %v, want %v", name, got, want)
		}
	}
	r, _ := scoreModule(t, half("pricing"), "x/pricing")
	if got := value(t, r, "coverage", "x/pricing"); math.Abs(got-50.0/80) > 0.001 {
		t.Errorf("-core package = %v, want the core target", got)
	}
	if got := value(t, r, "exported", "x/pricing"); got != 0.5 {
		t.Errorf("exported = %v, want 0.5: Sub has no test", got)
	}
}

func TestHygieneFindings(t *testing.T) {
	t.Parallel()
	r, out := scoreModule(t, map[string]string{
		"service/a.go":      "package service\n\nfunc F() int { return 1 }\n",
		"service/a_test.go": "package service\n\nimport (\n\t\"testing\"\n\t\"time\"\n)\n\nfunc check(t *testing.T) { _ = t }\n\nfunc TestF(t *testing.T) {\n\ttime.Sleep(1)\n\tcheck(t)\n\tif F() != 1 {\n\t\tt.Fatal()\n\t}\n}\n",
		"repo/a.go":         "package repo\n\nvar cache = map[string]int{}\n\nfunc F() int { return len(cache) }\n",
		"repo/a_test.go":    "package repo\n\nimport \"testing\"\n\nfunc TestF(t *testing.T) {\n\tif F() != 0 {\n\t\tt.Fatal()\n\t}\n}\n",
		"store/a.go":        "package store\n\nfunc F() int { return 1 }\n",
		"mocks/a.go":        "package mocks\n\nfunc F() int { return 1 }\n",
	})
	for _, id := range []string{"clock", "helpers", "parallel"} {
		if got := value(t, r, id, "service/a_test.go"); got != 0 {
			t.Errorf("%s = %v, want 0", id, got)
		}
	}
	for _, res := range r.results {
		if res.check == "parallel" && res.where == "repo/a_test.go" {
			t.Error("a package with global state must not be told to run in parallel")
		}
	}
	if !strings.Contains(out, "time.Sleep:11") {
		t.Errorf("report must name the line:\n%s", out)
	}
	if len(r.untested) != 1 || !strings.HasPrefix(r.untested[0], "store") {
		t.Errorf("untested = %v, want store alone", r.untested)
	}
}

func TestSuiteMethodsCountAndTheRunnerDoesNot(t *testing.T) {
	t.Parallel()
	r, _ := scoreModule(t, map[string]string{
		"service/a.go":     "package service\n",
		"service/suite.go": "package service\n\nfunc F() int { return 1 }\n",
		"service/a_test.go": "package service\n\nimport \"testing\"\n\ntype runner struct{}\n\nfunc (runner) Run(t *testing.T, s *S) {}\n\nvar suite runner\n\n" +
			"type S struct{ t *testing.T }\n\ntype req struct{}\n\nfunc (s *S) Require() req { return req{} }\n\nfunc (req) Equal(a, b int) {}\n\n" +
			"func TestS(t *testing.T) { suite.Run(t, &S{}) }\n\nfunc (s *S) TestF() { s.Require().Equal(1, F()) }\n",
	})
	if r.tests != 1 || value(t, r, "assertions", "service/a_test.go") != 1 {
		t.Errorf("tests = %d, results = %+v; want the suite method alone, asserting", r.tests, r.results)
	}
}

func TestFailingAndFlakyPackages(t *testing.T) {
	t.Parallel()
	r, out := scoreModule(t, map[string]string{
		"broken/a.go":      "package broken\n\nfunc F() int { return 1 }\n",
		"broken/a_test.go": "package broken\n\nimport \"testing\"\n\nfunc TestF(t *testing.T) { t.Fatal(F()) }\n",
		"flaky/a.go":       "package flaky\n\nfunc F() int { return 1 }\n",
		"flaky/a_test.go":  "package flaky\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestF(t *testing.T) {\n\tif _, err := os.Stat(\"ran\"); err != nil {\n\t\tos.WriteFile(\"ran\", nil, 0o644)\n\t\tt.Fatal(F())\n\t}\n}\n",
	})
	if len(r.failing) != 1 || r.failing[0] != "broken" {
		t.Errorf("failing = %v", r.failing)
	}
	if len(r.flaky) != 1 || r.flaky[0] != "flaky" {
		t.Errorf("flaky = %v", r.flaky)
	}
	if h, _ := r.dimension(hygiene); h > flakyCap {
		t.Errorf("hygiene = %v, want at most %v", h, flakyCap)
	}
	if !strings.Contains(out, "FAILING PACKAGES") {
		t.Errorf("report hides the failure:\n%s", out)
	}
}

func TestNoTestsScoresZero(t *testing.T) {
	t.Parallel()
	r, out := scoreModule(t, map[string]string{"domain/a.go": add})
	if r.score() != 0 || !strings.Contains(out, "No unit tests found") {
		t.Errorf("score = %v\n%s", r.score(), out)
	}
}

func TestTypeOnlyCorePackageIsNotReportedAsUncovered(t *testing.T) {
	t.Parallel()
	r, _ := scoreModule(t, map[string]string{
		"entity/a.go":      "package entity\n\ntype A struct{ ID int }\n",
		"entity/a_test.go": "package entity\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {\n\tif (A{ID: 1}).ID != 1 {\n\t\tt.Fatal()\n\t}\n}\n",
		"domain/a.go":      add,
		"domain/a_test.go": "package domain\n\nimport \"testing\"\n\nfunc TestNothing(t *testing.T) {}\n",
	})
	if len(r.weakCore) != 1 || !strings.HasPrefix(r.weakCore[0], "domain") {
		t.Errorf("weakCore = %v, want domain alone: entity has no statements to cover", r.weakCore)
	}
}

func TestPiecewise(t *testing.T) {
	t.Parallel()
	points := [][2]float64{{30, 1}, {120, 0.7}, {600, 0.3}}
	for x, want := range map[float64]float64{0: 1, 30: 1, 75: 0.85, 120: 0.7, 600: 0.3, 9000: 0.3} {
		if got := piecewise(x, points); math.Abs(got-want) > 1e-9 {
			t.Errorf("piecewise(%v) = %v, want %v", x, got, want)
		}
	}
}
