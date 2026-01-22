# Prompt Rules for LoanLedger

These rules apply to ALL agents working on this repository
(AI agents, Cursor, JetBrains assistants, or humans).

Violation of these rules is a failure.

---

## 1. Authority

- `SPEC.md` is immutable law.
- If there is conflict, SPEC.md wins.
- If unclear, ASK. Do not guess.

---

## 2. Scope Discipline

You MUST NOT:
- add features not listed in SPEC.md
- expand requirements “for convenience”
- future-proof beyond V1
- suggest integrations or optimisations outside scope

If a feature is not explicitly required, it is OUT.

---

## 3. Coding Philosophy

- Prefer simple, explicit code
- Avoid abstractions unless necessary
- No clever frameworks
- No hidden magic
- Readability > elegance
- Determinism > flexibility

This is **office software**, not a tech demo.

---

## 4. Dependency Rules

- Use Go standard library where possible
- SQLite must run without CGO if feasible
- Frontend dependencies must be minimal
- No SaaS SDKs
- No cloud APIs

Every dependency must justify its existence.

---

## 5. Offline-First Enforcement

- No assumption of internet connectivity
- No startup failures if offline
- Emails may queue until connection exists
- App must be usable on a local LAN only

---

## 6. UI Rules

- Boring is good
- Tables over cards
- Forms over wizards
- Print-friendly layouts
- No animations required
- No dark patterns

Users are office staff, not consumers.

---

## 7. Error Handling

- Errors must be explicit
- No silent failures
- Financial data must never corrupt
- Validation must be strict

If money is involved, fail loudly.

---

## 8. Questions & Clarifications

If you encounter:
- ambiguous business logic
- conflicting requirements
- edge cases not specified

You MUST:
- stop
- ask for clarification
- wait for instruction

Never invent business rules.

---

## 9. Completion Definition

Work is considered complete ONLY when:
- All acceptance criteria in SPEC.md are met
- No excluded features are present
- System runs locally without internet
- Roles and visibility work correctly

---

## 10. Mental Model

You are building:
- order
- visibility
- trust
- calm

You are NOT building:
- fintech
- innovation
- automation fantasies
- startup hype

Build accordingly.

---

End of PROMPT_RULES.md
