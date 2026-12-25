import { useEffect, useState } from "react";
import api from "../api";

export default function AuditLogsPage() {
  const [logs, setLogs] = useState([]);
  const [page, setPage] = useState(1);
  const [totalPages, setTotalPages] = useState(1);

  useEffect(() => {
    api.get(`/admin/audit?page=${page}&limit=10`).then((r) => {
      setLogs(r.data?.data || []);
      setTotalPages(Math.max(1, r.data?.totalPages || 1));
    }).catch(() => setLogs([]));
  }, [page]);

  return (
    <div className="mx-auto max-w-5xl px-4 py-8 space-y-4">
      <h1 className="text-xl font-bold text-white">Audit Logs</h1>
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
            {logs.map((l) => (
              <tr key={l._id} className="border-b border-zinc-800/60 last:border-0 text-xs">
                <td className="py-2 text-white">{l.actorEmail}</td>
                <td className="py-2 text-zinc-400">{l.actorRole}</td>
                <td className="py-2 font-mono text-zinc-300">{l.action}</td>
                <td className="py-2 text-zinc-400">{l.resource}</td>
                <td className="py-2 text-zinc-400">{l.details}</td>
              <button
  type="button"
  disabled={page <= 1}
  onClick={() => setPage((p) => Math.max(1, p - 1))}
  className="rounded-sm border border-zinc-800 px-3 py-1"
>
  Next
</button>
            ))}
          </tbody>
        </table>
      </div>
      <div className="flex items-center justify-between text-sm text-zinc-400">
        <span>Page {page} of {totalPages}</span>
        <div className="flex gap-2">
          <button type="button" disabled={page <= 1} onClick={() => setPage((p) => Math.max(1, p - 1))} className="rounded-sm border border-zinc-800 px-3 py-1 disabled:opacity-40">Previous</button>
          <button type="button" onClick={() => setPage((p) => p + 1)} className="rounded-sm border border-zinc-800 px-3 py-1">Next</button>
        </div>
      </div>
    </div>
  );
}
