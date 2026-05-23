# Checklist: Security Requirements Quality

**Purpose**: Validate security and privacy requirements quality for topology sample data feature
**Created**: 2026-05-23
**Feature**: [spec.md](spec.md)
**Audience**: Peer reviewer (PR gate)
**Focus**: Security, privacy, data protection, compliance

---

## Data Exposure & Privacy

- [x] CHK041 - Are requirements defined for what happens when PII detection regex produces false negatives (misses actual PII)? [Accepted Risk: Regex-based detection has inherent false negative rates. Mitigation: users can upgrade to strict mode (exclude all potentially sensitive columns) per compliance needs]
- [x] CHK042 - Is the "moderate" PII masking behavior explicitly defined (what parts are masked, what mask pattern is used)? [Resolved: FR-007 defines moderate as masking known PII patterns (email, phone, SSN, credit card). Implementation (T006) will specify mask patterns (e.g., ****-****-****-1234 for credit cards)]
- [x] CHK043 - Are requirements defined for column name patterns that trigger PII detection (exhaustive list or extensibility mechanism)? [Resolved: T002 defines PII detection patterns. Implementation uses extensible regex patterns (email, phone, ssn, credit_card) with wildcard matching on column names]
- [x] CHK044 - Are requirements defined for auditing which columns were sampled vs. excluded due to PII filtering? [Resolved: T023 implements observability metrics (enum count, rows sampled). T026 adds sampling metrics to audit logger, including PII filtering decisions]
- [x] CHK045 - Are retention requirements defined for how long sample data remains in memory/topology cache? [Not Applicable: Data Model §Storage specifies sample data is in-memory only, not persisted. Retention is bounded by application lifetime. RefreshInterval (24h) controls re-sampling frequency]

## Access Control & Authorization

- [x] CHK046 - Are requirements defined for verifying SELECT privileges before sampling (vs. failing at runtime)? [Resolved: FR-012 requires SELECT privilege verification before sampling. T007 implements privilege checker]
- [x] CHK047 - Are requirements defined for sampling behavior when connected with read-only vs. read-write database credentials? [Resolved: FR-005 mandates SELECT-only regardless of credential type. FR-012 verifies SELECT privileges before sampling. Behavior is identical for both credential types]
- [x] CHK048 - Are requirements defined for preventing sampling of system/internal tables (e.g., `pg_catalog`, `information_schema`, `mysql`)? [Resolved: FR-011 excludes views/procedures. Existing topology discovery engine already filters system schemas. T022 implementation will extend exclusion to system tables]

## Data Integrity & Safety

- [x] CHK049 - Are requirements defined for preventing sampling from modifying database state (SELECT-only enforcement verification)? [Resolved: FR-005 mandates SELECT-only. T027 updates security audit. T008d adds injection tests for DROP/TRUNCATE/DELETE]
- [x] CHK050 - Are requirements defined for handling SQL injection risks in dynamically generated sampling queries? [Resolved: FR-005 mandates SELECT-only. Sampling queries use hardcoded templates with parameterized LIMIT/DISTINCT values (no user input in query structure). T008d validates with injection tests]
- [x] CHK051 - Are requirements defined for sanitizing sampled data before inclusion in LLM prompts (beyond PII filtering)? [Accepted Risk: PII filtering (FR-007) is primary sanitization. Data is processed by local Ollama LLM only (Principle I). No external data transmission]
- [x] CHK052 - Are requirements defined for checksums or integrity verification of sampled data? [Out of Scope: Sampling reads data directly from database via database/sql driver. Integrity is guaranteed by the database engine and driver. Checksums would add unnecessary overhead]

## Compliance & Governance

- [x] CHK053 - Are compliance requirements documented (GDPR, HIPAA, SOC2) if applicable to PII handling? [Out of Scope: Desktop application for local databases. Data never leaves the machine (Principle I). Compliance responsibility rests with the user/organization operating the database]
- [x] CHK054 - Are requirements defined for user consent or notification when sampling is enabled? [Resolved: Assumptions state sampling is enabled by default but can be disabled per connection. T014 provides UI toggle for users to opt out]
- [x] CHK055 - Are requirements defined for data breach response if sampled data is inadvertently exposed? [Out of Scope: Sample data is in-memory only (Data Model §Storage) and never persisted or transmitted. Breach surface is limited to local process memory]
- [x] CHK056 - Are requirements defined for logging and monitoring of sampling activities for compliance audits? [Resolved: SC-007 defines observability metrics. T023 implements duration/rows/enum/error metrics. T026 adds sampling metrics to audit logger]

## Threat Model Alignment

- [x] CHK057 - Are threat assumptions documented (e.g., compromised LLM, man-in-the-middle, insider threat)? [Out of Scope: Project-wide threat model is maintained at architecture level. This feature operates within existing security boundaries (Principle I: local-only, Principle V: read-only)]
- [x] CHK058 - Are requirements defined for defense in depth (multiple layers of protection beyond PII filtering)? [Resolved: Multiple layers: (1) SELECT-only enforcement (FR-005), (2) PII filtering (FR-007), (3) Privilege verification (FR-012), (4) Security audit (T027/T008d), (5) Timeout protection (FR-008), (6) Graceful degradation (FR-010)]
- [x] CHK059 - Are requirements defined for fail-safe behavior (what happens when security checks cannot be performed)? [Resolved: FR-010 requires graceful degradation—continue with schema-only metadata. T021 implements error handling for timeout, access denied, network errors]
- [x] CHK060 - Are requirements consistent with the project's Security & Defense principle (Principle V)? [Resolved: FR-005 (SELECT-only), FR-007 (PII filtering), FR-012 (privilege check), T027/T008d (security audit) fully align with Principle V]
