export type Settings = {
  lang: "fr" | "en"; uppercase: boolean; numbers: boolean; symbols: boolean; backtrack: boolean;
  content: "words" | "python"; roundSeconds: number;
  runMode: "time" | "words"; runValue: number; // time: 10|20|30, words: 10|25|50
};
export type RoundState = {
  id: number; number: number; settings: Settings;
  status: "none" | "running" | "finished"; endsAt: number; serverNow: number; // unix ms
};
export type Entry = { playerId: number; pseudo: string; wpm: number; accuracy: number };
export type WsMsg =
  | { type: "round"; round: RoundState }
  | { type: "leaderboard"; roundId: number; entries: Entry[] };
export type RunSubmit = {
  roundId: number; correctChars: number; typedChars: number;
  durationMs: number; cutByBell: boolean;
};
export type Word = { text: string; sep: " " | "\n"; indent: string };
