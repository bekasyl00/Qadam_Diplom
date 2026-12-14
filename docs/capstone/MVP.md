# Qadam — Agreed MVP

## 1. MVP Overview

Qadam is a platform that helps small businesses turn simple ideas or problems into clear tasks for student teams.

The main user is a small business representative who wants to explain a business problem but may not know all the technical details.

For example, a small shop owner wants to improve stock management using AI but does not know what data is needed or what result should be expected.

The MVP focuses on one main process: creating a task, clarifying the information, confirming the task description, and publishing it for students.

## User Story

As a small business representative, I want to describe my business problem and clarify it with AI, so that I can publish a clear task for student teams.

The user needs this because a short request may not contain enough information about available data, expected results, and task requirements.

## 2. MVP Features

| ID | Feature | Priority | Definition of Done | Charter Objective | GitHub Ticket |
|---|---|---|---|---|---|
| MVP-01 | Create and reopen a text draft | Must Have | The business user can enter a short request, save it, close it, and reopen it with the original text. | Product Objective | Pending |
| MVP-02 | AI clarification questions | Must Have | When a live AI provider is available, the system generates relevant questions and allows the user to answer them. | Product Objective | Pending |
| MVP-03 | Review, edit, and confirm the brief | Must Have | The user can review the generated brief, manually edit at least one field, and confirm the corrected information. | Product Objective | Pending |
| MVP-04 | Publish and view the brief | Must Have | The business user can publish the confirmed brief, and a student user can find it in the catalog and see the same confirmed information. | Product Objective | Pending |

## 3. Demo Scenario

The MVP will be demonstrated using a fictional small business called Arman.

**Initial business request:**

"We have a small shop. We want AI to help us manage our stock better."

The expected workflow is:

1. The business representative enters the request.
2. The system saves the request as a draft.
3. AI asks questions about available data and expected results.
4. The business representative answers the questions.
5. The system suggests a structured task description.
6. The representative edits at least one field and confirms it.
7. The representative publishes the task.
8. A student user opens the published task from the catalog.

## 4. Out-of-Scope Features

The following features are postponed to future versions:

| Feature | Priority | Reason for Deferral |
|---|---|---|
| Voice input | Won't Have (v1) | Text input is enough to demonstrate the main workflow. |
| Separate AI chat | Won't Have (v1) | The main task builder already supports the required clarification process. |
| Team proposals | Won't Have (v1) | Proposals happen after the task is published. |
| Team selection | Won't Have (v1) | Selecting a team is a later collaboration stage. |
| Milestones | Won't Have (v1) | Milestones are related to project execution after team selection. |
| Production accounts and payments | Won't Have (v1) | They are not necessary for the synthetic demonstration. |

## 5. Acceptance Criteria

The MVP will be considered complete when:

- A business user can create and reopen a draft.
- AI generates relevant clarification questions when the live provider is available.
- The user can edit and confirm the generated brief.
- The published brief is visible to a student user.
- The confirmed information remains unchanged after publication and reloading.

## 6. MVP Verification Results

**Test date:** 15 December 2026  
**Demo business:** Arman  
**AI mode:** Fallback mode. The live AI provider was not connected during testing.

| Feature ID | Expected Result | Actual Result | Status |
|---|---|---|---|
| MVP-01 | The business user can save a draft and reopen it with the original text. | The draft was available in the Drafts section and could be opened again. | Pass |
| MVP-02 | AI generates clarification questions and accepts the user's answer. | The user entered a question, but the application displayed a message that the AI provider was not connected. A live AI test is still required. | Blocked |
| MVP-03 | The business user can edit a field and confirm the brief. | The Expected Result field was edited and the updated brief was confirmed. | Pass |
| MVP-04 | The business user publishes the task and a student can see the confirmed brief. | The task was published and opened using the Student role. The task description and edited expected result were visible. | Pass |

**MVP-02 Note:** The live AI functionality could not be verified because the API key was not configured and the application was running in fallback mode. This is a blocked test, not a failed feature. A live provider test is still needed.

## 7. Scope Agreement

This MVP is aligned with the Qadam Project Charter.

The team must approve the final feature list before implementation. Each MVP feature should have a corresponding GitHub task with acceptance criteria.

## 8. Team Agreement

- **MVP Owner:** Mereke Myrzakhan
- **Team Members:** Bekasyl Zhaksylyk, Mereke Myrzakhan, Amantai Zere
- **Agreement Date:** Pending team approval
- **Approval Evidence:** Pending GitHub PR or team confirmation link
