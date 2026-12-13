import type { ReactNode } from "react";
import type { Entry } from "../types";

type Props = { entries: Entry[]; me?: number; action?: (e: Entry) => ReactNode };

export function Leaderboard({ entries, me, action }: Props) {
  if (entries.length === 0) return <p className="sub">no runs yet</p>;
  return (
    <table className="lb">
      <tbody>
        {entries.map((e, i) => (
          <tr key={e.playerId} className={e.playerId === me ? "me" : undefined}>
            <td>{i + 1}</td>
            <td>{e.pseudo}</td>
            <td>{Math.round(e.wpm)} wpm</td>
            <td>{Math.round(e.accuracy * 100)}%</td>
            {action && <td>{action(e)}</td>}
          </tr>
        ))}
      </tbody>
    </table>
  );
}
