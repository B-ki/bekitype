import type { Entry, RoundState, RunSubmit, Settings, WsMsg } from "./types";

export type Me = { playerId?: number; pseudo?: string; admin: boolean };
export type Player = { id: number; pseudo: string; hidden: boolean };

// serverNow - Date.now(), updated from every WS round message
export let clockOffset = 0;

async function call<T>(method: string, path: string, body?: unknown): Promise<T> {
  const r = await fetch(path, {
    method,
    headers: body === undefined ? undefined : { "Content-Type": "application/json" },
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  if (!r.ok) {
    const j = (await r.json().catch(() => null)) as { error?: string } | null;
    throw new Error(j?.error ?? `HTTP ${r.status}`);
  }
  return (r.status === 204 ? undefined : await r.json()) as T;
}

export const login = (password: string) => call<void>("POST", "/api/login", { password });
export const join = (pseudo: string) =>
  call<{ playerId: number; pseudo: string }>("POST", "/api/join", { pseudo });
export const me = () => call<Me>("GET", "/api/me");
export const getRound = () => call<RoundState>("GET", "/api/round");
export const getRounds = () => call<RoundState[]>("GET", "/api/rounds");
export const getLeaderboard = (id: number) => call<Entry[]>("GET", `/api/rounds/${id}/leaderboard`);
export const submitRun = (r: RunSubmit) =>
  call<{ wpm: number; accuracy: number }>("POST", "/api/runs", r);

export const adminLogin = (password: string) => call<void>("POST", "/api/admin/login", { password });
export const startRound = (s: Settings) => call<RoundState>("POST", "/api/admin/rounds", s);
export const stopRound = () => call<RoundState>("POST", "/api/admin/rounds/stop");
export const getPlayers = () => call<Player[]>("GET", "/api/admin/players");
export const hidePlayer = (id: number) => call<void>("POST", `/api/admin/players/${id}/hide`);
export const unhidePlayer = (id: number) => call<void>("POST", `/api/admin/players/${id}/unhide`);

export function connectWs(onMsg: (m: WsMsg) => void): () => void {
  let ws: WebSocket;
  let closed = false;
  let timer: ReturnType<typeof setTimeout> | undefined;
  let fails = 0;
  // A restarted server with a new secret invalidates cookies: back to the gate.
  const checkSession = () =>
    fetch("/api/me").then(
      async (r) => {
        if (r.status === 401 || (r.ok && !((await r.json()) as Me).pseudo)) location.reload();
      },
      () => {},
    );
  const open = () => {
    ws = new WebSocket(`${location.protocol === "https:" ? "wss" : "ws"}://${location.host}/ws`);
    ws.onopen = () => {
      fails = 0;
    };
    ws.onmessage = (ev) => {
      const m = JSON.parse(ev.data as string) as WsMsg;
      if (m.type === "round") clockOffset = m.round.serverNow - Date.now();
      onMsg(m);
    };
    ws.onclose = () => {
      if (closed) return;
      if (++fails >= 3) void checkSession();
      timer = setTimeout(open, 1000);
    };
  };
  open();
  return () => {
    closed = true;
    clearTimeout(timer);
    ws.close();
  };
}
