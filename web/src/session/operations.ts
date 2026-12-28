import type { Operation } from "../connection/contracts";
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
