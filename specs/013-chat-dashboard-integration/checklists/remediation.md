# Remediation Tracker: Critical & High Issues

**Purpose**: Track resolution of the 3 critical and 4 high issues that blocked implementation  
**Created**: 2026-05-25  
**Source**: `/speckit.analyze` findings  
**Focus**: Only critical and high severity issues — medium/low items deferred  

## Critical Issues (Constitution Violations)

### C1 — Dual-Core Isolation Violation

**Status**: ✅ **RESOLVED in tasks.md**

**Issue**: T068 placed audit logging in `internal/app/dashboard.go` (binding layer), violating Constitution Principle III.

**Resolution**: T068 moved to `internal/service/dashboard/service.go`; T071 added for binding delegation.

**Verification**:
- [x] Audit logging task relocated to service layer
- [x] Binding delegation task added

---

### C2 — Missing Integration Tests

**Status**: ✅ **RESOLVED in tasks.md**

**Issue**: Zero integration test tasks despite Constitution Principle IV mandating testcontainers-go.

**Resolution**: Added Phase 2b with T072–T076 covering all 5 user stories.

**Verification**:
- [x] Session management integration test defined (T072)
- [x] Dashboard pinning integration test defined (T073)
- [x] Draft persistence integration test defined (T074)
- [x] Message copy integration test defined (T075)
- [x] LLM extraction integration test defined (T076)

---

### C3 — Missing Security Injection Tests

**Status**: ✅ **RESOLVED in tasks.md**

**Issue**: No security injection test tasks despite Constitution Principle V requiring them.

**Resolution**: Added T077–T079 in Phase 8 security section.

**Verification**:
- [x] Chart SQL refresh injection test defined (T077)
- [x] Pin SQL validation injection test defined (T078)
- [x] SQL Auditor interception test defined (T079)

---

## High Issues (Spec Quality Gaps)

### H1 — Edge Case Wording Inconsistency

**Status**: ✅ **RESOLVED in spec.md**

**Issue**: Edge case says dashboard deletion is "irreversible" but FR-008 specifies soft-delete.

**Resolution**: Edited `spec.md` line 135 to align with FR-008 soft-delete semantics.

**Acceptance**:
- [x] Edge case wording changed from "irreversible" to "hides the dashboard and charts"

---

### H2 — Missing Chart Type Switching Task

**Status**: ✅ **RESOLVED in tasks.md**

**Issue**: FR-006 requires chart type switching after pinning, but no task covered this.

**Resolution**: Added T080 (ChartConfigPanel UI) and T081 (binding implementation).

**Verification**:
- [x] Chart type switcher UI task defined (T080)
- [x] Chart type switching binding task defined (T081)

---

### H3 — "Subtle Discriminator" Undefined

**Status**: ⏳ **PENDING spec update**

**Issue**: User Story 1 and FR-016 reference a "subtle discriminator" for duplicate names with no format specified.

**Required Action**: Add specification in `spec.md` defining the discriminator format.

**Acceptance**:
- [ ] Spec defines discriminator format (e.g., sequential number, timestamp, or both)
- [ ] Format is consistent between session names (FR-001) and dashboard names (FR-016)

---

### H4 — "Compatible Charts" Undefined

**Status**: ⏳ **PENDING spec update**

**Issue**: FR-011 and SC-009 use "compatible charts" for global filtering without defining matching criteria.

**Required Action**: Add specification in `spec.md` defining how chart compatibility is determined.

**Acceptance**:
- [ ] Spec defines compatibility matching rule (field name, table alias, or column reference)
- [ ] Behavior for incompatible charts is specified (display unfiltered data)

---

## Summary

| Issue | Severity | Status | Location |
|-------|----------|--------|----------|
| C1 — Dual-Core Isolation | Critical | ✅ Resolved | tasks.md |
| C2 — Integration Tests | Critical | ✅ Resolved | tasks.md |
| C3 — Security Injection | Critical | ✅ Resolved | tasks.md |
| H1 — Edge Case Wording | High | ✅ Resolved | spec.md |
| H2 — Chart Type Switching | High | ✅ Resolved | tasks.md |
| H3 — Subtle Discriminator | High | ⏳ Pending | spec.md |
| H4 — Compatible Charts | High | ⏳ Pending | spec.md |

**Ready for implementation**: H1 resolved; H3 and H4 remain as MEDIUM-priority refinements that can be addressed during implementation or post-MVP.
