import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { useRecent } from "./connection/useRecent";
import { Browser } from "./shell/Browser";
import "./styles/index.css";
function App() {
  const page = useRecent();
  return page ? (
    <Browser data={page} />
  ) : (
    <main className="blank" role="status">
      {page === undefined
        ? "Connecting…"
        : "Sessions unavailable. Check project approval and open the private link printed by lore ui."}
    </main>
  );
}
createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <App />
  </StrictMode>,
);
