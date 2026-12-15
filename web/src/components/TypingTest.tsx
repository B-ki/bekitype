import { useEffect, useLayoutEffect, useReducer, useRef, useState } from "react";
import type { FormEvent, KeyboardEvent } from "react";
import { clockOffset, submitRun } from "../api";
import { pythonWords } from "../text/python";
import { generateWords } from "../text/words";
import { correctChars, newEngine, press, typedChars } from "../typing/engine";
import type { Engine } from "../typing/engine";
import type { RoundState, Settings, Word } from "../types";

const cache = new Map<string, Promise<unknown>>();
function cached<T>(url: string, parse: (r: Response) => Promise<T>): Promise<T> {
  if (!cache.has(url)) cache.set(url, fetch(url).then(parse));
  return cache.get(url) as Promise<T>;
}

async function makeWords(s: Settings): Promise<Word[]> {
  if (s.content === "python") {
    const names = await cached<string[]>("/python/index.json", (r) => r.json());
    const name = names[Math.floor(Math.random() * names.length)];
    return pythonWords(await cached(`/python/${name}`, (r) => r.text()));
  }
  const file = s.lang === "fr" ? "french_1k" : "english_1k";
  const list = await cached<{ words: string[] }>(`/languages/${file}.json`, (r) => r.json());
  // 150 words cover 30 s at the 250 WPM cap
  return generateWords(list.words, s, s.runMode === "time" ? 150 : s.runValue, Math.random);
}

type Result = { wpm: number; acc: number; error?: string };

type Props = { settings: Settings; round: RoundState };

export function TypingTest({ settings, round }: Props) {
  const eng = useRef<Engine | null>(null);
  const done = useRef(false);
  const tabArmed = useRef(false);
  const gen = useRef(0);
  const roundRef = useRef(round);
  roundRef.current = round;
  const [result, setResult] = useState<Result | null>(null);
  const [focused, setFocused] = useState(true);
  const [, rerender] = useReducer((x: number) => x + 1, 0);
  const input = useRef<HTMLInputElement>(null);
  const box = useRef<HTMLDivElement>(null);
  const cur = useRef<HTMLSpanElement>(null);
  const code = settings.content === "python";

  const end = (e: Engine, durationMs: number, cutByBell: boolean) => {
    done.current = true;
    rerender();
    if (e.startedAt === null) return;
    const c = correctChars(e);
    const t = typedChars(e);
    setResult({ wpm: c / 5 / (durationMs / 60000), acc: t ? c / t : 0 });
    submitRun({
      roundId: roundRef.current.id, correctChars: c, typedChars: t,
      durationMs: Math.round(durationMs), cutByBell,
    }).catch((err: Error) => setResult((r) => r && { ...r, error: err.message }));
  };

  // ends the run if its time limit or the round bell has passed
  const check = () => {
    const e = eng.current;
    if (!e || done.current || e.startedAt === null) return;
    const start = e.startedAt;
    const limit = settings.runMode === "time" ? start + settings.runValue * 1000 : Infinity;
    const bell = roundRef.current.endsAt - clockOffset;
    if (Date.now() < Math.min(limit, bell)) return;
    if (bell < limit) end(e, bell - start, true);
    else end(e, settings.runValue * 1000, false);
  };

  const restart = () => {
    const g = ++gen.current;
    eng.current = null;
    done.current = false;
    tabArmed.current = false;
    setResult(null);
    rerender();
    makeWords(settings).then((ws) => {
      if (g !== gen.current) return;
      eng.current = newEngine(ws, settings.runMode === "words" ? settings.runValue : null, settings.backtrack);
      rerender();
    });
  };

  useEffect(() => {
    restart();
    const t = setInterval(() => {
      check();
      rerender();
    }, 100);
    return () => {
      clearInterval(t);
      // round ended (WS) before our local bell fired: cut the run now
      const e = eng.current;
      if (e && !done.current && e.startedAt !== null) {
        const bell = roundRef.current.endsAt - clockOffset;
        end(e, Math.min(Date.now(), bell) - e.startedAt, true);
      }
    };
  }, []);

  useLayoutEffect(() => {
    if (!box.current || !cur.current) return;
    const lh = parseFloat(getComputedStyle(box.current).lineHeight);
    box.current.scrollTop = Math.max(0, cur.current.offsetTop - (code ? 3 : 1) * lh);
  });

  const roundOver = () => Date.now() >= roundRef.current.endsAt - clockOffset;

  const feed = (key: string) => {
    check();
    const e = eng.current;
    if (!e || done.current || roundOver()) return;
    const now = Date.now();
    const next = press(e, key, now);
    eng.current = next;
    if (next.finished && next.startedAt !== null) end(next, now - next.startedAt, false);
    rerender();
  };

  // Tab, Enter, Backspace, Space here; every other char (AltGr, dead keys) via onInput
  const onKeyDown = (ev: KeyboardEvent<HTMLInputElement>) => {
    if (ev.key === "Tab") {
      ev.preventDefault();
      tabArmed.current = true;
      return;
    }
    if (ev.nativeEvent.isComposing || ev.key === "Process") return;
    const armed = tabArmed.current;
    tabArmed.current = false;
    if (ev.ctrlKey || ev.metaKey || ev.altKey) return;
    if (ev.key === "Enter" && armed) {
      ev.preventDefault();
      if (!roundOver()) restart();
      return;
    }
    if (ev.key !== "Backspace" && ev.key !== "Enter" && ev.key !== " ") return;
    ev.preventDefault();
    if (ev.key === "Enter" && !code) return;
    feed(ev.key);
  };

  // input value is the buffer: whichever of input / compositionend comes last finds it empty
  const flush = () => {
    const el = input.current;
    if (!el) return;
    const chars = el.value;
    el.value = "";
    for (const ch of chars) feed(ch);
  };
  const onInput = (ev: FormEvent<HTMLInputElement>) => {
    const ne = ev.nativeEvent as InputEvent;
    if (ne.isComposing) return;
    if (ne.inputType === "insertFromPaste" || ne.inputType === "insertFromDrop") {
      ev.currentTarget.value = "";
      return;
    }
    flush();
  };

  const e = eng.current;
  const elapsed = e?.startedAt != null && !done.current ? Date.now() - e.startedAt : 0;
  const liveWpm = e && elapsed > 0 ? correctChars(e) / 5 / (elapsed / 60000) : 0;
  const progress =
    settings.runMode === "time"
      ? `${Math.max(0, Math.ceil(settings.runValue - elapsed / 1000))}`
      : `${e?.index ?? 0}/${e?.words.length ?? settings.runValue}`;

  return (
    <div className="typing" onClick={() => input.current?.focus()}>
      <input
        ref={input}
        className="hidden"
        autoFocus
        onKeyDown={onKeyDown}
        onPaste={(ev) => ev.preventDefault()}
        onFocus={() => setFocused(true)}
        onBlur={() => setFocused(false)}
        onInput={onInput}
        onCompositionEnd={flush}
        autoComplete="off"
        autoCapitalize="off"
        spellCheck={false}
      />
      <div className="stats">
        {!done.current && <span>{progress}</span>}
        {!done.current && e?.startedAt != null && <span>{Math.round(liveWpm)} wpm</span>}
      </div>
      {!focused && <div className="hint">click here to type</div>}
      <div
        ref={box}
        className={`text${focused ? "" : " blur"}`}
        style={{ height: `${(code ? 10 : 3) * 2.25}rem` }}
      >
        {e?.words.map((w, i) => {
          const typed = e.typed[i] ?? "";
          const isCur = i === e.index && !done.current;
          const n = Math.max(w.text.length, typed.length);
          const letters = [];
          for (let j = 0; j <= n; j++) {
            if (isCur && j === typed.length) letters.push(<span key="c" className="caret" />);
            if (j === n) break;
            const ch = j < w.text.length ? w.text[j] : typed[j];
            const cls =
              j >= typed.length ? undefined : j >= w.text.length ? "extra" : typed[j] === ch ? "ok" : "bad";
            letters.push(<span key={j} className={cls}>{ch}</span>);
          }
          const wrong = i < e.index && typed !== w.text;
          return (
            <span key={i}>
              <span ref={isCur ? cur : undefined} className={wrong ? "wrong" : undefined}>
                {letters}
              </span>
              {w.sep === " " ? " " : "\n" + w.indent}
            </span>
          );
        })}
      </div>
      {done.current && result && (
        <p className="result">
          {Math.round(result.wpm)} wpm {Math.round(result.acc * 100)}% acc
          {result.error && <span className="sub"> ({result.error})</span>}
        </p>
      )}
      {done.current && <p className="sub">tab + enter: next run</p>}
    </div>
  );
}
