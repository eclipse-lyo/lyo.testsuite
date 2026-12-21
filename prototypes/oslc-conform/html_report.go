package main

import (
	"fmt"
	"html/template"
	"io"
	"sort"
	"strings"
)

type htmlCategoryRow struct {
	Name         string
	Passed       int
	Failed       int
	CantTell     int
	Inapplicable int
	Total        int
}

type htmlReportData struct {
	Subject         SubjectInfo
	Summary         SolidSummary
	Version         string
	ElapsedLabel    string
	OverallPass     bool
	TotalCount      int
	PassedCount     int
	FailedCount     int
	CantTellCount   int
	InappCount      int
	MustFailedCount int
	Categories      []htmlCategoryRow
	Results         []TestResult
}

var htmlReportTmpl = template.Must(template.New("report").Funcs(template.FuncMap{
	"upper": strings.ToUpper,
	"outcomeClass": func(o Outcome) string {
		switch o {
		case OutcomePassed:
			return "badge-pass"
		case OutcomeFailed:
			return "badge-fail"
		case OutcomeCantTell:
			return "badge-warn"
		default:
			return "badge-muted"
		}
	},
	"levelClass": func(l ReqLevel) string {
		switch l {
		case ReqMUST, ReqMUSTNOT:
			return "level-must"
		case ReqSHOULD, ReqSHOULDNOT:
			return "level-should"
		default:
			return "level-may"
		}
	},
}).Parse(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>OSLC Conformance Report — {{.Subject.Name}}</title>
<style>
  :root {
    --bg: #f8fafc;
    --surface: #ffffff;
    --text: #0f172a;
    --muted: #475569;
    --border: #e2e8f0;
    --pass-bg: #dcfce7; --pass-fg: #166534;
    --fail-bg: #fee2e2; --fail-fg: #991b1b;
    --warn-bg: #fef3c7; --warn-fg: #92400e;
    --mute-bg: #f1f5f9; --mute-fg: #475569;
    --accent: #2563eb;
  }
  * { box-sizing: border-box; }
  body {
    margin: 0;
    font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, Inter, sans-serif;
    background: var(--bg);
    color: var(--text);
    line-height: 1.5;
  }
  .container { max-width: 1120px; margin: 0 auto; padding: 2rem 1.25rem 3rem; }
  header {
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: 12px;
    padding: 1.5rem 1.75rem;
    margin-bottom: 1.5rem;
    display: flex;
    flex-wrap: wrap;
    justify-content: space-between;
    align-items: flex-start;
    gap: 1rem;
  }
  h1 { margin: 0 0 0.35rem; font-size: 1.45rem; }
  h2 { margin: 1.75rem 0 0.75rem; font-size: 1.1rem; }
  .meta { color: var(--muted); font-size: 0.9rem; }
  .meta code { background: var(--mute-bg); padding: 0.1rem 0.4rem; border-radius: 4px; font-size: 0.85em; }
  .status-pill {
    font-weight: 700;
    font-size: 0.9rem;
    padding: 0.4rem 0.9rem;
    border-radius: 999px;
    letter-spacing: 0.03em;
  }
  .cards {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(150px, 1fr));
    gap: 0.85rem;
    margin-bottom: 1.5rem;
  }
  .card {
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: 10px;
    padding: 1rem 1.15rem;
  }
  .card .label { font-size: 0.78rem; text-transform: uppercase; letter-spacing: 0.05em; color: var(--muted); }
  .card .value { font-size: 1.65rem; font-weight: 700; margin-top: 0.2rem; }
  .card.pass .value { color: var(--pass-fg); }
  .card.fail .value { color: var(--fail-fg); }
  .card.warn .value { color: var(--warn-fg); }
  .panel {
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: 10px;
    overflow-x: auto;
  }
  table { width: 100%; border-collapse: collapse; font-size: 0.9rem; }
  th, td { text-align: left; padding: 0.65rem 0.9rem; border-bottom: 1px solid var(--border); vertical-align: top; }
  th { background: #f8fafc; font-size: 0.78rem; text-transform: uppercase; letter-spacing: 0.04em; color: var(--muted); }
  tr:last-child td { border-bottom: none; }
  td.num, th.num { text-align: right; font-variant-numeric: tabular-nums; }
  .badge {
    display: inline-block;
    padding: 0.15rem 0.55rem;
    border-radius: 999px;
    font-size: 0.75rem;
    font-weight: 600;
    white-space: nowrap;
  }
  .badge-pass { background: var(--pass-bg); color: var(--pass-fg); }
  .badge-fail { background: var(--fail-bg); color: var(--fail-fg); }
  .badge-warn { background: var(--warn-bg); color: var(--warn-fg); }
  .badge-muted { background: var(--mute-bg); color: var(--mute-fg); }
  .level-must { background: #ede9fe; color: #5b21b6; }
  .level-should { background: #e0f2fe; color: #075985; }
  .level-may { background: var(--mute-bg); color: var(--mute-fg); }
  .test-id { font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace; font-size: 0.84rem; font-weight: 600; }
  .test-title { color: var(--muted); font-size: 0.83rem; margin-top: 0.15rem; }
  .details { font-size: 0.85rem; word-break: break-word; }
  a { color: var(--accent); text-decoration: none; }
  a:hover { text-decoration: underline; }
  footer {
    margin-top: 2rem;
    padding-top: 1rem;
    border-top: 1px solid var(--border);
    color: var(--muted);
    font-size: 0.85rem;
    display: flex;
    flex-wrap: wrap;
    justify-content: space-between;
    gap: 0.75rem;
  }
</style>
</head>
<body>
<div class="container">
  <header>
    <div>
      <h1>{{.Subject.Name}}</h1>
      <div class="meta">
        Target: <code>{{.Subject.URI}}</code>
        {{if .Subject.Revision}} &middot; Revision: <code>{{.Subject.Revision}}</code>{{end}}
        {{if .Subject.Homepage}} &middot; <a href="{{.Subject.Homepage}}" target="_blank" rel="noopener">Homepage</a>{{end}}
      </div>
      <div class="meta">
        Generated: {{.Summary.ResultDate}} &middot; Duration: {{.ElapsedLabel}} &middot; Harness: <code>oslc-conform</code> ({{.Version}})
      </div>
    </div>
    <div>
      {{if .OverallPass}}
        <span class="status-pill badge-pass">MUST CONFORMANT</span>
      {{else}}
        <span class="status-pill badge-fail">{{.MustFailedCount}} MUST FAILURE{{if ne .MustFailedCount 1}}S{{end}}</span>
      {{end}}
    </div>
  </header>

  <section class="cards">
    <div class="card"><div class="label">Total Checks</div><div class="value">{{.TotalCount}}</div></div>
    <div class="card pass"><div class="label">Passed</div><div class="value">{{.PassedCount}}</div></div>
    <div class="card fail"><div class="label">Failed</div><div class="value">{{.FailedCount}}</div></div>
    <div class="card warn"><div class="label">CantTell</div><div class="value">{{.CantTellCount}}</div></div>
    <div class="card"><div class="label">Inapplicable</div><div class="value">{{.InappCount}}</div></div>
  </section>

  <h2>Summary by Category</h2>
  <div class="panel">
    <table>
      <thead>
        <tr>
          <th>Category</th>
          <th class="num">Passed</th>
          <th class="num">Failed</th>
          <th class="num">CantTell</th>
          <th class="num">Inapplicable</th>
          <th class="num">Total</th>
        </tr>
      </thead>
      <tbody>
        {{range .Categories}}
        <tr>
          <td><code>{{.Name}}</code></td>
          <td class="num">{{.Passed}}</td>
          <td class="num">{{.Failed}}</td>
          <td class="num">{{.CantTell}}</td>
          <td class="num">{{.Inapplicable}}</td>
          <td class="num"><strong>{{.Total}}</strong></td>
        </tr>
        {{end}}
      </tbody>
    </table>
  </div>

  <h2>Detailed Assertions</h2>
  <div class="panel">
    <table>
      <thead>
        <tr>
          <th>Category</th>
          <th>Test Case</th>
          <th>Level</th>
          <th>Outcome</th>
          <th>Details</th>
        </tr>
      </thead>
      <tbody>
        {{range .Results}}
        <tr>
          <td><code>{{.Category}}</code></td>
          <td>
            <div class="test-id">{{.ID}}</div>
            <div class="test-title">{{.Title}}{{if .SpecRef}} &middot; <a href="{{.SpecRef}}" target="_blank" rel="noopener">Spec</a>{{end}}</div>
          </td>
          <td><span class="badge {{levelClass .Level}}">{{.Level}}</span></td>
          <td><span class="badge {{outcomeClass .Outcome}}">{{upper (printf "%s" .Outcome)}}</span></td>
          <td class="details">{{.Description}}</td>
        </tr>
        {{end}}
      </tbody>
    </table>
  </div>

  <footer>
    <div>Machine-readable outputs: <a href="report.ttl">report.ttl</a> (W3C EARL 1.0 Turtle) &middot; <a href="summary.json">summary.json</a></div>
    <div>Generated by <a href="https://github.com/eclipse-lyo/lyo.testsuite" target="_blank" rel="noopener">Eclipse Lyo oslc-conform</a></div>
  </footer>
</div>
</body>
</html>
`))

func WriteHTMLReport(w io.Writer, subject SubjectInfo, summary SolidSummary, results []TestResult) error {
	catMap := map[string]*htmlCategoryRow{}
	catOrder := []string{}
	data := htmlReportData{
		Subject:      subject,
		Summary:      summary,
		Version:      Version,
		ElapsedLabel: fmt.Sprintf("%.2f s", summary.ElapsedTime/1000.0),
		TotalCount:   len(results),
		Results:      results,
	}

	for _, r := range results {
		row, ok := catMap[r.Category]
		if !ok {
			row = &htmlCategoryRow{Name: r.Category}
			catMap[r.Category] = row
			catOrder = append(catOrder, r.Category)
		}
		row.Total++
		switch r.Outcome {
		case OutcomePassed:
			row.Passed++
			data.PassedCount++
		case OutcomeFailed:
			row.Failed++
			data.FailedCount++
			if r.Level == ReqMUST || r.Level == ReqMUSTNOT {
				data.MustFailedCount++
			}
		case OutcomeCantTell:
			row.CantTell++
			data.CantTellCount++
		case OutcomeInapplicable:
			row.Inapplicable++
			data.InappCount++
		}
	}

	sort.Strings(catOrder)
	for _, name := range catOrder {
		data.Categories = append(data.Categories, *catMap[name])
	}
	data.OverallPass = data.MustFailedCount == 0

	return htmlReportTmpl.Execute(w, data)
}
