import type { Word } from "../types";

export type Engine = {
  words: Word[]; index: number; typed: string[];
  keystrokes: number; startedAt: number | null; finished: boolean;
};

export function newEngine(words: Word[], wordLimit: number | null): Engine {
  const ws = wordLimit === null ? words : words.slice(0, wordLimit);
  return { words: ws, index: 0, typed: ws.map(() => ""), keystrokes: 0, startedAt: null, finished: false };
}

export function press(e: Engine, key: string, now: number): Engine {
  if (e.finished) return e;
  const cur = e.words[e.index];
  if (!cur) return e;
  const startedAt = e.startedAt ?? now;
  const typed = [...e.typed];
  const t = typed[e.index] ?? "";
  if (key === "Backspace") {
    typed[e.index] = t.slice(0, -1);
    return { ...e, typed, startedAt };
  }
  const keystrokes = e.keystrokes + 1;
  if (key === " " || key === "Enter") {
    const sepKey = key === " " ? " " : "\n";
    // a wrong separator is appended so the word can never equal its target
    if (sepKey !== cur.sep) typed[e.index] = t + sepKey;
    const index = e.index + 1;
    return { ...e, typed, index, keystrokes, startedAt, finished: index >= e.words.length };
  }
  if (key.length !== 1) return e;
  typed[e.index] = t + key;
  const last = e.index === e.words.length - 1;
  return { ...e, typed, keystrokes, startedAt, finished: last && typed[e.index] === cur.text };
}

export function correctChars(e: Engine): number {
  let n = 0;
  for (let i = 0; i < e.index; i++) {
    const w = e.words[i];
    if (w && e.typed[i] === w.text) n += w.text.length + 1;
  }
  const w = e.words[e.index];
  const t = e.typed[e.index] ?? "";
  if (w && w.text.startsWith(t)) n += t.length;
  return n;
}

export function typedChars(e: Engine): number {
  return e.keystrokes;
}
