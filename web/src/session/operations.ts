import type { Call, Operation } from "../connection/contracts";
export const names: Record<Operation, string> = {
  write: "Write",
  read: "Read",
  shell: "Command",
  wait: "Wait",
  search: "Search",
  agent: "Agent",
  mcp: "MCP",
  unsupported: "Unsupported tool",
  build: "Build",
  test: "Test",
};

// An absent field does not apply to this operation. Unknown means the
// field matters, but the trace cannot establish its value.
export function callOutcome(call: Call) {
  if (call.disputed)
    return { result: "Disputed", exit: "Disputed", effect: "Disputed" };
  const result =
    {
      ok: "Returned",
      error: "Tool error",
      denied: "Denied",
      interrupted: "Interrupted",
    }[call.tool_response] ?? "Unknown";
  const denied = call.tool_response === "denied";
  const processExpected =
    call.operation === "shell" ||
    call.has_wait ||
    call.process === "last_seen_running";
  const exit =
    call.exit != null
      ? "Exit " + call.exit
      : processExpected && !denied
        ? "Unknown"
        : undefined;
  const effect =
    { passed: "Passed", failed: "Failed", wrong_target: "Wrong target" }[
      call.effect_check
    ] ?? (call.operation === "write" && !denied ? "Unknown" : undefined);
  return { result, exit, effect };
}
