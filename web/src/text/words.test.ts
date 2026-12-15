import { describe, expect, it } from "vitest";
import { generateWords } from "./words";
import type { Settings } from "../types";

function mulberry32(a: number) {
  return () => {
    a |= 0; a = (a + 0x6d2b79f5) | 0;
    let t = Math.imul(a ^ (a >>> 15), 1 | a);
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}
const list = ["apple", "bridge", "cloud", "dance", "eagle", "forest"];
const base: Settings = {
  lang: "en", uppercase: false, numbers: false, symbols: false, backtrack: false,
  content: "words", roundSeconds: 180, runMode: "words", runValue: 50,
};
const gen = (o: Partial<Settings>) => generateWords(list, { ...base, ...o }, 500, mulberry32(7));
const joined = (o: Partial<Settings>) => gen(o).map((x) => x.text).join(" ");

describe("generateWords", () => {
  it("plain when flags off", () => {
    const ws = gen({});
    expect(ws).toHaveLength(500);
    expect(joined({})).not.toMatch(/[A-Z0-9,.;:!?"()]/);
    expect(ws.every((x) => x.sep === " " && x.indent === "")).toBe(true);
  });
  it("uppercase", () => {
    const ws = gen({ uppercase: true });
    expect(ws[0]!.text).toMatch(/^[A-Z]/);
    expect(ws.filter((x) => /^[A-Z]/.test(x.text)).length).toBeGreaterThan(50);
  });
  it("numbers", () => {
    expect(joined({ numbers: true })).toMatch(/[0-9]/);
  });
  it("symbols", () => {
    const s = joined({ symbols: true });
    for (const c of [",", ".", ";", ":", "!", "?", '"', "(", ")"]) expect(s).toContain(c);
  });
});
