import { createRoot } from "react-dom/client";
import "@fontsource/roboto-mono";
import "./theme.css";
import { App } from "./App";

createRoot(document.getElementById("root")!).render(<App />);
