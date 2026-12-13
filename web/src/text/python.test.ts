import { describe, expect, it } from "vitest";
import { pythonWords } from "./python";

describe("pythonWords", () => {
  it("splits tokens, sets sep and next-line indent", () => {
    expect(pythonWords("def f():\n    return 1\n")).toEqual([
      { text: "def", sep: " ", indent: "" },
      { text: "f():", sep: "\n", indent: "    " },
      { text: "return", sep: " ", indent: "" },
      { text: "1", sep: "\n", indent: "" },
    ]);
  });

  it("skips blank lines and uses the next non-blank indent", () => {
    const w = pythonWords("if x:\n\n    y = 1\n  \nz\n");
    expect(w.map((t) => t.text)).toEqual(["if", "x:", "y", "=", "1", "z"]);
    expect(w[1]).toEqual({ text: "x:", sep: "\n", indent: "    " });
    expect(w[4]).toEqual({ text: "1", sep: "\n", indent: "" });
  });

  it("turns tabs into 4 spaces", () => {
    const w = pythonWords("a:\n\tb\n");
    expect(w[0]?.indent).toBe("    ");
  });
});

describe("python bank", () => {
  const sources = import.meta.glob<string>("../../public/python/*.py", {
    query: "?raw",
    import: "default",
    eager: true,
  });
  const files = Object.keys(sources).sort();

  it("lists 20 files", () => expect(files).toHaveLength(20));

  for (const f of files) {
    it(`${f} fits the spec`, () => {
      const src = sources[f] ?? "";
      expect(/^[\x00-\x7F]*$/.test(src)).toBe(true);
      const lines = src.trimEnd().split("\n").length;
      expect(lines).toBeGreaterThanOrEqual(40);
      expect(lines).toBeLessThanOrEqual(90);
      expect(src).toContain("import");
      expect(src).toContain("def main(");
      expect(src).toContain('if __name__ == "__main__":');
      expect((src.match(/:\n\s+"""/g) ?? []).length).toBeGreaterThanOrEqual(4);
      expect(pythonWords(src).length).toBeGreaterThanOrEqual(150);
    });
  }
});
