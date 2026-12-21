package main

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type multiFlag []string

func (m *multiFlag) String() string { return strings.Join(*m, ",") }
func (m *multiFlag) Set(v string) error {
	*m = append(*m, v)
	return nil
}

type OutcomeCounts struct {
	Passed       int `json:"passed,omitempty"`
	Failed       int `json:"failed,omitempty"`
	CantTell     int `json:"cantTell,omitempty"`
	Untested     int `json:"untested,omitempty"`
	Inapplicable int `json:"inapplicable,omitempty"`
}

func (c *OutcomeCounts) inc(o Outcome) {
	switch o {
	case OutcomePassed:
		c.Passed++
	case OutcomeFailed:
		c.Failed++
	case OutcomeCantTell:
		c.CantTell++
	case OutcomeUntested:
		c.Untested++
	case OutcomeInapplicable:
		c.Inapplicable++
	}
}

type SolidSummary struct {
	Subject      SubjectInfo                `json:"subject,omitempty"`
	ResultDate   string                     `json:"resultDate"`
	ElapsedTime  float64                    `json:"elapsedTime"`
	MustFeatures OutcomeCounts              `json:"mustFeatures"`
	Features     map[ReqLevel]OutcomeCounts `json:"features"`
	Categories   map[string]OutcomeCounts   `json:"categories,omitempty"`
}

func loadProperties(path string) map[string]string {
	props := map[string]string{}
	f, err := os.Open(path)
	if err != nil {
		return props
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "!") {
			continue
		}
		if idx := strings.IndexByte(line, '='); idx > 0 {
			k := strings.TrimSpace(line[:idx])
			v := strings.TrimSpace(line[idx+1:])
			props[k] = v
		}
	}
	return props
}

func loadTolerable(path string) map[string]bool {
	out := map[string]bool{}
	if path == "" {
		return out
	}
	f, err := os.Open(path)
	if err != nil {
		return out
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line != "" && !strings.HasPrefix(line, "#") {
			out[line] = true
		}
	}
	return out
}

func main() {
	var (
		coverage          bool
		ignoreFailures    bool
		skipReports       bool
		skipTeardown      bool
		outputDir         string
		target            string
		subjects          string
		tolerablePath     string
		trsURI            string
		auth              string
		jazzFormURL       string
		cookie            string
		subjectName       string
		subjectRev        string
		subjectHomepage   string
		timeoutSec        int
		filters           multiFlag
		sources           multiFlag
		statuses          multiFlag
	)

	flag.BoolVar(&coverage, "coverage", false, "produce a coverage report only")
	flag.Var(&filters, "filter", "feature filter(s) (repeatable)")
	flag.Var(&filters, "f", "feature filter(s) (shorthand)")
	flag.BoolVar(&ignoreFailures, "ignore-failures", false, "return success even if there are failures")
	flag.StringVar(&outputDir, "output", "reports", "output directory")
	flag.StringVar(&outputDir, "o", "reports", "output directory (shorthand)")
	flag.Var(&sources, "source", "URL or path to test source(s) or legacy suiteconfig.properties")
	flag.Var(&sources, "s", "URL or path to test source(s) (shorthand)")
	flag.BoolVar(&skipReports, "skip-reports", false, "skip report generation")
	flag.BoolVar(&skipTeardown, "skip-teardown", false, "skip teardown")
	flag.Var(&statuses, "status", "status(es)/requirement level(s) of tests to run (MUST, SHOULD, MAY)")
	flag.StringVar(&subjects, "subjects", "", "URL or path to test subject config (Turtle)")
	flag.StringVar(&target, "target", "", "target server catalog URI")
	flag.StringVar(&target, "t", "", "target server catalog URI (shorthand)")
	flag.StringVar(&tolerablePath, "tolerable-failures", "", "path to a list of tests known to fail")
	flag.StringVar(&trsURI, "trs", "", "optional OSLC TRS 2.0 endpoint URI")
	flag.StringVar(&auth, "auth", "", "optional Basic/Form Auth credentials (user:pass)")
	flag.StringVar(&jazzFormURL, "jazz-form-auth", "", "optional IBM Jazz j_security_check URL for form auth")
	flag.StringVar(&cookie, "cookie", "", "optional raw Cookie header for authenticated requests")
	flag.StringVar(&subjectName, "subject-name", "", "optional human-readable name of the server under test")
	flag.StringVar(&subjectRev, "subject-rev", "", "optional version or git commit revision of the server under test")
	flag.StringVar(&subjectHomepage, "subject-homepage", "", "optional homepage or repository URL of the server under test")
	flag.IntVar(&timeoutSec, "timeout", 10, "HTTP timeout in seconds")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "usage: oslc-conform [options]\n")
		fmt.Fprintf(os.Stderr, "OSLC Conformance Test CLI (Solid CTH-compatible flags + W3C EARL 1.0 Turtle output)\n\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	if coverage {
		fmt.Printf("OSLC Conformance Test Coverage (%d tests):\n", len(AllTestDefs))
		for _, d := range AllTestDefs {
			fmt.Printf("  [%-6s] %-32s (%s) — %s\n", d.Level, d.ID, d.Category, d.Title)
		}
		return
	}

	// Support loading legacy suiteconfig.properties via --source
	subjInfo := SubjectInfo{
		URI:         target,
		Name:        "OSLC Server Under Test",
		Description: "Evaluated by oslc-conform",
	}
	user, pass := "", ""
	if auth != "" {
		parts := strings.SplitN(auth, ":", 2)
		user = parts[0]
		if len(parts) == 2 {
			pass = parts[1]
		}
	}
	for _, src := range sources {
		if strings.HasSuffix(strings.ToLower(src), ".properties") {
			p := loadProperties(src)
			if target == "" && p["baseUri"] != "" {
				target = p["baseUri"]
				subjInfo.URI = target
			}
			if p["implName"] != "" {
				subjInfo.Name = p["implName"]
			}
			if user == "" && p["userId"] != "" {
				user = p["userId"]
				pass = p["pw"]
			}
			if jazzFormURL == "" && p["formUri"] != "" {
				jazzFormURL = p["formUri"]
			}
		}
	}

	if target == "" {
		fmt.Fprintln(os.Stderr, "Error: --target (or --source <suiteconfig.properties> with baseUri) is required.")
		flag.Usage()
		os.Exit(2)
	}
	if subjInfo.URI == "" {
		subjInfo.URI = target
	}
	if subjectName != "" {
		subjInfo.Name = subjectName
	}
	if subjectRev != "" {
		subjInfo.Revision = subjectRev
	}
	if subjectHomepage != "" {
		subjInfo.Homepage = subjectHomepage
	}

	ctx := context.Background()
	start := time.Now()
	cfg := RunnerConfig{
		TargetCatalog: target,
		TRSURI:        trsURI,
		Username:      user,
		Password:      pass,
		JazzFormURL:   jazzFormURL,
		Cookie:        cookie,
		Timeout:       time.Duration(timeoutSec) * time.Second,
		Filters:       filters,
		Statuses:      statuses,
	}

	results := RunSuite(ctx, cfg)
	elapsed := time.Since(start)

	// Print human-readable table
	tolerable := loadTolerable(tolerablePath)
	summary := SolidSummary{
		Subject:     subjInfo,
		ResultDate:  time.Now().UTC().Format(time.RFC3339),
		ElapsedTime: float64(elapsed.Milliseconds()),
		Features:    map[ReqLevel]OutcomeCounts{},
		Categories:  map[string]OutcomeCounts{},
	}

	mustFailed := 0
	for _, r := range results {
		fmt.Printf("[%s] %-12s %-32s %s\n", r.Level, strings.ToUpper(string(r.Outcome)), r.ID, r.Description)
		c := summary.Features[r.Level]
		c.inc(r.Outcome)
		summary.Features[r.Level] = c
		cat := summary.Categories[r.Category]
		cat.inc(r.Outcome)
		summary.Categories[r.Category] = cat
		if r.Level == ReqMUST || r.Level == ReqMUSTNOT {
			summary.MustFeatures.inc(r.Outcome)
			if r.Outcome == OutcomeFailed && !tolerable[r.ID] {
				mustFailed++
			}
		}
	}

	// Solid-compatible ResultLogger JSON line
	jsonBytes, _ := json.Marshal(summary)
	fmt.Printf("\n[ResultLogger] %s\n", string(jsonBytes))

	if !skipReports {
		if err := os.MkdirAll(outputDir, 0o755); err != nil {
			fmt.Fprintf(os.Stderr, "Error creating output dir: %v\n", err)
			os.Exit(1)
		}
		reportPath := filepath.Join(outputDir, "report.ttl")
		f, err := os.Create(reportPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error creating %s: %v\n", reportPath, err)
			os.Exit(1)
		}
		if err := WriteEARLReport(ctx, f, subjInfo, results); err != nil {
			f.Close()
			fmt.Fprintf(os.Stderr, "Error writing EARL report: %v\n", err)
			os.Exit(1)
		}
		f.Close()
		fmt.Printf("EARL Turtle report written to: %s\n", reportPath)

		summaryPath := filepath.Join(outputDir, "summary.json")
		prettyJSON, err := json.MarshalIndent(summary, "", "  ")
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error marshaling summary JSON: %v\n", err)
			os.Exit(1)
		}
		if err := os.WriteFile(summaryPath, append(prettyJSON, '\n'), 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "Error writing %s: %v\n", summaryPath, err)
			os.Exit(1)
		}
		fmt.Printf("JSON summary written to:       %s\n", summaryPath)

		htmlPath := filepath.Join(outputDir, "report.html")
		hf, err := os.Create(htmlPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error creating %s: %v\n", htmlPath, err)
			os.Exit(1)
		}
		if err := WriteHTMLReport(hf, subjInfo, summary, results); err != nil {
			hf.Close()
			fmt.Fprintf(os.Stderr, "Error writing HTML report: %v\n", err)
			os.Exit(1)
		}
		hf.Close()
		fmt.Printf("HTML report written to:        %s\n", htmlPath)
	}

	if mustFailed > 0 && !ignoreFailures {
		os.Exit(1)
	}
}
