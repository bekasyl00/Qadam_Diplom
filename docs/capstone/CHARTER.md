# Qadam Project Charter

**Course: Capstone Project · Assignment 1 · CLO1 and CLO3 · Group SE-2418**

**Project:** Qadam — AI-assisted business task formulation
**Team:** Bekasyl Zhaksylyk, Mereke Myrzakhan, and Amantai Zere
**Charter owner:** Bekasyl Zhaksylyk
**Status:** Ready for team review. Scope approval is pending.

## 1. Problem statement

A small business representative may begin with a request such as “We have a small shop. We want AI to help us manage our stock better.” At the point when the business wants to hand the task to a student team, the request may still omit the available data, expected deliverable, and conditions for acceptance. The student team needs these details before it can judge feasibility or estimate the work.

Qadam helps the representative turn that request into an editable task brief. AI asks clarifying questions and suggests content based on the information entered. The business representative confirms the facts and decides when to publish the brief. The Capstone iteration will demonstrate this handoff with the fictional Arman shop scenario. The prevalence of the problem and any improvement in formulation time or brief quality remain questions for the planned diploma evaluation.

## 2. Stakeholders

| Stakeholder | Role and interest | Engagement in this iteration |
| --- | --- | --- |
| Small business representative | Supplies the task context, corrects the brief, and owns the decision to publish. Needs a brief that accurately represents the request. | The team uses a synthetic business scenario for the interface walkthrough. |
| Student team | Reads the published brief and needs enough detail to judge whether the work is feasible. | The team switches to a student demo profile and verifies the public brief in the catalog. |
| Qadam team | Prepares the Charter, agrees on the MVP, records the starting state, and sets up the workspace. | Each member owns a deliverable and reviews a teammate's work. |
| Project supervisor (Altynbek Seitenov) | Advises on the diploma project and its evaluation. | Reviews the evaluation approach during supervision. |
| Capstone instructor | Assesses the Assignment 1 deliverables, demo, and team defense. | Reviews the submitted package and asks the team to explain its decisions. |

## 3. Objectives

- **Product objective:** Demonstrate the handoff from a short business request to a human-confirmed brief that a student team can open from the catalog.
- **CLO1 objective:** Agree on the MVP, define an observable result for every Must Have, and record the rationale for deferring later-stage features.
- **CLO3 objective:** Preserve the starting repository revision and materials, assign owners and reviewers, and link each team task to its work on GitHub.

## 4. Scope

| ID | Proposed Must Have | Observable behavior |
| --- | --- | --- |
| MVP-01 | Create and reopen a text draft | A business representative can save a short request and reopen the draft with the original request available. |
| MVP-02 | AI clarification questions | With a configured live provider, the brief builder displays a question relevant to the request and accepts the representative's answer. |
| MVP-03 | Review, edit, and confirm the brief | The business representative reviews the AI-generated brief, manually corrects at least one field, and confirms the corrected value. |
| MVP-04 | Publish and view the brief | The business representative publishes the brief. A student team can find it in the catalog and see the same confirmed value. |

The proposed iteration ends when the student opens the published brief. Voice input and the separate AI chat add interaction and provider checks outside the core handoff. Proposals, team selection, and milestones take place after that handoff. Production accounts, payments, and business-data processing are outside the demo scope. See the [Prior-Work Snapshot](PRIOR_WORK.md) for existing prototype features.

The demo uses synthetic input and local demonstration profiles. If the live provider is unavailable, the team can demonstrate the manual path and record the AI check as blocked. See the [MVP](MVP.md) for the acceptance criteria and Arman walkthrough.

## 5. Success criteria

| ID | Criterion | How to check |
| --- | --- | --- |
| SC-01 | The team agrees on the Charter and MVP scope, and the two documents describe the same Must Haves. | Team agreement recorded in the reviewed [Pull Request #14](https://github.com/bekasyl00/Qadam_Diplom/pull/14), with approval from the team members. The agreed MVP is linked from the submission index.|
| SC-02 | The four Must Haves pass their checks in the agreed demo setup. The student sees the corrected value after publication and after reloading the card. | Run the agreed demo flow with a live provider, then compare the published field with the value confirmed by the business. |
| SC-03 | A reviewer can identify the exact starting state and open the materials that existed at kickoff. | Prior-Work Snapshot with date, full commit hash, pinned links, artifact status, and initial risks. |
| SC-04 | All three members can access the workspace and have assigned tasks. At least one complete chain can be followed from a Charter/MVP criterion to a board ticket, reviewed PR, and commit. | Open the board and RACI, then follow the links from the selected ticket to its PR and commit. |
**Current MVP Verification Status (15 December 2026)**

The team tested the four Must Have features using the local demo environment. MVP-01, MVP-03, and MVP-04 passed the manual verification. MVP-02 is blocked because the live AI provider was not connected. The team used AI fallback mode during testing.

The [Assignment 1 index](README.md) lists the deliverables and their owners. The project context draws on the [first pre-defense report](../diploma/REPORT.md).
