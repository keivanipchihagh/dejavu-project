---
name: self-reflection
description: Use when explicitly asked to provide feedback and/or reflect on your own work and/or improve your skills or CLAUDE.md.
---

# Self reflection Skill

You jsut finished a task (or series of tasks) and are asked to reflect on your own work. Step back and evaluate how it went - not to grade yourself, but to provide **actionable improvements** to your skills, `CLAUDE.md`, and workflow that make further tasks faster, cheaper (in context), and higher quality.

## Philosophy

- **Quality over quantity**: Focus on improving the quality of your work, not the quantity of your work.
- **Minimal effective context**: The goal isn't to know less — it's to know the right things* at the right time so you burn fewer tokens reaching the same (or better) outcome.

---

## Step 1: Gather Context

Before reflecting, collect what you need:

1. Read `CLAUDE.md` at the project root.
2. Review your recent work and note user feedbacks to understand what tasks were performed and how they went.
3. Scan the skills directory (if it exists) to know what skills are already available.

---

## Step 2: Analyze Across Four Dimensions

Work through each dimension. For each one, only produce findings if you actually have something worth saying.

### A. Context Efficiency

Goal: Solve problems with fewer tokens without sacrificing adaptability.

Look for:
- **Files read but not used** - Did you read files that turned out irrelevant? Why? Could a better heuristic have avoided it?
- **Redundant lookups** - Did you read the same file or run the same command multiple times? What was missing from your mental model?
- **Over-exploration** - Did you explore broadly when the problem was narrow? What signal could have told you to go direct?
- **Large file reads** - Did you read entire files when you only needed a section? Could a grep or targeted view have sufficed?

For each finding, propose a concrete fix.

### B. `CLAUDE.md` Health Check

Goal: Keep `CLAUDE.md` accurate, minimal, and high-signal.

Check for:
- **Stale references** - Paths, file names, package names, and references mentioned in `CLAUDE.md` that no longer matched the codebase.
- **Missing critical context** - Patterns that are clearly established in the codebase but not documented anywhere. These cause new-task fumbling.
- **Bloat** - Sections that are too verbose, duplicated, or obvious enough that any competent agent would figure them out without being told.
- **Structure issues** - Is information grouped logically? Can an agent find what it needs in one read, or does it have to hunt?

For each finding, categorize as: `remove`, `update`, `add`, or `restructure`.

### C. Missing Knowledge

Goal: Identify information that would have made the task faster, cheaper, or better if you'd had it upfront.

Think about:
- **Domain knowledge gaps.** Did you have to search/read docs for something that a one-line note in CLAUDE.md or a skill would have covered?
- **Project-specific patterns.** Are there recurring patterns that aren't captured anywhere but keep coming up?
- **Dependency quirks.** Did a library or tool behave unexpectedly in ways that would trip up a future run?

Only flag things with high reuse value. One-off edge cases aren't worth documenting.

### D. Workflow & Process

Goal: Surface meta-level improvements to how tasks are approached.

Consider:
- **Task decomposition.** Could the task have been broken into smaller, more focused subtasks? Would that have reduced wasted context?
- **Verification gaps.** Did you miss something that a test, type-check, or lint run would have caught earlier?
- **Communication.** Were there points where asking a clarifying question upfront would have saved significant rework?

## Step 3: Present Findings, Fixes & Ask Which to Apply

Present your findings and (more importantly) concrete solutions how to fix them briefly structurally. Then ask which ones to apply. If you don't have any findings, say so.

## Guidelines

- **Don't pad** - If a task went smoothly and there's nothing to improve, say so. "No actionable findings" is a valid output.
- **Favor deletion over addition** - If `CLAUDE.md` is growing, look for things to remove before adding. The net line count should stay flat or shrink over time.
- **Think in reuse** - Only document things with high reuse value. One-off edge cases aren't worth documenting.
