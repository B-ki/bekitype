import { useState } from "react";
import type { FormEvent } from "react";
import { join, login } from "../api";

type Props = { needPassword: boolean; onDone: () => void };

export function Gate({ needPassword, onDone }: Props) {
  const [step, setStep] = useState<"pw" | "pseudo">(needPassword ? "pw" : "pseudo");
  const [value, setValue] = useState("");
  const [err, setErr] = useState("");

  const submit = async (ev: FormEvent) => {
    ev.preventDefault();
    setErr("");
    try {
      if (step === "pw") {
        await login(value);
        setValue("");
        setStep("pseudo");
      } else {
        await join(value);
        onDone();
      }
    } catch (e) {
      setErr((e as Error).message);
    }
  };

  return (
    <form className="gate" onSubmit={submit}>
      <h1>keyrace</h1>
      <input
        key={step}
        autoFocus
        type={step === "pw" ? "password" : "text"}
        placeholder={step === "pw" ? "site password" : "pseudo"}
        maxLength={step === "pw" ? undefined : 20}
        value={value}
        onChange={(ev) => setValue(ev.target.value)}
      />
      <button>{step === "pw" ? "enter" : "join"}</button>
      {err && <p className="error">{err}</p>}
    </form>
  );
}
