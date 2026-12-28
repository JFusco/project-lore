import { Search } from "lucide-react";
export const initial = { text: "", agent: "", kind: "", page: 0 };
type Filters = typeof initial;
export function Controls({
  filters,
  clients,
  options,
  subject,
  trace,
  change,
}: {
  filters: Filters;
  clients: string[];
  options: string[];
  subject: string;
  trace: boolean;
  change: (f: Filters) => void;
}) {
  const name =
    subject === "Sessions"
      ? "Status"
      : subject === "Tool calls"
        ? "Tool"
        : "Event type";
  const list = (values: string[]) =>
    Array.from(new Set(values.filter(Boolean))).map((v) => (
      <option key={v}>{v}</option>
    ));
  return (
    <div className="filters">
      <label className="search">
        <Search size={16} aria-hidden />
        <input
          id="find"
          type="search"
          autoComplete="off"
          maxLength={100}
          aria-label={"Search " + subject}
          placeholder={"Find " + subject.toLowerCase()}
          value={filters.text}
          onChange={(e) =>
            change({ ...filters, text: e.target.value, page: 0 })
          }
        />
      </label>
      {!trace && (
        <select
          className="bui-select"
          id="agent"
          aria-label="Coding client"
          value={filters.agent}
          onChange={(e) =>
            change({ ...filters, agent: e.target.value, page: 0 })
          }
        >
          <option value="">All clients</option>
          {list([...clients, filters.agent])}
        </select>
      )}
      <select
        className="bui-select"
        id="filter"
        aria-label={name}
        value={filters.kind}
        onChange={(e) => change({ ...filters, kind: e.target.value, page: 0 })}
      >
        <option value="">
          {name === "Status"
            ? "All statuses"
            : subject === "Tool calls"
              ? "All tools"
              : "All types"}
        </option>
        {list([...options, filters.kind])}
      </select>
    </div>
  );
}
