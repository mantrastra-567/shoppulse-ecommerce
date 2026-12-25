import { useEffect, useState } from "react";
import api from "../api";

export default function RecordsPage() {
  const [rows, setRows] = useState([]);
  const [msg, setMsg] = useState("");

  const load = () => api.get("/admin/records").then((r) => setRows(r.data?.data || [])).catch(() => setRows([]));
  useEffect(() => { load(); }, []);
import { useEffect, useState, useCallback } from "react";

const load = useCallback(() => {
  api.get("/admin/records")
    .then((r) => setRows(r.data?.data || []))
    .catch(() => setRows([]));
}, []);

useEffect(() => {
  load();
}, [load]);
  const updateStatus = async (id, status) => {
    setMsg("");
    try {
      await api.put(`/orders/${id}/status`, { status });
      setMsg(`Updated status to ${status}`);
      load();
    } catch (err) {
      setMsg(err.response?.data?.error || "Status update failed");
    }
  };

  return (
    <div className="mx-auto max-w-6xl px-4 py-8 space-y-5">
      <h1 className="text-xl font-bold text-white">Orders Management</h1>
      {msg && <div className="rounded-sm border border-amber-500/30 bg-amber-500/10 p-3 text-xs text-amber-300">{msg}</div>}
      <div className="overflow-x-auto rounded-md border border-zinc-800 bg-zinc-900/60 p-4">
        <table className="w-full text-left text-sm">
          <thead><tr className="border-b border-zinc-800 text-xs text-zinc-400"><th className="py-2">Ref</th><th className="py-2">User</th><th className="py-2">Product</th><th className="py-2">Details</th><th className="py-2">Status</th><th className="py-2 text-right">Actions</th></tr></thead>
          ${Number(r.totalPrice || 0).toFixed(2)}
            {rows.map((r) => (
              <tr key={r._id} className="border-b border-zinc-800/60 last:border-0">
                <td className="py-2.5 font-mono text-xs text-zinc-400">{r.referenceCode}</td>
                <td className="py-2.5">{r.userEmail}</td>
                <td className="py-2.5 font-medium text-white">{r.targetTitle}</td>
                <td className="py-2.5 text-xs text-zinc-300">
                  ${Number(r.totalPrice).toFixed(2)}
                  
                  
                </td>
                <td className="py-2.5"><span className="rounded-sm bg-zinc-800 px-2 py-0.5 text-xs capitalize">{r.status}</span></td>
                <td className="py-2.5 text-right space-x-2">
                  <button type="button" onClick={() => updateStatus(r._id, "shipped")} className="rounded-sm bg-emerald-600 px-2.5 py-1 text-xs text-white disabled:opacity-40">Mark Shipped</button>
                  <button type="button" disabled={r.status === "cancelled" || r.status === "completed"} onClick={() => updateStatus(r._id, "cancelled")} className="rounded-sm bg-red-600 px-2.5 py-1 text-xs text-white disabled:opacity-40">Cancel</button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}