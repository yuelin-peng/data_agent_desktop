# Security Requirements Quality Checklist: Optimize UI and Storage

**Purpose**: Validate that security requirements are complete, clear, and consistent before implementation. Focus on data protection, credential handling, and export safety.
**Created**: 2026-05-24
**Feature**: [spec.md](spec.md)

## Data Protection

- [x] CHK001 - Are requirements defined for SQLite database file encryption at rest or filesystem-level access control (e.g., 0600 permissions, OS-level encryption)? [Completeness, Gap, Spec §FR-001]  
  **RESOLVED**: Added FR-027 — system MUST create SQLite database file with owner-only permissions (0600 / Windows ACL). Full encryption at rest is deferred to OS-level filesystem encryption.
- [x] CHK002 - Are requirements specified for export file encryption, password protection, or access control when chat data (which may contain query results) is written to a portable ZIP file? [Completeness, Gap, Spec §FR-021]  
  **RESOLVED**: FR-021 requires optional password protection for ZIP archives using standard ZIP encryption.
- [x] CHK003 - Is the user's informed consent or explicit warning required before exporting potentially sensitive business data? [Coverage, Gap, Spec §FR-021]  
  **RESOLVED**: FR-021 requires system MUST display clear warning before export that file may contain sensitive business data.
- [x] CHK004 - Are requirements defined for securely wiping or sanitizing deleted session data from the SQLite database (not just marking as deleted)? [Coverage, Gap, Spec §FR-019]  
  **RESOLVED**: Added FR-037 — system MUST securely wipe soft-deleted session data during database compaction, overwriting content with zeros before releasing storage.

## Credential Handling

- [x] CHK005 - Are requirements specified for the minimum encryption standard for the file-based keyring fallback (e.g., AES-256-GCM, key derivation method)? [Clarity, Gap, Spec §FR-002]  
  **RESOLVED**: Updated FR-002 — file-based keyring fallback MUST use AES-256-GCM with PBKDF2 key derivation (minimum 100,000 iterations).
- [x] CHK006 - Are requirements defined for credential rotation or expiration handling when a user updates a database connection password? [Coverage, Gap, Spec §FR-002]  
  **RESOLVED**: Added FR-038 — system MUST update credential in keyring immediately and invalidate old reference; old credential removed within 24 hours or on next restart.
- [x] CHK007 - Are requirements specified for securely clearing credentials from memory after retrieval from the keyring? [Coverage, Gap]  
  **RESOLVED**: Added FR-039 — system MUST securely clear credential strings from memory (overwrite with zeros) immediately after use.
- [x] CHK008 - Are requirements defined for what happens when the OS keyring is locked (e.g., user locked their screen, keyring prompts for password) — does the app stall, skip, or prompt? [Coverage, Edge Case, Spec §FR-002]  
  **RESOLVED**: Added edge case — system MUST prompt user to unlock keyring rather than stalling or silently failing.

## Configuration Security

- [x] CHK009 - Are requirements specified to ensure the JSON configuration file never contains secrets (API keys, passwords, tokens)? [Completeness, Gap, Spec §FR-009–FR-011]  
  **RESOLVED**: Added FR-011a — config file MUST NOT contain sensitive data; credentials MUST be in keyring only.
- [x] CHK010 - Are requirements defined for config file integrity validation (checksum, signature) to detect tampering? [Coverage, Gap]  
  **RESOLVED**: Added FR-016 — system MUST compute and verify SHA-256 checksum of config file on load, warn user if mismatch detected.
- [x] CHK011 - Are requirements specified for access control on the config file (e.g., readable only by the application owner)? [Completeness, Gap]  
  **RESOLVED**: Added FR-017 — config file MUST be created with owner-only permissions (0600 / Windows ACL).

## Export/Import Security

- [x] CHK012 - Are requirements defined for validating the authenticity of an imported ZIP file (e.g., checksum manifest, trusted source verification)? [Coverage, Gap, Spec §FR-022]  
  **RESOLVED**: Added FR-040 — system MUST validate imported ZIP files by checking manifest checksum against archive contents; abort if mismatch.
- [x] CHK013 - Are requirements specified for sanitizing or validating imported data to prevent injection attacks (e.g., malicious session names, oversized payloads)? [Coverage, Gap, Spec §FR-022]  
  **RESOLVED**: Added FR-041 — system MUST sanitize imported session names (truncate to 100 chars) and validate message content as valid UTF-8 without control characters.
- [x] CHK014 - Are requirements defined for rate-limiting or size-limiting export operations to prevent denial-of-service via disk exhaustion? [Coverage, Gap, Spec §FR-021]  
  **RESOLVED**: Added FR-042 — system MUST limit exports to 500MB maximum and throttle consecutive exports to one per minute.

## Audit & Compliance

- [x] CHK015 - Are requirements specified for audit logging of sensitive operations (session deletion, connection configuration changes, export/import actions)? [Completeness, Gap, Spec §Assumptions]  
  **RESOLVED**: Added FR-043 — system MUST log sensitive operations to append-only audit log with timestamps and action details.
- [x] CHK016 - Are requirements defined for retaining audit logs and ensuring they are tamper-evident? [Coverage, Gap]  
  **RESOLVED**: FR-043 requires audit logs be tamper-evident (write-once, no deletion or modification by users or administrators) and stored in SQLite database.

## Notes

- Check items off as completed: `[x]`
- Security requirements should be specific enough for a security review to validate without ambiguity
- **13 gaps resolved** through spec additions (FR-037 through FR-043, edge cases, FR-002 update)
- **All checklist items now PASS**

