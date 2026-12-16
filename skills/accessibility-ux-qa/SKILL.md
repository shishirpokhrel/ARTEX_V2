---
name: accessibility-ux-qa
description: "Audit WCAG 2.2 AA accessibility and UX quality: semantic HTML, ARIA, keyboard, contrast, and states."
license: MIT
compatibility: ARTEX agents
---

# Accessibility (WCAG 2.2 AA) & UX Quality QA

Evaluate web interfaces for accessibility compliance, keyboard usability, screen-reader semantics, responsive resilience, and complete UI state handling.

## Core Audit Areas

- **Semantic HTML & Landmarks**:
  - Verify proper heading hierarchy (`h1`->`h2`->`h3`), semantic landmarks (`header`, `nav`, `main`, `footer`), native `<button>`/`<a>`/`<label>` elements instead of clickable `<div>`/`<span>`, and meaningful `alt` text.
- **Keyboard & Focus Management**:
  - Confirm 100% of interactive flows work via keyboard alone (`Tab`, `Shift+Tab`, `Enter`, `Space`, `Escape`, arrow keys) with visible focus indicators (`:focus-visible`).
  - Verify modals/drawers/dialogs trap focus while open, close on `Escape`, and restore focus to the triggering control on close.
- **ARIA & Form Accessibility**:
  - Verify every form input has a programmatic label, error messages link via `aria-describedby` + `aria-invalid="true"`, and dynamic status/toast updates use appropriate `aria-live` regions.
  - Follow the first rule of ARIA: prefer native HTML semantics over redundant/broken ARIA attributes.
- **Visual, Contrast & Responsive Resilience**:
  - Check WCAG 2.2 AA contrast ratios (>= 4.5:1 normal text, >= 3:1 large text and UI components), minimum target size (>= 24x24px; 44x44px mobile touch), color-independent status cues, 200% zoom/reflow without horizontal scroll, and `prefers-reduced-motion` support.
- **Complete UI State Coverage**:
  - Test loading skeletons, empty states, validation errors, offline/network failure states, long/overflowing text, and RTL/localization edge cases.

## Deliverable Format

- **Accessibility & UX Defect Table**: `Location | WCAG Criterion | Severity (Blocker/High/Med) | Impact | Concrete HTML/CSS/ARIA Fix`.
