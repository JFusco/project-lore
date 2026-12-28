// Read the private launch key once, outside the render/Strict Mode cycle.
function launchKey() {
  if (location.protocol !== "http:") return;
  try {
    const key = location.hash.slice(1) || sessionStorage.getItem("lore-key");
    history.replaceState(null, "", location.pathname);
    if (key) sessionStorage.setItem("lore-key", key);
    return key;
  } catch {
    return;
  }
}
const key = launchKey();
export async function readLocal(
  path: "/api/recent" | "/api/health" | "/api/review",
  signal: AbortSignal,
  group?: number,
) {
  if (!key) throw Error();
  const response = await fetch(path, {
    headers: {
      Authorization: "Bearer " + key,
      ...(group !== undefined ? { "X-Lore-Draft": String(group) } : {}),
    },
    cache: "no-store",
    redirect: "error",
    signal: AbortSignal.any([signal, AbortSignal.timeout(10000)]),
  });
  if (!response.ok) throw Error();
  return response;
}

export function postDecision(group: number, body: string, signal: AbortSignal) {
  if (!key) throw Error();
  return fetch("/api/review", {
    method: "POST",
    headers: {
      Authorization: "Bearer " + key,
      "X-Lore-Draft": String(group),
      "Content-Type": "application/json",
    },
    cache: "no-store",
    redirect: "error",
    body,
    signal: AbortSignal.any([signal, AbortSignal.timeout(10000)]),
  });
}
