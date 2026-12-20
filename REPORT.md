# OSLC Next-Generation Test Suite — Investigation & Prototype Report

**Date:** 2026-12-20  
**Repository:** `c:\src\oslc\jvm\lyo-misc\lyo.testsuite` (branch `main`, clean working tree at start)

---

## 1. Environment & Legacy Repository Inspection

- **Toolchain detected:**
  - Java: Temurin `25.0.5.1` (default via `mise`); JDK 8, 11, 17, 21, 25, 27 available
  - Maven: `3.10.3` (default via `mise`); `3.9.16` also available
  - Go: Not yet on `PATH` (to be checked / installed via `mise` for Spike 2)
- **Legacy repository structure:**
  - Build root: `org.eclipse.lyo.testsuite.build/pom.xml` (uses `lyo-bom:7.0.0-SNAPSHOT`, Maven Enforcer with `requireMavenVersion`, `requireJavaVersion`, `banDuplicatePomDependencyVersions`, `requireUpperBoundDeps`, `dependencyConvergence`)
  - Test modules: `org.eclipse.lyo.testsuite.server`, `org.eclipse.lyo.testsuite.trs`
  - CI workflow: `.github/workflows/maven-core-cm.yml` — builds `oslc-op/refimpl`, starts it via `docker compose`, seeds RM data via `client-toolchain.jar --init-servers rm`, then executes `scripts/run-suite.sh`
  - Local `refimpl` checkouts found at `C:\src\oslc\jvm\lyo-servers\refimpl` (plus `C:\src\oslc\misc\refimpl` and `C:\src\oslc\net\refimpl`).


---

## 2. Legacy Test Suite Baseline

### 2.1 Build & Enforcer Verification
- **Command:** `mvn -B --settings .mvn/settings.xml -f org.eclipse.lyo.testsuite.build/pom.xml clean package "-DskipTests" "-Dspotless.skip=true" "-Drewrite.skip=true"`
- **Result:** **PASS** (`BUILD SUCCESS` in 1m 18s on JDK 25 / Maven 3.10.3).
  - All Maven Enforcer rules (`RequireMavenVersion`, `RequireJavaVersion`, `BanDuplicatePomDependencyVersions`, `RequireUpperBoundDeps`, `DependencyConvergence`) passed across `lyo-testsuite-build`, `testsuite-server`, and `testsuite-trs`.
- Next: awaiting `oslc-op/refimpl` build + Docker Compose startup to execute the full CM and TRS test suites.

---

## 3. Spike 1: Solid Conformance Test Harness + Lyo 7.0.0.Beta4 BOM + Maven Enforcer

### 3.1 Solid Harness Architecture Findings
- **Repository:** `https://github.com/solid-contrib/conformance-test-harness` (`1.2.3-SNAPSHOT`)
- **Stack:** Java 17+, Quarkus `3.35.0` (`quarkus-bom`), Eclipse RDF4J `5.3.1` (`rdf4j-bom`), Karate `1.5.2` (`karate-core` + GraalVM JS `25.0.3`), Jersey `3.1.11`, `commons-cli` `1.11.0`, Qute HTML+RDFa templates.
- **Build caveat:** `generate-sources` invokes `frontend-maven-plugin` (`npx @inrupt/artifact-generator@4.0.0`), pulling Node.js + npm packages during Maven builds (~12 min cold compile).
- **Reporting:** Exports EARL 1.0 + DOAP + DCTERMS Turtle (`report.ttl`) from RDF4J `DataRepository`, plus HTML+RDFa (`report.html`, `coverage.html`) and JSON `ResultLogger` stdout summary.

### 3.2 Compatibility Test: `lyo-bom:7.0.0.Beta4` + `lyo-validation:7.0.0.Beta4` + Maven Enforcer
- **Latest Lyo 7 Beta on Maven Central:** `org.eclipse.lyo:lyo-bom:7.0.0.Beta4` (verified via Maven Central `maven-metadata.xml`).
- **Test setup:** Copied `solid-contrib/conformance-test-harness` into an isolated spike project, imported `org.eclipse.lyo:lyo-bom:7.0.0.Beta4`, added `org.eclipse.lyo:lyo-validation`, and enabled `maven-enforcer-plugin:3.7.0` with all 5 rules from `lyo.testsuite` (`RequireMavenVersion [3.9.0,)`, `RequireJavaVersion [21,)`, `BanDuplicatePomDependencyVersions`, `RequireUpperBoundDeps`, `DependencyConvergence`).
- **Initial Enforcer findings (before pinning):**
  - **Zero** `DependencyConvergence` errors involving Lyo, Jena `6.2.0`, or RDF4J `5.3.1`! The only 3 convergence errors were pre-existing inside Solid's `karate-core` vs `graalvm` (`js-scriptengine`, `js-language`, `json-smart`).
  - Only **3** `RequireUpperBoundDeps` errors came from Lyo/Jena (`com.google.protobuf:protobuf-java` 4.33.2 → 4.35.1, `com.google.code.gson:gson` 2.13.2 → 2.14.0, `com.github.ben-manes.caffeine:caffeine` 3.2.3 → 3.2.4), where `quarkus-bom` managed slightly older versions than Jena 6.2.0.
  - The remaining 17 `RequireUpperBoundDeps` errors were pre-existing inside Solid's `quarkus-bom` vs `karate-core`/Armeria (Netty `4.1.132` vs `4.2.6`, SmallRye `2.17.0` vs `2.17.1`, `brotli4j`, `microprofile-config-api`, `failureaccess`, `nativeimage`).
- **Resolution & Verification:**
  - Added the 3 `karate-core` exclusions (`js-scriptengine`, `js-language`, `json-smart`) and `<dependencyManagement>` upper-bound pins (including `netty-bom:4.2.6.Final` and the 3 Jena pins).
  - **`mvn validate` Result:** **PASS (`BUILD SUCCESS` in 18.9s)** — all 5 Maven Enforcer rules passed:
    - `Rule 0: RequireMavenVersion passed`
    - `Rule 1: RequireJavaVersion passed`
    - `Rule 2: BanDuplicatePomDependencyVersions passed`
    - `Rule 3: RequireUpperBoundDeps passed`
    - `Rule 4: DependencyConvergence passed`
  - **`mvn test-compile` Result:** **PASS (`BUILD SUCCESS`)** — full main + test compilation succeeded with both RDF4J `5.3.1` and Lyo `7.0.0.Beta4` (`lyo-validation` + Jena `6.2.0`) on the same classpath.
- **Verdict for Spike 1:** **YES** — `lyo-bom:7.0.0.Beta4` + `lyo-validation` CAN coexist cleanly with Solid's conformance test harness and pass strict Maven Enforcer rules. Therefore, an RDF4J-only OSLC shape checker is **not** strictly required for the Java/Solid option (though note the heavy Quarkus + Karate + GraalVM + Node.js build/runtime footprint compared to Go).

### 2.2 Baseline Execution Against `oslc-op/refimpl`
- **Target setup:** Cloned clean `refimpl` (`aa330a9`) into scratch, applied `org.eclipse.lyo.testsuite.server/config/refimpl2020/cm/web.xml` (disabling basic auth on CM, matching `.github/workflows/maven-core-cm.yml`), built all 4 Docker images (`server-rm`, `server-cm`, `server-qm`, `server-am`), started via `docker compose up --detach`, and seeded RM via `client-toolchain.jar --init-servers rm`.
- **CM Suite (`org.eclipse.lyo.testsuite.DynamicSuiteBuilder`):**
  - Target: `http://localhost:8801/services/catalog/singleton` (`config/refimpl2020/cm/suiteconfig.properties`)
  - **Result:** **PASS** — `Tests run: 24, Failures: 0, Errors: 0, Skipped: 2` (`6.004 s` test execution; `BUILD SUCCESS`).
- **TRS 2.0 Suite (`org.eclipse.lyo.testsuite.oslcv2.trs.AllTests`):**
  - Target: `http://127.0.0.1:8800/services/trs` (seeded RM server)
  - **Result:** **PASS** — `Tests run: 23, Failures: 0, Errors: 0, Skipped: 0` (`5.444 s` test execution; `BUILD SUCCESS`).
  - Note: Warning emitted `Missing rdf:type ldp:Page` (recommended, not required).
- **Total Legacy Baseline:** **47 tests run, 45 passed, 0 failures, 0 errors, 2 skipped**.

---

## 4. Spike 2: Go OSLC Conformance Test CLI with `github.com/tggo/goRDFlib`

### 4.1 Library Discovery & Evaluation
- **Repository:** `https://github.com/tggo/goRDFlib` (by Ruslan Korennoy / `tggo`, commit `e9b11e2`, Go `1.26+`, BSD 3-Clause)
- **Capabilities verified:**
  - Pure Go, zero CGo — cross-compiles cleanly to Windows, Linux, and macOS from a single host.
  - W3C conformance badges: 4093/4093 W3C tests passing, including Turtle (313/313 + 1.2), RDF/XML (166/166 + 1.2), N-Triples, N-Quads, TriG, SPARQL 1.1 Query/Update, **SHACL (905/905)**, and JSON-LD.
  - Note: Built-in SHACL engine in `goRDFlib` (`shacl/` package) opens a direct path to validating OSLC ResourceShapes in Go by translating OSLC ResourceShapes to SHACL (the same strategy `lyo-validation` uses in Java!).

### 4.2 Prototype Implementation (`prototypes/oslc-cth-go`)
- **Location:** `prototypes/oslc-cth-go/` (`main.go`, `tests.go`, `earl.go`, `go.mod`, `README.md`)
- **Solid CTH CLI parity:**
  - Flags: `--target` / `-t`, `--output` / `-o`, `--filter` / `-f`, `--source` / `-s`, `--subjects`, `--status`, `--coverage`, `--skip-reports`, `--skip-teardown`, `--ignore-failures`, `--tolerable-failures`, plus OSLC extensions (`--trs`, `--auth`, `--timeout`).
  - Legacy `lyo.testsuite` compatibility: `--source` accepts existing `suiteconfig.properties` files (`baseUri`, `implName`, `userId`, `pw`).
  - Output: Solid-compatible `[ResultLogger]` JSON summary on stdout + W3C EARL 1.0 + DOAP + DCTERMS Turtle report (`report.ttl`) serialized via `goRDFlib/turtle`.
- **Rules re-implemented (26 total):**
  - `catalog` (10 rules): HTTP 200, Content-Type, RDF parse, `oslc:ServiceProviderCatalog` type, `dcterms:title` / `description` / `publisher` cardinality, `oslc:serviceProvider` discovery, `text/turtle` content negotiation.
  - `service-provider` (9 rules): HTTP 200, RDF parse, `oslc:ServiceProvider` type, `dcterms:title` cardinality, `oslc:service` presence, exactly one `oslc:domain` per service, `CreationFactory` & `QueryCapability` required properties, misplaced query param (`?oslc_cm:query`) invariance.
  - `shape` (2 rules): `oslc:resourceShape` dereferencing & `oslc:ResourceShape` type, `oslc:Property` required fields (`oslc:name`, `oslc:propertyDefinition`, `oslc:occurs`).
  - `trs` (5 rules): HTTP 200, `trs:TrackedResourceSet` type, `trs:base`, `trs:changeLog`, Base dereferencing + `trs:cutoffEvent`.

### 4.3 Live Verification Against `oslc-op/refimpl` & Cross-Compilation
- **Live run command:**
  ```powershell
  .\prototypes\oslc-cth-go\bin\oslc-cth-windows-amd64.exe `
    --source org.eclipse.lyo.testsuite.server/config/refimpl2020/cm/suiteconfig.properties `
    --trs http://127.0.0.1:8800/services/trs `
    --auth admin:admin `
    --output prototypes/oslc-cth-go/sample-reports
  ```
- **Live run result:** **26/26 PASSED** (22 `MUST`, 4 `SHOULD`, 0 failed) in **2.707 s**!
  - Parsed 199 triples from CM Catalog (both RDF/XML and Turtle), 194 triples from `sp_single` ServiceProvider, dereferenced `http://localhost:8801/services/resourceShapes/changeRequest` (31 `oslc:Property` entries verified), and verified RM TRS 2.0 + `trs:cutoffEvent`.
  - Generated valid EARL 1.0 Turtle at `prototypes/oslc-cth-go/sample-reports/report.ttl`.
- **Cross-compilation from single host (Go 1.27.5, zero CGo):**
  - `bin/oslc-cth-windows-amd64.exe` — **11.2 MB**
  - `bin/oslc-cth-linux-amd64` — **11.1 MB**
  - `bin/oslc-cth-darwin-arm64` — **10.6 MB**
- **Cleanup:** Stopped and removed the 4 temporary `refimpl` Docker containers (`docker compose down`).

---

## 5. Architecture Comparison & Recommendation

| Criterion | Legacy `lyo.testsuite` (Java/JUnit) | Option 1: Fork Solid CTH + `lyo-bom:7.0.0.Beta4` | Option 2: Go CLI (`oslc-cth-go` + `goRDFlib`) |
|---|---|---|---|
| **Baseline / Spike Status** | **PASS** (47 tests: 24 CM + 23 TRS) | **PASS** (all 5 Maven Enforcer rules + `test-compile`) | **PASS** (26/26 live vs RefImpl in 2.7s + EARL) |
| **Distribution** | Maven / JUnit runner (requires JDK + Maven) | Fat uber-jar / Docker image (requires JVM; ~12m cold build with Node/npx) | Single ~11 MB static binary for Windows/Linux/macOS, zero runtime |
| **RDF / Shape Engine** | Apache Jena 6.2.0 (`lyo-bom`) | RDF4J 5.3.1 + Jena 6.2.0 (`lyo-validation`) on same classpath | `github.com/tggo/goRDFlib` (RDF/XML, Turtle, JSON-LD, SPARQL 1.1, SHACL 905/905) |
| **EARL & HTML+RDFa** | Legacy custom XML/PDF | Built-in EARL Turtle + Qute HTML+RDFa + Karate DSL | EARL 1.0 Turtle implemented; HTML+RDFa straightforward via Go `html/template` |
| **Maintenance Risk** | High (legacy JUnit/Ant patterns) | Medium-High (Quarkus + Karate + GraalVM + Node.js + dual RDF stacks + Enforcer pins) | Low-Medium (`goRDFlib` is actively maturing; pin release tags; tiny dependency surface) |

### Recommended Next Steps
1. **If prioritizing fast adoption, zero-runtime CLI UX, and CI speed:** Continue with **`prototypes/oslc-cth-go`** — replace the local `go.mod` `replace` directive with a tagged `github.com/tggo/goRDFlib` release, port the remaining CM/QM/RM CRUD & Query tests, add OSLC ResourceShape → SHACL validation using `goRDFlib/shacl`, and add an HTML+RDFa report template matching Solid's `report.html`.
2. **If prioritizing immediate reuse of Solid's Karate `.feature` tests and `lyo-validation`:** Fork `solid-contrib/conformance-test-harness`, apply the verified `lyo-bom:7.0.0.Beta4` + Enforcer pins from Section 3.2, and write OSLC `.feature` specs.

---

## 6. Live Test Against `oslc-strictdoc-worker.andrew-c45.workers.dev` (ECSS EARM)

### 6.1 Endpoint Discovery
- **Root HTML:** `https://oslc-strictdoc-worker.andrew-c45.workers.dev/` (StrictDoc static export)
- **OSLC Catalog:** `https://oslc-strictdoc-worker.andrew-c45.workers.dev/oslc/catalog` (25 `oslc:ServiceProvider` entries, one per ECSS document; supports `application/rdf+xml` and `text/turtle` with `Vary: Accept`)
- **Sample ServiceProvider:** `https://oslc-strictdoc-worker.andrew-c45.workers.dev/oslc/service_provider/ECSS-M-ST-10C-Rev.-1` (domain `oslc_rm:`, 1 `QueryCapability`, 1 `SelectionDialog`, no `CreationFactory`, no TRS `/oslc/trs` -> 404)

### 6.2 `oslc-cth-go` Prototype Results
- **Command:** `.\prototypes\oslc-cth-go\bin\oslc-cth-windows-amd64.exe --target https://oslc-strictdoc-worker.andrew-c45.workers.dev/oslc/catalog --output prototypes/oslc-cth-go/sample-reports-strictdoc --ignore-failures`
- **Result:** **15 MUST passed, 2 SHOULD passed, 2 SHOULD failed, 1 MUST cantTell, 6 inapplicable** in **1.197 s** (EARL output at `prototypes/oslc-cth-go/sample-reports-strictdoc/report.ttl`).
- **Issues caught by `oslc-cth-go`:**
  1. `catalog-has-title` (`SHOULD` FAILED): `/oslc/catalog` has `0` `dcterms:title` (and `0` `dcterms:description`).
  2. `shape-discoverable` (`SHOULD` FAILED) / `shape-properties-valid` (`CANTTELL`): QueryCapability points `oslc:resourceShape` to `http://open-services.net/ns/rm/shapes/3.0#RequirementShape`, which redirects to `https://open-services.net/ns/rm/shapes/3.0` and returns **HTTP 404 Not Found**.

### 6.3 Legacy `lyo.testsuite` (RM v2) Results
- **Config:** `baseUri=https://oslc-strictdoc-worker.andrew-c45.workers.dev/oslc/catalog`, `testVersions=http://open-services.net/ns/rm#`, `supportQuery=true`, `queryEqualityProperty=dcterms:identifier`, `queryEqualityValue=ECSS-M-ST-10_0010005`, `queryComparisonValue=ECSS-M-ST-10_0010050`.
- **Result:** **48 tests run, 26 passed, 4 failures, 0 errors, 18 skipped** (`2.409 s` test execution; `16.7 s` total with Maven).
- **Issues caught by legacy suite + HTTP inspection:**
  1. `validCompoundQueryContainsExpectedResource` FAILED: compound `oslc.where` (`and`) query returned `oslc:totalCount` = 0 (simple equality and `<` comparison queries passed).
  2. `getValidResourceUsingCOMPACT` FAILED: `Accept: application/x-oslc-compact+xml` returned `application/rdf+xml` instead of OSLC Compact XML.
  3. `getValidResourceUsingXml` FAILED: `Accept: application/xml` returned `application/rdf+xml`.
  4. `getResourceUsingInvalidContentType` FAILED: `Accept: invalid/content-type` returned `200 OK` (`application/rdf+xml`) instead of `406 Not Acceptable`.
  5. **Invalid `rdf:XMLLiteral` lexical values (25+ Jena RIOT warnings):** e.g., `dcterms:title "Clause A.2.1<8>a"^^rdf:XMLLiteral` — unescaped `<8>` is invalid XML inside `rdf:XMLLiteral` (should be XML-escaped or emitted as plain `xsd:string`).
  6. **Minor spec notes:** `oslc:totalCount "1"` is emitted as a plain string rather than `xsd:integer`, and `OSLC-Core-Version` response header is omitted.

### 6.4 Source Code Match Verification (`berezovskyi/rust-rdf` @ `172fe08`)
- **Result:** **YES — exact match.**
- `wrangler.jsonc` explicitly configures `"name": "oslc-strictdoc-worker"`, `"PUBLIC_BASE_URL": "https://oslc-strictdoc-worker.andrew-c45.workers.dev"`, and `"assets.directory"` pointing to `strictdoc-ecss-earm/build/software_subgraph/html` (the worker loads `/index.lz4` from `ASSETS` first in `src/lib.rs:1045`, before falling back to `STRICTDOC_JSON_URL`).
- Every live behavior matches `src/lib.rs` at commit `172fe08`:
  - `/.well-known/oslc/rootservices.xml` returns the exact XML template from `src/lib.rs:499-517`.
  - `/oslc/catalog` omits `dcterms:title` (`src/lib.rs:533-536`).
  - `/oslc/service_provider/{id}` hardcodes `http://open-services.net/ns/rm/shapes/3.0#RequirementShape` (`src/lib.rs:563`).
  - `negotiate_format` (`src/lib.rs:360-370`) defaults unknown `Accept` headers to `text/turtle` instead of returning `406`, and Compact UI Preview is served via `&compact` (`src/lib.rs:912-980`) rather than `Accept: application/x-oslc-compact+xml`.

### 6.5 Skill Created & Issue Filed
- **Workspace skill:** `.agents/skills/oslc-endpoint-audit/SKILL.md` (with `assets/bug-report-template.md` and `assets/suiteconfig.template.properties`), incorporating local OSLC spec clause lookup (`C:\src\oslc\misc\oslc-specs\specs`) with verified inline OASIS HTML anchors and `Test Run Metadata` at the end.
- **Filed issue (private repo):** https://github.com/berezovskyi/rust-rdf/issues/2 (includes embedded EARL 1.0 `report.ttl`).

---

## 7. Live Test Against `berezovskyi/golang-rdf` (`66ce12b`, local clone at `C:\src\oslc\golang\rdf-turtle-tools`)

- **Server setup:** Built from `C:\src\oslc\golang\rdf-turtle-tools` (`goRDFlib v0.1.11`) and ran locally on `http://localhost:8810` against bundled `hellow-requirements/output/json/index.json` (stopped after testing).
- **`oslc-cth-go` (1.00 s):** `15 MUST passed, 2 SHOULD passed, 2 SHOULD failed, 1 MUST cantTell, 6 inapplicable` — EARL saved to `prototypes/oslc-cth-go/sample-reports-golang-rdf/report.ttl`.
- **Legacy `lyo.testsuite` (RM v2):** `29 run, 20 passed, 0 failed, 7 errors, 2 skipped` — all 7 errors caused by malformed RDF/XML (`<http://open-services.net/ns/rm#decomposes .../>` invalid XML QName because `oslc_rm` prefix wasn't bound on the graph).
- **Key P1 findings:** Malformed RDF/XML QName (`CORE-8`), missing `rdfs:member` container triples & silently ignored `oslc.where` (`QUERY-13`, `QUERY-64`), missing `OSLC-Core-Version` header (`CORE-44`), broken 404 `oslc:resourceShape` URI (`QUERY-1`, `QUERY-2`, `CORE-62`), content negotiation gaps (`CORE-10`, `RP-7`, `RP-8`, `RP-12`), and unknown `/oslc/*` routes returning `Parameter 'a' (requirement UID) is required.` instead of `404`.
- **Filed issue (private repo):** https://github.com/berezovskyi/golang-rdf/issues/2 (verified triple-backtick EARL `report.ttl` fences before filing).

---

## 8. Batch Audit of 4 Public Eclipse Lyo / OSLC Servers

All 4 repositories are **PUBLIC** (`isPrivate: false`), so per the updated skill policy, draft reports + EARL `report.ttl` were generated without auto-filing GitHub issues.

| Server (Visibility) | Branch @ Commit | `oslc-cth-go` Result | Key Findings |
|---|---|---|---|
| `OSLC/adaptor-bugzilla-eclipse-archive` (PUBLIC) | `main` @ `6961ba9` | 18 passed, 1 SHOULD failed, 1 MUST cantTell, 6 inapplicable (0.62s) + Legacy Java: 29 run, 19 passed, 1 failed, 7 errors | **P1:** Malformed XML in `/services/resourceShapes/bugzillaChangeRequest` (`<span>` closed by `</description>`), malformed RDF/XML (`<?xml` / unescaped XML) in Bugzilla QueryCapability responses (7 Jena RIOT errors), `oslc:domain` uses `bugzilla.org` instead of `oslc_cm`. |
| `OSLC/promcode-lyo-server` (PUBLIC) | `main` @ `lyo-7.0.0.Beta3-16-g007a35d` | **20 passed, 0 failed**, 6 inapplicable (0.87s) | **Clean pass** (all 16 MUST + 4 SHOULD passed, including `text/turtle` and ResourceShape). Only optional MAY: no QueryCapability, no TRS. |
| `eclipse-lyo/lyo.adapter-simulink` (PUBLIC) | `codex/variant-manager-support` @ `f77fc9d-dirty` | 20 passed (17 MUST, 3 SHOULD), 1 SHOULD failed, 5 inapplicable (0.40s) | **P2:** No `text/turtle` support (`CORE-7`). All 17 MUST checks (7 services, 3 CreationFactories, 9 QueryCapabilities, ResourceShape) passed. |
| `eclipse-lyo/lyo.adapter-magicdraw` (PUBLIC) | `main` @ `dc13174` | 18 passed (16 MUST, 2 SHOULD), 2 SHOULD failed, 1 MUST cantTell, 5 inapplicable (0.90s) | **P1:** `GET /services/resourceShapes/referenceProperty` returns **`HTTP 500 Server Error`** (`CORE-62`, `QUERY-1`). **P2:** No `text/turtle` support (`CORE-7`). |

### 8.1 Filed GitHub Issues (User-Approved Public Repos)
- `OSLC/adaptor-bugzilla-eclipse-archive`: https://github.com/OSLC/adaptor-bugzilla-eclipse-archive/issues/57
- `OSLC/promcode-lyo-server`: https://github.com/OSLC/promcode-lyo-server/issues/41
- `eclipse-lyo/lyo.adapter-simulink`: https://github.com/eclipse-lyo/lyo.adapter-simulink/issues/5
- `eclipse-lyo/lyo.adapter-magicdraw`: https://github.com/eclipse-lyo/lyo.adapter-magicdraw/issues/3
