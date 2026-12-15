import { useEffect, useState } from "react";
import { clockOffset } from "../api";
import type { RoundState, Settings } from "../types";

export function summary(s: Settings): string {
  const text =
    s.content === "python"
      ? "python"
      : [s.lang, s.uppercase && "caps", s.numbers && "numbers", s.symbols && "symbols"]
          .filter(Boolean)
          .join(" ");
  const run = s.runMode === "time" ? `${s.runValue} s runs` : `${s.runValue} words runs`;
  return `${text} | ${run}${s.backtrack ? " | backtrack" : ""}`;
}

export function RoundBar({ round }: { round: RoundState }) {
  const [now, setNow] = useState(Date.now());
  useEffect(() => {
    const t = setInterval(() => setNow(Date.now()), 250);
    return () => clearInterval(t);
  }, []);
  const left = Math.max(0, Math.ceil((round.endsAt - clockOffset - now) / 1000));
  const mmss = `${Math.floor(left / 60)}:${String(left % 60).padStart(2, "0")}`;
  return (
    <div className="roundbar">
      <span>round {round.number}</span>
      <span>{summary(round.settings)}</span>
      <span className="clock">{mmss}</span>
    </div>
  );
}
