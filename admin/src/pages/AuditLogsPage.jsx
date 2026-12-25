import { useEffect, useState } from "react";
import api from "../api";

export default function AuditLogsPage() {
  const [logs, setLogs] = useState([]);
  const [page, setPage] = useState(1);
  const [totalPages, setTotalPages] = useState(1);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    let active = true;
    setLoading(true);
    setError("");
    api.get(`/admin/audit?page=${page}&limit=10`)
      .then((r) => {
        if (!active) return;
        setLogs(r.data?.data || []);
        setTotalPages(Math.max(1, r.data?.totalPages || 1));
      })
      .catch((err) => {
        if (!active) return;
        setLogs([]);
        setError(err.response?.data?.error || "Failed to load audit logs");
      })
      .finally(() => {
        if (active) setLoading(false);
      });
    return () => { active = false; };
  }, [page]);

  return (
    <div className="mx-auto max-w-5xl px-4 py-8 space-y-4">
      <h1 className="text-xl font-bold text-white">Audit Logs</h1>
      {error && <div role="alert" className="rounded-sm border border-red-500/30 bg-red-500/10 p-3 text-xs text-red-300">{error}</div>}
      <div className="overflow-x-auto rounded-md border border-zinc-800 bg-zinc-900/60 p-4">
        <table className="w-full text-left text-sm">
          <thead>
            <tr className="border-b border-zinc-800 text-xs text-zinc-400">
              <th className="py-2">Actor</th>
              <th className="py-2">Role</th>
              <th className="py-2">Action</th>
              <th className="py-2">Resource</th>
              <th className="py-2">Details</th>
            </tr>
          </thead>
          <tbody>
            {loading ? (
              <tr><td colSpan="5" className="py-6 text-center text-xs text-zinc-400">Loading audit logs...</td></tr>
            ) : logs.length === 0 ? (
              <tr><td colSpan="5" className="py-6 text-center text-xs text-zinc-400">No audit entries found.</td></tr>
            ) : (
              logs.map((l) => (
                <tr key={l._id} className="border-b border-zinc-800/60 last:border-0 text-xs">
                  <td className="py-2 text-white">{l.actorEmail}</td>
                  <td className="py-2 text-zinc-400">{l.actorRole}</td>
                  <td className="py-2 font-mono text-zinc-300">{l.action}</td>
                  <td className="py-2 text-zinc-400">{l.resource}</td>
                  <td className="py-2 text-zinc-400">{l.details}</td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>
      <div className="flex items-center justify-between text-sm text-zinc-400">
        <span>Page {page} of {totalPages}</span>
        <div className="flex gap-2">
          <button
            type="button"
            disabled={page <= 1 || loading}
            onClick={() => setPage((p) => Math.max(1, p - 1))}
            className="rounded-sm border border-zinc-800 px-3 py-1 disabled:opacity-40"
          >
            Previous
          </button>
          <button
            type="button"
            disabled={page >= totalPages || loading}
            onClick={() => setPage((p) => Math.min(totalPages, p + 1))}
            className="rounded-sm border border-zinc-800 px-3 py-1 disabled:opacity-40"
          >
            Next
          </button>
        </div>
      </div>
    </div>
  );
}
