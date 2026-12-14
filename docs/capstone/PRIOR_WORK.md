# Qadam — Prior-Work Snapshot

## 1. Snapshot Information

- **Project:** Qadam
- **Team:** Bekasyl Zhaksylyk, Mereke Myrzakhan, Amantai Zere
- **Group:** SE-2418
- **Snapshot Date:** 14 December 2026 (confirm on the actual capture date)
- **Baseline Branch:** main
- **Baseline Commit:** 00d5a7ce3f23f5e5c39889f0016c07a69b910d62
- **Baseline Tag:** prob-period-1

The baseline represents the project state before the first Capstone changes. The commit hash and branch must be checked in the local repository before submission.

## 2. Existing Project Materials

| Material | Status at Kickoff | Purpose |
|---|---|---|
| First Pre-Defense Report (`docs/diploma/REPORT.md`) | Existing | Contains the project proposal, literature review, requirements, architecture, and evaluation plan. |
| Technical Specification (`docs/SPEC.md`) | Existing | Describes the system architecture, backend, frontend, database, and AI integration. |
| Project README (`README.md`) | Existing | Explains the project purpose, users, features, and workflow. |
| Demo Scenario (`docs/DEMO.md`) | Existing | Contains the planned demonstration scenario using a fictional business case. |
| Verification Record (`docs/diploma/VERIFICATION.md`) | Existing | Contains historical test results and limitations of previous checks. |

## 3. Existing Work Before Capstone

The team had completed the following preparation work:

- Defined the Qadam project idea and its target users.
- Prepared the first pre-defense report.
- Studied the problem of unclear business task descriptions.
- Prepared functional and technical requirements.
- Designed the system architecture.
- Documented the planned AI clarification workflow.
- Prepared a demonstration scenario.
- Recorded previous technical verification results.

The previous report states that user interviews and experiments were still planned. They should not be presented as completed research.

## 4. Existing Prototype Features

The previous project documentation describes the following functionality:

- Public task catalog.
- Business task creation.
- AI-assisted clarification.
- Editable task descriptions.
- Voice input and transcription.
- Task readiness score.
- Business and student user workflows.
- Team proposals and selection.
- Milestone submission.

These features are recorded as previously documented functionality. Their actual working status must be checked before claiming that they are fully operational.

## 5. Repository Baseline

The baseline reference is the `prob-period-1` version of the repository.

- Repository: https://github.com/bekasyl00/Qadam_Diplom
- Baseline tag: `prob-period-1`
- Baseline commit: `00d5a7ce3f23f5e5c39889f0016c07a69b910d62`

The following commands are used to verify the actual starting state:

```bash
git status --short --branch
git rev-parse HEAD
git rev-parse 'prob-period-1^{commit}'
```

If the current `main` branch does not match the baseline commit, record the actual starting commit and explain the difference.

## 6. Previous Technical Verification

The historical verification record dated 11 October 2026 reports:

- Frontend tests: 27 tests passed.
- Frontend production build: passed.
- Backend tests: passed using Go test cache.
- Go static analysis: passed.
- Fresh database integration testing: not completed.
- Live AI provider testing: not completed.
- Full browser workflow: not completed.

These are historical results, not new Capstone test results.

## 7. Initial Risks and Mitigation Plan

| Risk | Possible Impact | Mitigation |
|---|---|---|
| AI provider unavailable | AI questions may not be generated. | Demonstrate manual editing and confirmation. Mark AI testing as Blocked. |
| Invalid or missing API key | AI integration may fail. | Check environment variables and API credentials without exposing secrets. |
| Database problems | Drafts or confirmed briefs may not be saved. | Test draft saving, reopening, and publication. |
| Incorrect information from AI | Generated brief may contain unsupported details. | Allow manual editing and require human confirmation. |
| Time limitations | Some planned features may not be ready. | Focus on MVP-01 to MVP-04 only. |
| Team member unavailable | Work may be delayed. | Keep tasks, commits, and documentation accessible to all members. |

## 8. Conclusion

Qadam already had project documentation, technical requirements, architecture, and a previous prototype before the Capstone iteration.

The current iteration focuses on verifying and demonstrating the main business-to-student handoff.

This snapshot provides a clear starting point for measuring new work and avoiding confusion between previously completed work and new Capstone deliverables.

**Snapshot Owner:** Mereke Myrzakhan

**Project:** Qadam

**Group:** SE-2418
