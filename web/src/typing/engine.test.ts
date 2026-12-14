import { describe, expect, it } from "vitest";
import { correctChars, newEngine, press, typedChars, type Engine } from "./engine";
import type { Word } from "../types";

const w = (t: string, sep: " " | "\n" = " "): Word => ({ text: t, sep, indent: "" });
const type = (e: Engine, keys: string[]) => keys.reduce((acc, k, i) => press(acc, k, 1000 + i), e);
const chars = (s: string) => s.split("");

describe("engine", () => {
  it("finishes when wordLimit words are typed", () => {
    const e = type(newEngine([w("ab"), w("cd"), w("ef")], 2), chars("ab cd"));
    expect(e.finished).toBe(true);
  });
  it("counts partial current word", () => {
    const e = type(newEngine([w("ab"), w("cd")], null), chars("ab c"));
    expect(correctChars(e)).toBe(4);
    expect(typedChars(e)).toBe(4);
  });
  it("backspace is not counted and errors do not add correct chars", () => {
    const e = type(newEngine([w("ab")], null), ["x", "Backspace", "a"]);
    expect(typedChars(e)).toBe(2);
    expect(correctChars(e)).toBe(1);
    const e2 = type(newEngine([w("ab")], null), ["a", "x"]);
    expect(correctChars(e2)).toBe(0);
  });
  it("space on a short word is wrong", () => {
    const e = type(newEngine([w("ab"), w("cd")], null), ["a", " "]);
    expect(e.index).toBe(1);
    expect(correctChars(e)).toBe(0);
    expect(typedChars(e)).toBe(2);
  });
  it("Enter vs space against a newline separator", () => {
    const words = [w("a", "\n"), w("b")];
    const ok = type(newEngine(words, null), ["a", "Enter"]);
    expect(correctChars(ok)).toBe(2);
    const bad = type(newEngine(words, null), ["a", " "]);
    expect(correctChars(bad)).toBe(1);
    expect(typedChars(bad)).toBe(2);
  });
  it("Enter on a space-separated word is a wrong sep", () => {
    const e = type(newEngine([w("ab"), w("cd")], null), ["a", "b", "Enter"]);
    expect(correctChars(e)).toBe(2);
    expect(typedChars(e)).toBe(3);
  });
  it("Backspace alone does not start the run", () => {
    const e = press(newEngine([w("ab")], null), "Backspace", 42);
    expect(e.startedAt).toBeNull();
  });
  it("extra chars make the word wrong", () => {
    const e = type(newEngine([w("ab"), w("cd")], null), chars("abx "));
    expect(correctChars(e)).toBe(0);
  });
  it("last word typed exactly finishes with a limit", () => {
    const e = type(newEngine([w("ab"), w("cd")], 2), chars("ab cd"));
    expect(e.finished).toBe(true);
    expect(press(e, "x", 9999)).toBe(e);
  });
  it("separator on last word finishes", () => {
    const e = type(newEngine([w("ab"), w("cd")], 2), chars("ab x "));
    expect(e.finished).toBe(true);
  });
  it("sets startedAt on first key", () => {
    const e = press(newEngine([w("ab")], null), "a", 42);
    expect(e.startedAt).toBe(42);
  });
});
