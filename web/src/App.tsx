import { useEffect, useState } from "react";
import { me } from "./api";
import type { Me } from "./api";
import { Admin } from "./pages/Admin";
import { Gate } from "./pages/Gate";
import { Play } from "./pages/Play";

export function App() {
  return location.pathname === "/admin" ? <Admin /> : <Site />;
}

function Site() {
  // undefined = loading, null = no site cookie yet
  const [user, setUser] = useState<Me | null | undefined>(undefined);
  const load = () => me().then(setUser, () => setUser(null));
  useEffect(() => {
    load();
  }, []);

  if (user === undefined) return null;
  if (!user?.pseudo) return <Gate needPassword={user === null} onDone={load} />;
  return <Play me={user.playerId} />;
}
