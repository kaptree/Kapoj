# LeetCode-Style Online Workspace Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Reshape `/problems/:id/submit` into a LeetCode-style two-column workbench inside the existing single `SubmitView.vue` component without changing backend APIs.

**Architecture:** Keep one big Vue component. Desktop renders a left scrollable statement pane and a right pane split into editor + bottom testcase/result panel; only one vertical width divider and one horizontal height divider exist. Mobile switches between problem/code tabs.

**Tech Stack:** Vue 3 + TypeScript + PrimeVue 4 + CodeMirror 6 + Vitest.

**Spec:** `docs/superpowers/specs/2026-12-20-leetcode-style-workspace-design.md`

## Global Constraints

- Do not add child Vue component files for the workspace; all UI stays in `apps/web/src/views/SubmitView.vue`.
- Do not change backend APIs, drafts, CodeMirror integration, AI flows, or formal submission payloads.
- Left pane secondary tabs route to existing pages.
- Keep object problem answer form unchanged and existing frontend tests green.

## Review Focus

- Mobile view state must not mount duplicate editors or lose draft state while switching tabs.
- Running after editing custom stdin must switch the bottom-right panel to test results and keep stdout/stderr visible.
- Dragging splitters must clamp sizes and clean up window listeners on unmount.
- Fullscreen must still allow exiting with Escape and restore layout.
- Sample quick-fill must not overwrite stdin unexpectedly unless clicked.

## Tasks

### Task 1: Rework SubmitView layout states and split logic

**Files:** Modify `apps/web/src/views/SubmitView.vue`.

- [ ] Reintroduce `useMediaQuery`, `mobileTab` (`problem`/`code`), `leftWidthPercent`, `resultHeightPx`, `bottomTab` (`testcase`/`result`), pointer resize helpers, and fullscreen Escape handling.
- [ ] Replace the top-level three-Tab workspace with `.ide-topbar`, `.ide-layout` (left `.statement-pane`, vertical splitter, right `.editor-stack`), and `.test-panel` (`测试用例` / `测试结果`) with horizontal splitter.
- [ ] Keep statement markup, AI/editor markup, testcase stdin/result markup, settings/history/format/optimize dialogs inline in the same component.
- [ ] Add quick-fill buttons for public samples into stdin.

### Task 2: Update workspace tests

**Files:** Modify `apps/web/src/views/SubmitView.workspace.spec.ts`.

- [ ] Update custom run test to edit stdin and verify result panel switches to final output.
- [ ] Add test for left/right and editor/test splitters, bottom panel tabs, and sample fill.
- [ ] Add test for fullscreen and mobile problem/code tabs.
- [ ] Ensure run history and draft/settings tests still pass.

### Task 3: Verify and deploy frontend

- [ ] Run `vitest run` for `SubmitView.spec.ts` and `SubmitView.workspace.spec.ts`.
- [ ] Run `lint`, `vue-tsc`, `build`, and full frontend tests.
- [ ] Restart `kapoj-web` and verify `/problems/1/submit` returns 200.
