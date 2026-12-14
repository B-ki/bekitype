import type { Settings, Word } from "../types";

const PUNCT = [",", ".", ";", ":", "!", "?"];

export function generateWords(list: string[], s: Settings, count: number, rnd: () => number): Word[] {
  const out: Word[] = [];
  for (let i = 0; i < count; i++) {
    let t = list[Math.floor(rnd() * list.length)] ?? "";
    if (s.uppercase && (i === 0 || rnd() < 0.25)) t = t.charAt(0).toUpperCase() + t.slice(1);
    if (s.numbers && rnd() < 0.125) {
      t = String(Math.floor(rnd() * 10 ** (1 + Math.floor(rnd() * 4))));
    }
    if (s.symbols && rnd() < 0.2) {
      const k = Math.floor(rnd() * 8);
      t = k < 6 ? t + PUNCT[k] : k === 6 ? `"${t}"` : `(${t})`;
    }
    out.push({ text: t, sep: " ", indent: "" });
  }
  return out;
}
