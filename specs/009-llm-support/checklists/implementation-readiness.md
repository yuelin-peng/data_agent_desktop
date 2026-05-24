# Implementation Readiness Checklist: LLM Support

**Purpose**: Comprehensive validation of current spec coverage + concrete guidance for spec updates needed to unblock implementation.  
**Created**: 2026-05-23  
**Feature**: [specs/009-llm-support/spec.md](specs/009-llm-support/spec.md)  
**Audience**: Spec author / Reviewer  
**Depth**: Comprehensive (all domains)  
**Companion**: See [pre-implementation.md](pre-implementation.md) for full 40-item breakdown

---

## How to Use This Checklist

For each item:
1. **Review the current spec** — Check if the requirement is already documented
2. **If SATISFIED**: Mark `[x]` and note the spec section
3. **If GAP**: Mark `[ ]` and add the specified requirement to `spec.md`
4. **Goal**: All items checked before `/speckit.implement`

---

## Security & Privacy (Critical Priority)

- [x] CHK041 - **Encryption Specification**  
  Current: "secure input mechanism" and "stored securely" (vague)  
  **Add to spec §FR-006**: Specify AES-256-GCM encryption, key derived from service name, file permissions 0600  
  Reference: [pre-implementation.md CHK001](pre-implementation.md)

- [x] CHK042 - **Threat Model Documentation**  
  Current: Not addressed  
  **Add to spec §Assumptions**: API keys protected against memory dumps, swap files, clipboard exposure via OS-level protections  
  Reference: [pre-implementation.md CHK002](pre-implementation.md)

- [x] CHK043 - **API Key Transmission Prevention**  
  Current: "API Key entity stored securely"  
  **Add to spec §FR-006**: API keys MUST never be transmitted to frontend, logged, or included in error messages  
  Reference: [pre-implementation.md CHK003](pre-implementation.md)

- [x] CHK044 - **Invalid Key Handling**  
  Current: "clear error message" (vague)  
  **Add to spec §FR-012**: On auth failure, system MUST quarantine the key (mark config as "needs attention"), NOT delete automatically  
  Reference: [pre-implementation.md CHK004](pre-implementation.md)

- [x] CHK045 - **Secure Deletion**  
  Current: "allow users to remove" (FR-011)  
  **Add to spec §FR-011**: On deletion, API key files MUST be securely wiped (overwrite before unlink)  
  Reference: [pre-implementation.md CHK008](pre-implementation.md)

---

## UX & Usability (High Priority)

- [x] CHK046 - **Loading States**  
  Current: Not addressed  
  **Add to spec §FR-008**: Model dropdown MUST show loading indicator during model list fetch; API key validation MUST show progress indicator  
  Reference: [pre-implementation.md CHK012](pre-implementation.md)

- [x] CHK047 - **Accessibility Requirements**  
  Current: Not addressed  
  **Add to spec §FR-008**: Dropdown MUST support keyboard navigation (arrow keys, Enter, Escape); MUST be compatible with screen readers via ARIA labels  
  Reference: [pre-implementation.md CHK016](pre-implementation.md)

- [x] CHK048 - **"Clearly Visible" Quantification**  
  Current: "accessible and clearly visible" (vague)  
  **Add to spec §FR-008**: Dropdown positioned in chat page header, visible without scrolling, minimum 200px width  
  Reference: [pre-implementation.md CHK010](pre-implementation.md)

- [x] CHK049 - **Error Message Content**  
  Current: "user-friendly error messages" (vague)  
  **Add to spec §FR-012**: Error messages MUST include: (1) what failed, (2) why it failed, (3) actionable next step  
  Reference: [pre-implementation.md CHK011](pre-implementation.md)

- [x] CHK050 - **Offline Behavior for Remote Models**  
  Current: Assumption says "users have internet connectivity"  
  **Add to spec §Edge Cases**: When remote model selected and offline, system MUST show "No internet connectivity" warning and suggest local models  
  Reference: [pre-implementation.md CHK018](pre-implementation.md)

---

## Integration & Architecture (High Priority)

- [x] CHK051 - **API Format Version Compatibility**  
  Current: "OpenAI-compatible API format" (vague)  
  **Add to spec §FR-013**: Support OpenAI Chat Completions API v1 (/chat/completions endpoint, messages array format)  
  Reference: [pre-implementation.md CHK019](pre-implementation.md)

- [x] CHK052 - **Local Model Detection Frequency**  
  Current: "detect available local models automatically" (vague)  
  **Add to spec §FR-001**: Detection runs on app startup and every 60 seconds while app is open; results cached for 30 seconds  
  Reference: [pre-implementation.md CHK021](pre-implementation.md)

- [x] CHK053 - **Context Window Behavior**  
  Current: "warn the user" (vague)  
  **Add to spec §Edge Cases**: When switching to smaller context window, system MUST calculate token count and display modal with: (a) warning text, (b) "Proceed anyway" button, (c) "Start new chat" button  
  Reference: [pre-implementation.md CHK023](pre-implementation.md)

- [x] CHK054 - **Data Migration for Existing Conversations**  
  Current: Not addressed  
  **Add to spec §FR-015**: Existing conversations without ModelConfigID MUST default to a "legacy" or "default" model identifier  
  Reference: [pre-implementation.md CHK024](pre-implementation.md)

- [x] CHK055 - **Retry and Timeout Quantification**  
  Current: "gracefully handle" (vague)  
  **Add to spec §Performance Goals**: Endpoint validation timeout: 10 seconds; Chat request timeout: 60 seconds; Retry policy: 3 attempts with exponential backoff (1s, 2s, 4s)  
  Reference: [pre-implementation.md CHK027](pre-implementation.md)

---

## Acceptance Criteria & Measurability (Medium Priority)

- [x] CHK056 - **SC-004 Measurement Method**  
  Current: "95% of users successfully identify" (vague)  
  **Add to spec §SC-004**: Measured via 5-user usability test; success = user correctly states classification within 10 seconds of first dropdown interaction  
  Reference: [pre-implementation.md CHK031](pre-implementation.md)

- [x] CHK057 - **Edge Case Acceptance Criteria**  
  Current: Edge cases describe expected behavior but lack testable criteria  
  **Add to spec §Edge Cases**: For each edge case, add measurable outcome (e.g., "validation error displayed within 2 seconds", "user notified within 5 seconds")  
  Reference: [pre-implementation.md CHK032](pre-implementation.md)

---

## Scenario Coverage (Medium Priority)

- [x] CHK058 - **Alternate Flow: Cancelled API Key Entry**  
  Current: Not addressed  
  **Add to spec §User Story 2**: If user cancels API key entry, configuration saved as draft with "incomplete" status; user prompted on next selection  
  Reference: [pre-implementation.md CHK037](pre-implementation.md)

- [x] CHK059 - **Recovery Flow: Network Loss During Setup**  
  Current: Not addressed  
  **Add to spec §Edge Cases**: If network lost during validation, system MUST retry once on reconnect; if still failing, mark as "validation pending"  
  Reference: [pre-implementation.md CHK038](pre-implementation.md)

- [x] CHK060 - **Low-Bandwidth Performance**  
  Current: "Model list loading <100ms" (assumes good connection)  
  **Add to spec §Performance Goals**: On connections <1Mbps, model list MUST load within 2 seconds; dropdown MUST show skeleton loader during fetch  
  Reference: [pre-implementation.md CHK039](pre-implementation.md)

---

## Spec Update Summary

To unblock implementation, add the following sections to `specs/009-llm-support/spec.md`:

### Additions to §FR-006 (Secure API Key Storage)
- AES-256-GCM encryption with key derivation
- Keys never transmitted to frontend or logged
- Secure deletion via file overwrite

### Additions to §FR-008 (Model Dropdown)
- Positioning and sizing requirements (header, 200px min width)
- Keyboard navigation and screen reader support
- Loading state indicators

### Additions to §FR-012 (Error Handling)
- Error message template: what/why/next-step
- Quarantine (not delete) invalid keys

### Additions to §FR-013 (Protocol)
- OpenAI Chat Completions v1 specific endpoint format

### Additions to §FR-001 (Local Detection)
- Detection frequency: startup + 60s polling, 30s cache

### Additions to Performance Goals
- Timeout values: validation 10s, chat 60s
- Retry policy: 3 attempts, exponential backoff
- Low-bandwidth targets

### Additions to Edge Cases
- Offline behavior for remote models
- Context window switch modal specification
- Network loss during setup recovery
- Cancelled API key entry handling
- Data migration for existing conversations

### Additions to Success Criteria
- SC-004 measurement methodology (5-user test)
- Edge case measurable outcomes

---

## Completion Tracker

| Domain | Items | Critical for Implementation |
|--------|-------|----------------------------|
| Security & Privacy | 5 | ✅ Yes - blocks API key handling |
| UX & Usability | 5 | ✅ Yes - blocks dropdown implementation |
| Integration & Architecture | 5 | ✅ Yes - blocks client/protocol implementation |
| Acceptance Criteria | 2 | ⚠️ Medium - blocks testing |
| Scenario Coverage | 3 | ⚠️ Medium - improves robustness |
| **Total** | **20** | |

**Target**: All 20 items checked before `/speckit.implement`
