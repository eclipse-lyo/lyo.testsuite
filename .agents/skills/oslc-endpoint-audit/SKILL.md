---
name: oslc-endpoint-audit
description: Discover, configure, test, and draft a prioritized OSLC conformance bug report for any OSLC server endpoint using the Go CLI (oslc-conform) and/or legacy Java lyo.testsuite. Use when asked to test an OSLC endpoint, audit OSLC compliance, or prepare an OSLC bug report with EARL output.
---

# OSLC Endpoint Audit & Bug Report Workflow

Follow these steps in exact order. Do not skip discovery, do not commit credentials, and do not file a GitHub issue on a public repository until the user approves the draft report.

## Step 0: Target Repository Git Pre-Flight Check (When Testing a Local Repo)

Before building or testing a local target repository:

```powershell
git -C "<TARGET_REPO>" fetch --quiet
git -C "<TARGET_REPO>" status -sb
git -C "<TARGET_REPO>" rev-parse --short HEAD
git -C "<TARGET_REPO>" symbolic-ref refs/remotes/origin/HEAD 2>$null
```

1. Verify the repository is on its default branch (`main` or `master`), has **0 commits behind** `origin/<default>`, and check whether the working tree is dirty.
2. If it is on a non-default branch, behind the remote, or dirty: **do NOT switch branches, reset, or pull automatically.** Stop and ask the user whether they want to switch to the default branch and pull, or run the audit against the current checkout.
3. Record the exact target commit hash (`git describe --long --dirty --always --tags` or `<short-sha>` / `<short-sha>-dirty`) and branch in the report's **Test Run Metadata**. When auditing a user-authorized dirty working tree, always append `-dirty` (similar to `git describe --dirty`).

## Step 1: Discover OSLC Endpoints

Given a base URL `<BASE_URL>` (no trailing slash), probe standard OSLC discovery paths:

```powershell
$base = "<BASE_URL>"
foreach ($p in @(
  "/.well-known/oslc/rootservices.xml",
  "/oslc/rootservices",
  "/services/rootservices",
  "/oslc/catalog",
  "/services/catalog/singleton",
  "/oslc/trs",
  "/services/trs"
)) {
  $res = curl.exe -s -o $null -w "%{http_code} %{content_type}" -H "Accept: application/rdf+xml, text/turtle;q=0.9" "$base$p"
  Write-Host "$p -> $res"
}
```

1. Record the working **Catalog URI** (`200 OK` returning `oslc:ServiceProviderCatalog`) and optional **TRS URI**.
2. Fetch the Catalog with `Accept: text/turtle` (fallback `application/rdf+xml`) and pick one `oslc:serviceProvider` URI (`<SP_URI>`).
3. Fetch `<SP_URI>` with `Accept: text/turtle` and record:
   - `oslc:domain` (e.g., `http://open-services.net/ns/rm#` or `http://open-services.net/ns/cm#`)
   - Whether `oslc:creationFactory` exists (`true`/`false`)
   - Whether `oslc:queryCapability` exists (`true`/`false`) and its `oslc:queryBase` URI (`<QUERY_BASE>`)
   - Any `oslc:resourceShape` URI
4. If `<QUERY_BASE>` exists, fetch it with `Accept: text/turtle` and pick one real resource's `dcterms:identifier` (or `dcterms:title`) for query tests. Never use fake placeholder values like `test`.

## Step 2: Create Test Configuration (For Legacy Java Suite)

Copy `assets/suiteconfig.template.properties` into a temporary/scratch location (never commit secrets into the repo) and fill in:
- `baseUri=<CATALOG_URI>`
- `useThisServiceProvider=<SP_URI>`
- `implName=<Human-readable server name>`
- `testVersions=<oslc:domain URI>`
- `supportCreationFactory=<true|false>`
- `supportQuery=<true|false>`
- `queryEqualityProperty` & `queryEqualityValue` (from Step 1.4)
- `queryComparisonProperty` & `queryComparisonValue` (a value that splits the dataset for `<` / `>` comparisons)

## Step 3: Capture Suite Version & Environment Metadata

Run and record exact outputs (placed at the **very end** of the report):

```powershell
git describe --long --dirty --always --tags
java -version
mvn -version
```

If using `oslc-conform`, also record `go version` (or `mise exec go@1.27.5 -- go version`).

## Step 4: Execute Test Suites

### 4a. Go CLI (`oslc-conform`) — Fast + EARL Output
```powershell
.\prototypes\oslc-conform\bin\oslc-conform-windows-amd64.exe `
  --target "<CATALOG_URI>" `
  --output "<OUTPUT_DIR>" `
  --ignore-failures
```
Add `--trs "<TRS_URI>"` if TRS was discovered. Add `--auth "<user>:<pass>"` only if required (never paste credentials into reports). Prefer `--output reports/<server-slug>` (gitignored). Verify `<OUTPUT_DIR>\report.ttl`, `<OUTPUT_DIR>\summary.json`, and `<OUTPUT_DIR>\report.html` are created.

### 4b. Legacy Java `lyo.testsuite` (Optional / Deeper Query & Fetch Coverage)
Note: In PowerShell, always quote `-D` arguments containing dots.

```powershell
mvn -B --settings .mvn/settings.xml -f org.eclipse.lyo.testsuite.server/pom.xml test `
  "-DskipTests=false" `
  "-Dtest=org.eclipse.lyo.testsuite.DynamicSuiteBuilder" `
  "-Dprops=<PATH_TO_PROPERTIES>" `
  "-Dspotless.skip=true" `
  "-Drewrite.skip=true" -fae
```

Also capture any `org.apache.jena.riot` warnings (e.g., invalid `rdf:XMLLiteral` values) and HTTP header anomalies (e.g., missing `OSLC-Core-Version`, wrong `oslc:totalCount` datatype).

## Step 5: Look Up Exact OSLC Spec Conformance Clauses & Anchors

Every `MUST`, `SHOULD`, or `MAY` finding MUST cite the exact conformance clause identifier as a Markdown link to the **inline conformance clause HTML anchor** in the published OASIS OSLC spec (NOT the summary table at the bottom of the page).

- Local spec source checkout: `C:\src\oslc\misc\oslc-specs\specs` (`core/`, `query/`, `rm/`, `cm/`, `qm/`, `trs/`, etc.)
- Published OASIS OS URLs:
  - Core Part 1: `https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/oslc-core.html` (`[CORE-*]`)
  - Discovery Part 2: `https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/discovery.html` (`[DIS-*]`)
  - Resource Preview Part 3: `https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/resource-preview.html` (`[RP-*]`)
  - Resource Shape Part 6: `https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/resource-shape.html` (`[RS-*]`)
  - Core Shapes: `https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/core-shapes.html` (`#ServiceProviderCatalogShape`, `#ResponseInfoShape`, etc.)
  - Query 3.0: `https://docs.oasis-open-projects.org/oslc-op/query/v3.0/os/oslc-query.html` (`[QUERY-*]`)

ReSpec generates inline `<p class="conformance" id="...">` anchors (`#cc-...` or explicit `#...`) on the rendered OASIS HTML pages. Extract exact `[LABEL]` + `#id` pairs directly from the published page rather than guessing anchors:

```powershell
$html = curl.exe -s "https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/oslc-core.html"
[regex]::Matches($html, '<p[^>]*class="conformance"[^>]*>.*?</p>', 'Singleline') | ForEach-Object {
  $id  = [regex]::Match($_.Value, 'id="([^"]+)"').Groups[1].Value
  $lbl = [regex]::Match($_.Value, 'class="conformance-label">\[([^\]]+)\]').Groups[1].Value
  if ($lbl) { Write-Host "[$lbl] #$id" }
}
```

Format every citation as `[CLAUSE-ID](https://docs.oasis-open-projects.org/...#<inline-id>)`.

## Step 6: Prioritize Findings

Classify every failure and warning strictly by this rubric:

1. **P1 — MUST Failures & Incorrectly Implemented SHOULD/MAY Features**
   - Any failed `MUST` / `MUST NOT` rule (e.g., missing `OSLC-Core-Version` per `[CORE-44]`).
   - Any `SHOULD` or `MAY` feature that **is implemented, but implemented incorrectly** (e.g., broken/404 `oslc:resourceShape` link, invalid `rdf:XMLLiteral` lexical syntax, broken compound `oslc.where` query, returning wrong `Content-Type` or `200` instead of `406` on invalid `Accept`).
2. **P2 — Missing SHOULD Features**
   - Unimplemented `SHOULD` requirements (e.g., missing `dcterms:title` on `oslc:ServiceProviderCatalog`).
3. **P3 — Missing MAY Features**
   - Unimplemented optional `MAY` features (e.g., CreationFactory on a read-only server, TRS if not implemented).

## Step 7: Draft Bug Report & Verify Repo Before Filing

1. Populate `assets/bug-report-template.md` with:
   - Per-category pass/fail/cantTell/inapplicable table.
   - Prioritized P1 / P2 / P3 findings with verified inline spec clause links, concrete evidence, and sanitized reproduction `curl` commands.
   - Attached/embedded EARL 1.0 Turtle (`report.ttl`).
   - **Test Run Metadata at the very end of the report** (endpoint URL, UTC timestamp, runner type Java/Go, `git describe --long --dirty --always --tags`, OS/runtime versions). **Never include credentials or tokens.**
2. Before filing on GitHub, verify repository visibility:
   ```powershell
   gh repo view <owner>/<repo> --json nameWithOwner,isPrivate,visibility
   ```
3. **PowerShell backtick gotcha (Windows):** When embedding `report.ttl` into the issue body via PowerShell, **never** put Markdown code fences (` ``` `) inside double-quoted strings or `@"..."@` here-strings — PowerShell treats `` ` `` as an escape character and silently turns triple backticks into double backticks. Build fences with single quotes (`$fence = '```'`, or `@'...'@`) or write the body file directly with a file-writing tool, then verify before filing:
   ```powershell
   Select-String -Path <BODY_FILE> -Pattern '^```turtle$|^```$'
   ```
4. **Filing policy by repository visibility:**
   - **Private repository (`isPrivate: true`):** You may file the issue automatically via `gh issue create` once the EARL fences and report contents are verified.
   - **Public repository (`isPrivate: false`):** Do **NOT** file automatically — show the draft report to the user and wait for explicit approval before running `gh issue create`.
