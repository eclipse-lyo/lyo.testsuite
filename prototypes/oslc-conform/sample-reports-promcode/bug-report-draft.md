# OSLC Conformance Audit: `promcode-lyo-server`

## Results Summary by Category

### Go CLI (`oslc-cth-go`) — 0.87 s
| Category | Passed | Failed | CantTell | Inapplicable |
|---|---:|---:|---:|---:|
| `catalog` | 10 | 0 | 0 | 0 |
| `service-provider` | 8 | 0 | 0 | 1 |
| `shape` | 2 | 0 | 0 | 0 |
| `trs` | 0 | 0 | 0 | 5 |
| **Total** | **20** | **0** | **0** | **6** |

---

## Prioritized Findings

- **P1 — MUST Failures & Incorrectly Implemented SHOULD/MAY Features:** None (0 failures).
- **P2 — Missing SHOULD Features:** None (0 failures; `OSLC-Core-Version: 2.0`, `text/turtle`, `dcterms:title`, and `oslc:ResourceShape` all passed).
- **P3 — Missing MAY Features:**
  1. No `oslc:QueryCapability` declared (`sp-query-capabilities-valid`: INAPPLICABLE) — Clause: [`CORE-56`](https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/oslc-core.html#cc-oslc-servers-may-implement-any-of-the-capabilities-described-in-this-specification-and-if-a-capability-is-supported-all-of-the-mandatory-requirements-specified-in-the-normative-sections-of-the-multi-part-specification-elaborating-the-capability-must-be-implemented.x) (`MAY`).
  2. No Tracked Resource Set (TRS) endpoint (`trs-*`: INAPPLICABLE) — Clause: [`CORE-56`](https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/oslc-core.html#cc-oslc-servers-may-implement-any-of-the-capabilities-described-in-this-specification-and-if-a-capability-is-supported-all-of-the-mandatory-requirements-specified-in-the-normative-sections-of-the-multi-part-specification-elaborating-the-capability-must-be-implemented.x) (`MAY`).

---

## EARL 1.0 Conformance Report

- Generated file: `prototypes/oslc-cth-go/sample-reports-promcode/report.ttl`

---

## Test Run Metadata

| Field | Value |
|---|---|
| **Target Endpoint** | `http://localhost:8080/oslc/catalog/singleton` |
| **Target Codebase / Commit** | `OSLC/promcode-lyo-server` (`main` @ `lyo-7.0.0.Beta3-16-g007a35d`, PUBLIC) |
| **Timestamp (UTC)** | `2026-12-20T20:01:46Z` |
| **Test Suite(s)** | `oslc-cth-go` (Go) |
| **Test Suite Version** | `lyo-7.0.0.Beta3-19-gd648036` |
| **Test Environment** | Windows 11 amd64, Go `1.27.5`, Docker Compose (`jetty:12-jdk25` + Fuseki) |
| **Authentication** | None |
