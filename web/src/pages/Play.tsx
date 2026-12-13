import { useEffect, useState } from "react";
import { connectWs, getLeaderboard, getRounds } from "../api";
import { Leaderboard } from "../components/Leaderboard";
import { RoundBar, summary } from "../components/RoundBar";
import { TypingTest } from "../components/TypingTest";
import type { Entry, RoundState } from "../types";

export function Play({ me }: { me?: number }) {
  const [round, setRound] = useState<RoundState | null>(null);
  const [lb, setLb] = useState<{ roundId: number; entries: Entry[] } | null>(null);

  useEffect(
    () =>
      connectWs((m) => {
        if (m.type === "round") setRound(m.round);
        else setLb({ roundId: m.roundId, entries: m.entries });
      }),
    [],
  );

  if (!round) return <p className="sub">connecting...</p>;
  if (round.status !== "running") return <Waiting key={round.id + round.status} me={me} />;
  return (
    <>
      <RoundBar round={round} />
      <TypingTest key={round.id} settings={round.settings} round={round} />
      <Leaderboard entries={lb?.roundId === round.id ? lb.entries : []} me={me} />
    </>
  );
}

function Waiting({ me }: { me?: number }) {
  const [rounds, setRounds] = useState<RoundState[]>([]);
  const [sel, setSel] = useState<number | null>(null);
  const [entries, setEntries] = useState<Entry[]>([]);

  useEffect(() => {
    getRounds().then((rs) => {
      const done = rs.filter((r) => r.status === "finished");
      setRounds(done);
      setSel(done[done.length - 1]?.id ?? null);
    }, () => {});
  }, []);
  useEffect(() => {
    if (sel !== null) getLeaderboard(sel).then(setEntries, () => {});
  }, [sel]);

  return (
    <>
      <p className="sub">waiting for the next round...</p>
      {rounds.length > 0 && (
        <>
          <div className="tabs">
            {rounds.map((r) => (
              <button key={r.id} className={r.id === sel ? "active" : undefined} onClick={() => setSel(r.id)}>
                round {r.number}
              </button>
            ))}
          </div>
          <p className="sub">{summary(rounds.find((r) => r.id === sel)!.settings)}</p>
          <Leaderboard entries={entries} me={me} />
        </>
      )}
    </>
  );
}
