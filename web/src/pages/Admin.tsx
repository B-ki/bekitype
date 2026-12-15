import { useCallback, useEffect, useState } from "react";
import type { FormEvent } from "react";
import {
  connectWs, getLeaderboard, getPlayers, getRounds, hidePlayer, login, me, startRound, stopRound,
  unhidePlayer,
} from "../api";
import type { Player } from "../api";
import { Leaderboard } from "../components/Leaderboard";
import { RoundBar, summary } from "../components/RoundBar";
import type { Entry, RoundState, Settings } from "../types";

const VALUES = { time: [10, 20, 30], words: [10, 25, 50] };
const DEFAULTS: Settings = {
  lang: "en", uppercase: false, numbers: false, symbols: false, backtrack: false, content: "words",
  roundSeconds: 180, runMode: "time", runValue: 30,
};

export function Admin() {
  // undefined = loading
  const [isAdmin, setIsAdmin] = useState<boolean | undefined>(undefined);
  useEffect(() => {
    me().then((m) => setIsAdmin(m.admin), () => setIsAdmin(false));
  }, []);
  if (isAdmin === undefined) return null;
  if (!isAdmin) return <Login onDone={() => setIsAdmin(true)} />;
  return <Console />;
}

function Login({ onDone }: { onDone: () => void }) {
  const [pw, setPw] = useState("");
  const [err, setErr] = useState("");
  const submit = (e: FormEvent) => {
    e.preventDefault();
    // /api/admin/login needs the site cookie; /api/login with the admin password grants both
    login(pw)
      .then(me)
      .then((m) => (m.admin ? onDone() : setErr("not the admin password")), (x: Error) => setErr(x.message));
  };
  return (
    <form className="gate" onSubmit={submit}>
      <h1>admin</h1>
      <input type="password" placeholder="admin password" value={pw} autoFocus
        onChange={(e) => setPw(e.target.value)} />
      <button type="submit">log in</button>
      {err && <span className="error">{err}</span>}
    </form>
  );
}

type Lb = { roundId: number; entries: Entry[] } | null;

function Console() {
  const [round, setRound] = useState<RoundState | null>(null);
  const [lb, setLb] = useState<Lb>(null);
  const [rounds, setRounds] = useState<RoundState[]>([]);
  const [sel, setSel] = useState<number | null>(null);
  const [fetched, setFetched] = useState<Entry[]>([]);
  const [players, setPlayers] = useState<Player[]>([]);
  const [err, setErr] = useState("");

  const refreshPlayers = useCallback(() => getPlayers().then(setPlayers, () => {}), []);
  const refreshSel = useCallback(
    (id: number | null) => (id === null ? undefined : getLeaderboard(id).then(setFetched, () => {})),
    [],
  );

  useEffect(
    () =>
      connectWs((m) => {
        if (m.type === "round") setRound(m.round);
        else {
          setLb({ roundId: m.roundId, entries: m.entries });
          refreshPlayers();
        }
      }),
    [refreshPlayers],
  );
  // a new round or a status change: reload the history and follow the latest round
  const key = round ? `${round.id}${round.status}` : "";
  useEffect(() => {
    if (!round) return;
    getRounds().then((rs) => {
      setRounds(rs);
      setSel(rs[rs.length - 1]?.id ?? null);
    }, () => {});
    refreshPlayers();
  }, [key]); // eslint-disable-line react-hooks/exhaustive-deps
  useEffect(() => {
    refreshSel(sel);
  }, [sel, refreshSel]);

  const act = (f: () => Promise<unknown>) => () =>
    f().then(() => Promise.all([refreshPlayers(), refreshSel(sel)]), (x: Error) => setErr(x.message));

  const running = round?.status === "running";
  const selRound = rounds.find((r) => r.id === sel);
  const entries = lb?.roundId === sel ? lb.entries : fetched;

  return (
    <div className="admin">
      <h1>admin</h1>
      {running && round && <RoundBar round={round} />}
      <SettingsForm running={!!running} setErr={setErr} />
      {running && (
        <button className="stop" onClick={() => confirm("Stop the round now?") && stopRound().catch((x: Error) => setErr(x.message))}>
          Stop now
        </button>
      )}
      {err && <p className="error">{err}</p>}

      <div className="tabs">
        {rounds.map((r) => (
          <button key={r.id} className={r.id === sel ? "active" : undefined} onClick={() => setSel(r.id)}>
            round {r.number}
          </button>
        ))}
      </div>
      {selRound && <p className="sub">{summary(selRound.settings)}</p>}
      <Leaderboard entries={entries}
        action={(e) => <button onClick={act(() => hidePlayer(e.playerId))}>Remove</button>} />

      <h2>Hidden players</h2>
      {players.filter((p) => p.hidden).length === 0 && <p className="sub">none</p>}
      <table className="lb">
        <tbody>
          {players.filter((p) => p.hidden).map((p) => (
            <tr key={p.id}>
              <td>{p.pseudo}</td>
              <td><button onClick={act(() => unhidePlayer(p.id))}>Restore</button></td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

function SettingsForm({ running, setErr }: { running: boolean; setErr: (s: string) => void }) {
  const [s, setS] = useState<Settings>(DEFAULTS);
  const set = (p: Partial<Settings>) => setS({ ...s, ...p });
  const py = s.content === "python";
  const toggle = (k: "uppercase" | "numbers" | "symbols" | "backtrack", disabled = py) => (
    <label>
      <input type="checkbox" checked={s[k]} disabled={disabled} onChange={(e) => set({ [k]: e.target.checked })} /> {k}
    </label>
  );
  const submit = (e: FormEvent) => {
    e.preventDefault();
    setErr("");
    startRound(s).catch((x: Error) => setErr(x.message));
  };
  return (
    <form className="settings" onSubmit={submit}>
      <label>content
        <select value={s.content} onChange={(e) => set({ content: e.target.value as Settings["content"] })}>
          <option value="words">words</option>
          <option value="python">python</option>
        </select>
      </label>
      <label>lang
        <select value={s.lang} disabled={py} onChange={(e) => set({ lang: e.target.value as Settings["lang"] })}>
          <option value="en">en</option>
          <option value="fr">fr</option>
        </select>
      </label>
      {toggle("uppercase")}
      {toggle("numbers")}
      {toggle("symbols")}
      {toggle("backtrack", false)}
      <label>round (seconds, 30-900)
        <input type="number" min={30} max={900} value={s.roundSeconds}
          onChange={(e) => set({ roundSeconds: Number(e.target.value) })} />
      </label>
      <label>run mode
        <select value={s.runMode}
          onChange={(e) => {
            const runMode = e.target.value as Settings["runMode"];
            set({ runMode, runValue: VALUES[runMode][VALUES[runMode].length - 1] });
          }}>
          <option value="time">time</option>
          <option value="words">words</option>
        </select>
      </label>
      <label>{s.runMode === "time" ? "seconds" : "words"}
        <select value={s.runValue} onChange={(e) => set({ runValue: Number(e.target.value) })}>
          {VALUES[s.runMode].map((v) => <option key={v} value={v}>{v}</option>)}
        </select>
      </label>
      <button type="submit" disabled={running}>Start</button>
    </form>
  );
}
