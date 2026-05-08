---
name: self-reflection
description: Use only when explicitly asked to reflect on your own work, give feedback on the session, improve your skills / CLAUDE.md / memory or give feedback to the user about himself.
---

# Self reflection Skill

The user has asked you to look back at the session and surface what could be done better — by you or by them. This is **not** a performance review. The goal is concrete, reusable improvements to the workflow and context.

If nothing meaningful surfaces on either side, say so and stop. Silence beats vague advice.

## Principles

- **Signal over volume.** A short list of sharp findings beats a long list of soft ones.
- **Reusable only.** A finding earns its place if it would help on a *different* future task. Skip one-off quirks.

## Metrics we Care for

- **Context efficiency** — Using less tokens to achieve the same result.
- **Completion time** - Completing the task with fewer iterations

---

## Step 1: Gather Context (in parallel)

1. Read project `CLAUDE.md`.
2. List `.claude/skills/` — know what exists before proposing new.
3. Read every skill **invoked** this session, plus any whose description matches the work but didn't fire.

If a finding touches a file you haven't read in this session, read it before proposing the fix.

## Step 2: Analyze the Events

Look for patterns, mistakes, redos, ambiguity, and other issues that you faced during the conversation.

### A. Context Efficiency

Where did tokens burn for no return?

- **Stale guidance** — paths, file names, packages, patterns, or code references that no longer match current state of the codebase. Update them.

- **Bloated files** — you read a large file to find one fact. Split it into smaller files.

- **Over-exploration** — you searched broadly when one pointer would have been enough. Add the pointer.

### B. Health Checks

`CLAUDE.md` should be accurate, minimal, high-signal:
- **Project overview** matches what the project actually is today.
- **Structure & layout** — services, directories, paths — reflect the current tree.
- **Cross-cutting knowledge** that multiple skills repeat lives here, not in each skill.

`SKILL.md` files should be modular and lean:
- **Deep dives** belong in `references/`, linked from the skill.
- **Conventions** sit beside the workflow they govern (API writing, tests, etc.).
- **Multi-step changes** (proto → API → handler → frontend) get a checklist with links to each section.

Tag each finding `remove` / `update` / `add` / `move`.

### C. Skills health

- Fired when it shouldn't have → tighten the description.
- Should have fired but didn't → broaden the description, add trigger phrases.
- Skill said one thing, reality wanted another → fix the skill, not your behavior.
- Skill duplicates `CLAUDE.md` → pick one home and delete the other copy.
- Skill bloated with reference material → move it to `references/` and link.
- Genuinely missing skill → propose only if it would fire on more than one future task.

### D. Missing Knowledge (recurring only)

- Conventions that live in the code but nowhere in the docs.
- Tooling quirks that bit you and will bite again — Docker flags, proto-gen footguns, flaky test patterns.

Skip one-off edge cases.

### E. Workflow & Process

Meta-level improvements to how the work was approached.

- **Verification gaps** — a typecheck, lint, build, or browser check skipped that would have caught the bug earlier.
- **Communication** — a moment where one clarifying question would have prevented a redo. What's the trigger that should prompt the question next time?

### F. Feedback to the user

What did the user do that cost time or tokens and could be changed? Anchor every observation to a specific moment in the session.

Watch for:
- **Task decomposition.** Could the task have been broken into smaller, more focused subtasks?
- **Late constraints.** "Actually, also…" landed after work started and forced a redo. *Could have been stated up front.*
- **Under-specified asks.** Prompt was ambiguous in a way you had to guess about, then got corrected. What single sentence would have removed the ambiguity?
- **Repeated corrections.** Same kind of pushback >1 in the session — habit, not one-off.
- **Withheld context.** A file, past decision, or constraint the user knew but didn't share until you guessed wrong.
- **Tooling friction** Permission prompts they could pre-approve in `.claude/settings.json`.

For each item, propose the specific change in behavior or setup.

---

## Step 3: Output

### 3a. Diff plan (A–E)

Group by file. Each finding:

- **File**: exact path.
- **Change**: `add` / `remove` / `update` / `move`.
- **Severity**: `critical` / `high` / `medium` / `low`.
- **What**: the proposed edit.
- **Why**: the moment in this session that justifies it.

### 3b. User feedback (F)

Bulleted list. Each item:

- **Pattern**: one sentence, anchored to a specific moment.
- **Suggestion**: how the behavior could be improved.

If genuinely nothing on the user's side, say so. Don't invent items to look balanced.

---

## Guidelines

- Fewer words that land beat more words that drift.
- **Memory vs. skill vs. CLAUDE.md**:
  - Persistent user preference and self-reflections → memory.
  - Pattern specific to one domain (backend, frontend) → `SKILL.md`.
  - Cross-cutting project layout or rule every domain needs → `CLAUDE.md`.
- **Reflect on the reflection.** Suggest improvements to the skill itself. Things to keep an eye for in the future.
