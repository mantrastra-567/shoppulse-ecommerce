import { useEffect, useState } from "react";
import api from "../api";

const CANCELLABLE_STATUSES = new Set(["pending", "confirmed"]);
const SHIPPABLE_STATUSES = new Set(["pending", "confirmed"]);

export default function RecordsPage() {
  const [rows, setRows] = useState([]);
  const [feedback, setFeedback] = useState({ type: "", text: "" });
  const [updatingId, setUpdatingId] = useState(null);

  const load = () =>
    api.get("/admin/records")
      .then((r) => setRows(r.data?.data || []))
      .catch(() => {
        setRows([]);
        setFeedback({ type: "error", text: "Failed to load orders" });
      });

  useEffect(() => {
    load();
  }, []);

  const updateStatus = async (id, status) => {
    if (updatingId) return;
    setUpdatingId(id);
    setFeedback({ type: "", text: "" });
    try {
      await api.put(`/orders/${id}/status`, { status });
      setFeedback({ type: "success", text: `Updated status to ${status}` });
      await load();
    } catch (err) {
      setFeedback({ type: "error", text: err.response?.data?.error || "Status update failed" });
    } finally {
      setUpdatingId(null);
    }
  };

  return (
    <div className="mx-auto max-w-6xl px-4 py-8 space-y-5">
      <h1 className="text-xl font-bold text-white">Orders Management</h1>
      {feedback.text && (
        <div
          role={feedback.type === "error" ? "alert" : "status"}
          className={`rounded-sm border p-3 text-xs ${
            feedback.type === "error"
              ? "border-red-500/30 bg-red-500/10 text-red-300"
              : "border-emerald-500/30 bg-emerald-500/10 text-emerald-300"
          }`}
        >
          {feedback.text}
        </div>
      )}
      <div className="overflow-x-auto rounded-md border border-zinc-800 bg-zinc-900/60 p-4">
        <table className="w-full text-left text-sm">
          <thead>
            <tr className="border-b border-zinc-800 text-xs text-zinc-400">
              <th className="py-2">Ref</th>
              <th className="py-2">User</th>
              <th className="py-2">Product</th>
              <th className="py-2">Details</th>
              <th className="py-2">Status</th>
              <th className="py-2 text-right">Actions</th>
            </tr>
          </thead>
          <tbody>
            {rows.map((r) => (
              <tr key={r._id} className="border-b border-zinc-800/60 last:border-0">
                <td className="py-2.5 font-mono text-xs text-zinc-400">{r.referenceCode}</td>
                <td className="py-2.5">{r.userEmail}</td>
                <td className="py-2.5 font-medium text-white">{r.targetTitle}</td>
                <td className="py-2.5 text-xs text-zinc-300">
                  ${Number(r.totalPrice).toFixed(2)} · {r.variantLabel || "Standard"} × {r.quantity}
                  {r.shippingAddress ? <div className="text-zinc-500">{r.shippingAddress}</div> : null}
                </td>
                <td className="py-2.5"><span className="rounded-sm bg-zinc-800 px-2 py-0.5 text-xs capitalize">{r.status}</span></td>
                <td className="py-2.5 text-right space-x-2 whitespace-nowrap">
                  <button
                    type="button"
                    disabled={updatingId === r._id || !SHIPPABLE_STATUSES.has(r.status)}
                    onClick={() => updateStatus(r._id, "shipped")}
                    className="rounded-sm bg-emerald-600 px-2.5 py-1 text-xs text-white disabled:opacity-40"
                  >
                    Mark Shipped
                  </button>
                  {r.status === "shipped" && (
                    <button
                      type="button"
                      disabled={updatingId === r._id}
                      onClick={() => updateStatus(r._id, "delivered")}
                      className="rounded-sm bg-sky-600 px-2.5 py-1 text-xs text-white disabled:opacity-40"
                    >
                      Mark Delivered
                    </button>
                  )}
                  <button
                    type="button"
                    disabled={updatingId === r._id || !CANCELLABLE_STATUSES.has(r.status)}
                    onClick={() => updateStatus(r._id, "cancelled")}
                    className="rounded-sm bg-red-600 px-2.5 py-1 text-xs text-white disabled:opacity-40"
                  >
                    Cancel
                  </button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
