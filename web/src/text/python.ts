import type { Word } from "../types";

const indentOf = (line: string) => line.length - line.trimStart().length;

// shortcut: collapses inner multi-spaces, fine for typing
export function pythonWords(source: string): Word[] {
  const lines = source
    .replace(/\t/g, "    ")
    .split("\n")
    .map((l) => l.trimEnd())
    .filter((l) => l !== "");
  const words: Word[] = [];
  lines.forEach((line, i) => {
    const tokens = line.trim().split(/ +/);
    const indent = i + 1 < lines.length ? " ".repeat(indentOf(lines[i + 1] ?? "")) : "";
    tokens.forEach((text, j) => {
      const last = j === tokens.length - 1;
      words.push({ text, sep: last ? "\n" : " ", indent: last ? indent : "" });
    });
  });
  return words;
}
