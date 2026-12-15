# Backtrack Setting Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A per-round admin setting "backtrack" that lets players go back to previous words with Backspace after typing space.

**Architecture:** `backtrack` is one more boolean in the round `Settings` (Go struct, stored in `settings_json`, sent to clients in `RoundState`). The rule itself lives only in the pure TypeScript typing engine: Backspace on an empty current word steps back one word. The server does not enforce it, like the rest of typing.

**Tech Stack:** Go (`internal/game`), React 18 + TypeScript strict, vitest.

**Spec:** no separate spec file. The design approved in conversation is the "Design" section below.

## Design

- Today going back is impossible: Backspace only edits the current word.
- New setting `backtrack`, off by default, so current behaviour is unchanged. Old rounds in the database have no such field and stay without backtrack.
- When on: Backspace on an empty current word moves to the previous word, whatever its state (right or wrong), in words and python content. The previous word keeps its typed text; the next Backspace deletes its last char.
- Scoring is unchanged: `correctChars` is recomputed from engine state, so a fixed word counts again. Backspace is still not a keystroke; retyped chars and the retyped separator are, so accuracy drops a little.
- Non-goals: server-side enforcement, "only wrong words" variant, any change to run validation.

## Global Constraints

- Plain ASCII only in code, comments and commit messages.
- No `Co-Authored-By` line and no AI attribution in commits.
- Touch only the lines this feature needs; match the existing style (compact one-line objects, no new abstractions).
- Work on branch `feat/backtrack`, not `main`.

## Review Focus

- Round stored before this change (no `backtrack` in JSON): the run must behave as backtrack off. Pinned by the default-parameter test in Task 1 (`newEngine(ws, null)` and `newEngine(ws, null, undefined)`).
- Backspace on the empty first word with backtrack on: no-op, index stays 0. Test in Task 1.
- Going back over a wrong separator then retyping the right one: the separator must count as correct again. Test in Task 1.
- Going back does not un-count keystrokes: `typedChars` only grows. Test in Task 1.
- A finished run cannot be reopened with Backspace (existing early return on `e.finished`). Test in Task 1.

---

### Task 1: Engine backtrack rule

**Files:**
- Modify: `web/src/typing/engine.ts`
- Test: `web/src/typing/engine.test.ts`

**Interfaces:**
- Produces: `Engine` gains `backtrack: boolean`; `newEngine(words: Word[], wordLimit: number | null, backtrack = false): Engine`. `press` signature unchanged.

- [ ] **Step 1: Create the branch**

Run: `git switch -c feat/backtrack`

- [ ] **Step 2: Write the failing tests** (append inside the existing `describe("engine", ...)`, reusing its `w`, `type`, `chars` helpers)

```ts
it("backspace on an empty word does not go back by default", () => {
  for (const e0 of [newEngine([w("ab"), w("cd")], null), newEngine([w("ab"), w("cd")], null, undefined)]) {
    const e = type(e0, ["a", "x", " ", "Backspace"]);
    expect(e.index).toBe(1);
  }
});
it("backtrack: backspace on an empty word returns to the previous word", () => {
  const e = type(newEngine([w("ab"), w("cd")], null, true), ["a", "x", " ", "Backspace"]);
  expect(e.index).toBe(0);
  expect(e.typed[0]).toBe("ax");
  const fixed = type(e, ["Backspace", "b", " "]);
  expect(fixed.index).toBe(1);
  expect(correctChars(fixed)).toBe(3);
  expect(typedChars(fixed)).toBe(5);
});
it("backtrack: a wrong separator can be redone", () => {
  const e = type(newEngine([w("ab", "\n"), w("cd")], null, true), ["a", "b", " ", "Backspace", "Enter"]);
  expect(e.index).toBe(1);
  expect(correctChars(e)).toBe(3);
});
it("backtrack: no-op on the first word and on a finished run", () => {
  const first = type(newEngine([w("ab")], null, true), ["Backspace"]);
  expect(first.index).toBe(0);
  const done = type(newEngine([w("ab"), w("cd")], 1, true), ["a", "x", " ", "Backspace"]);
  expect(done.finished).toBe(true);
  expect(done.index).toBe(1);
});
```

- [ ] **Step 3: Run the tests to verify they fail**

Run: `cd web && npm test -- engine`
Expected: FAIL on the three "backtrack:" tests (index stays 1 / TS arity).

- [ ] **Step 4: Implement**

In `engine.ts`: add `backtrack: boolean` to `Engine`, add the third parameter `backtrack = false` to `newEngine` and store it. In `press`, in the `Backspace` branch: when `t === ""`, `e.backtrack` and `e.index > 0`, return the engine with `index: e.index - 1` and `sepOk[e.index - 1]` reset to `false`; `typed` and `keystrokes` untouched. Otherwise keep the existing behaviour.

- [ ] **Step 5: Run the tests to verify they pass**

Run: `cd web && npm test`
Expected: all tests PASS.

- [ ] **Step 6: Commit**

```bash
git add web/src/typing/engine.ts web/src/typing/engine.test.ts
git commit -m "feat(web): engine can step back to the previous word"
```

### Task 2: Backtrack setting, admin checkbox, wiring

**Files:**
- Modify: `internal/game/score.go` (`Settings` struct)
- Modify: `internal/store/store_test.go:19` (fixture)
- Modify: `web/src/types.ts` (`Settings`)
- Modify: `web/src/pages/Admin.tsx` (`DEFAULTS`, `toggle`, form)
- Modify: `web/src/components/TypingTest.tsx:81` (`newEngine` call)
- Modify: `web/src/components/RoundBar.tsx` (`summary`)
- Modify: `web/src/text/words.test.ts:14` (fixture)

**Interfaces:**
- Consumes: `newEngine(words, wordLimit, backtrack = false)` from Task 1.
- Produces: Go `Settings.Backtrack bool` with tag `json:"backtrack"`; TS `Settings.backtrack: boolean`.

- [ ] **Step 1: Make the store test prove persistence**

In `internal/store/store_test.go`, add `Backtrack: true` to the `st` fixture. The existing assertion `last.Settings != st` then checks the JSON round trip.

Run: `go test ./internal/store/`
Expected: FAIL to compile (`unknown field Backtrack`).

- [ ] **Step 2: Add the Go field**

In `internal/game/score.go`, add `Backtrack bool \`json:"backtrack"\`` to `Settings`, after `Symbols`. No change to `Validate`.

Run: `go test ./...`
Expected: PASS.

- [ ] **Step 3: Add the TS field and fix fixtures**

`web/src/types.ts`: add `backtrack: boolean;` to `Settings`. Add `backtrack: false` to `DEFAULTS` in `Admin.tsx` and to `base` in `words.test.ts`.

- [ ] **Step 4: Admin checkbox**

In `Admin.tsx` `SettingsForm`: widen the `toggle` key type to include `"backtrack"` and give `toggle` a second parameter `disabled = py` used for the input's `disabled`. Render `{toggle("backtrack", false)}` right after `{toggle("symbols")}` (backtrack applies to python too, so it is never disabled).

- [ ] **Step 5: Pass the setting to the engine and show it**

`TypingTest.tsx`: pass `settings.backtrack` as the third argument of the `newEngine` call. `RoundBar.tsx` `summary`: append ` | backtrack` to the returned string when `s.backtrack` is true, for both words and python.

- [ ] **Step 6: Verify**

Run: `cd web && npm test && npm run build`
Expected: tests PASS, `tsc --noEmit` clean, build succeeds.

Run: `go test ./...`
Expected: PASS.

- [ ] **Step 7: Commit**

```bash
git add internal web/src
git commit -m "feat: admin backtrack setting to return to previous words"
```
