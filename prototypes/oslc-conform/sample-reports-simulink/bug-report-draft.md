# OSLC Conformance Audit: `oslc-adapter-simulink`

## Results Summary by Category

### Go CLI (`oslc-cth-go`) — 0.40 s
| Category | Passed | Failed | CantTell | Inapplicable |
|---|---:|---:|---:|---:|
| `catalog` | 9 | 1 | 0 | 0 |
| `service-provider` | 9 | 0 | 0 | 0 |
| `shape` | 2 | 0 | 0 | 0 |
| `trs` | 0 | 0 | 0 | 5 |
| **Total** | **20** | **1** | **0** | **5** |

---

## Prioritized Findings

- **P1 — MUST Failures & Incorrectly Implemented SHOULD/MAY Features:** None (17/17 MUST passed; all 7 services, 3 CreationFactories, 9 QueryCapabilities, and `/services/resourceShapes/variantConstraint` passed).

### P2 — Missing SHOULD Features

1. **No `text/turtle` RDF serialization support** — Clause: [`CORE-7`](https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/oslc-core.html#cc-oslc-services-should-provide-and-accept-rdf-documents-in-turtle-format-identified-by-the-mime-type-text-turtle-and-in-json-ld-format-identified-by-the-mime-type-application-ld-json-representations-for-each-oslc-resource-for-compatibility-with-ldp-1.0.x) (`SHOULD`; `catalog-turtle-support` FAILED)
   - **Observed:** `GET /services/catalog/singleton` with `Accept: text/turtle` fails (server currently serves RDF/XML and JSON only).
   - **Expected:** OSLC Services SHOULD provide and accept `text/turtle` (and `application/ld+json`) representations for LDP 1.0 / OSLC Core 3.0 compatibility.
   - **Repro:**
     ```bash
     curl -i -H "Accept: text/turtle" "http://localhost:8080/services/catalog/singleton"
     ```

### P3 — Missing MAY Features

1. No Tracked Resource Set (TRS) endpoint (`trs-*`: INAPPLICABLE) — Clause: [`CORE-56`](https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/oslc-core.html#cc-oslc-servers-may-implement-any-of-the-capabilities-described-in-this-specification-and-if-a-capability-is-supported-all-of-the-mandatory-requirements-specified-in-the-normative-sections-of-the-multi-part-specification-elaborating-the-capability-must-be-implemented.x) (`MAY`).

---

## EARL 1.0 Conformance Report

- Generated file: `prototypes/oslc-cth-go/sample-reports-simulink/report.ttl`

---

## Test Run Metadata

| Field | Value |
|---|---|
| **Target Endpoint** | `http://localhost:8080/services/catalog/singleton` |
| **Target Codebase / Commit** | `eclipse-lyo/lyo.adapter-simulink` (`codex/variant-manager-support` @ `f77fc9d-dirty`, PUBLIC) |
| **Timestamp (UTC)** | `2026-12-20T19:59:55Z` |
| **Test Suite(s)** | `oslc-cth-go` (Go) |
| **Test Suite Version** | `lyo-7.0.0.Beta3-19-gd648036` |
| **Test Environment** | Windows 11 amd64, Go `1.27.5`, OpenJDK Temurin `25.0.5.1`, Maven `3.10.3`, Jetty `12.0.16` (standalone fixture) |
| **Authentication** | None (read-only GETs) |
