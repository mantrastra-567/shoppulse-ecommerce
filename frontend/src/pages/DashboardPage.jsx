import { useCallback, useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { Loader2, Minus, Plus, Trash2, XCircle } from "lucide-react";
import api from "../api";

const formatPrice = (price) => {
  const n = Number(price ?? 0);
  return n === 0 ? "Free" : `$${n.toFixed(2)}`;
};

const CANCELLABLE_STATUSES = new Set(["pending", "confirmed"]);

export default function DashboardPage({ user, cart, setCart }) {
  const [records, setRecords] = useState([]);
  const [loading, setLoading] = useState(true);
  const [address, setAddress] = useState("221B Residency Road, Bengaluru");
  const [checkingOut, setCheckingOut] = useState(false);
  const [cancellingId, setCancellingId] = useState(null);
  const [feedback, setFeedback] = useState({ type: "", text: "" });

  const load = useCallback(() => {
    if (!user) {
      setLoading(false);
      return;
    }
    setLoading(true);
    api.get("/orders/my")
      .then((r) => setRecords(r.data?.data || []))
      .catch(() => setRecords([]))
      .finally(() => setLoading(false));
  }, [user]);

  useEffect(() => {
    load();
  }, [load]);

  const updateCartQty = (idx, delta) => {
    setCart((prev) =>
      prev.map((c, i) => {
        if (i !== idx) return c;
        const max = Number(c.maxStock) > 0 ? Number(c.maxStock) : 999;
        const nextQty = Math.min(max, Math.max(1, Number(c.quantity || 1) + delta));
        return { ...c, quantity: nextQty };
      })
    );
  };

  const handleCheckoutCart = async () => {
    if (checkingOut || cart.length === 0) return;
    if (!address.trim()) {
      setFeedback({ type: "error", text: "Please enter a shipping address before checking out." });
      return;
    }

    setCheckingOut(true);
    setFeedback({ type: "", text: "" });
    const remaining = [];
    const errors = [];
    let placedCount = 0;

    for (const item of cart) {
      try {
        await api.post("/orders", {
          targetId: item.targetId,
          variantLabel: item.variantLabel,
          quantity: Number(item.quantity),
          shippingAddress: address.trim(),
        });
        placedCount += 1;
      } catch (err) {
        remaining.push(item);
        const reason = err.response?.data?.error || "Order failed";
        errors.push(`${item.title} (${item.variantLabel}): ${reason}`);
      }
    }

    setCart(remaining);
    setCheckingOut(false);

    if (errors.length === 0) {
      setFeedback({ type: "success", text: `Successfully placed ${placedCount} order${placedCount === 1 ? "" : "s"} from your cart!` });
    } else if (placedCount > 0) {
      setFeedback({ type: "error", text: `Placed ${placedCount} order(s), but ${errors.length} failed: ${errors.join("; ")}` });
    } else {
      setFeedback({ type: "error", text: `Checkout failed: ${errors.join("; ")}` });
    }
    load();
  };

  const handleCancel = async (id) => {
    if (cancellingId) return;
    setCancellingId(id);
    setFeedback({ type: "", text: "" });
    try {
      await api.put(`/orders/${id}/cancel`);
      setFeedback({ type: "success", text: "Order cancelled and stock restored." });
      load();
    } catch (err) {
      setFeedback({ type: "error", text: err.response?.data?.error || "Could not cancel order." });
    } finally {
      setCancellingId(null);
    }
  };

  if (!user) {
    return (
      <div className="mx-auto max-w-3xl px-4 py-16 text-center space-y-4">
        <h1 className="text-2xl font-bold text-white">Sign in to view your Orders</h1>
        <Link to="/login" className="inline-block rounded-sm px-5 py-2.5 text-sm font-semibold text-white" style={{ backgroundColor: "#e11d48" }}>
          Go to Sign In
        </Link>
      </div>
    );
  }

  const cartSubtotal = cart.reduce((sum, c) => sum + Number(c.unitPrice || 0) * Number(c.quantity || 1), 0);

  return (
    <div className="mx-auto max-w-5xl px-4 py-8 space-y-8">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div>
          <h1 className="text-2xl font-bold text-white">My Orders &amp; Cart</h1>
          <p className="text-sm text-zinc-400">{user.name} · {user.userCode}</p>
        </div>
        <Link to="/" className="text-sm underline text-zinc-300">Continue Shopping</Link>
      </div>

      {feedback.text && (
        <div
          role={feedback.type === "error" ? "alert" : "status"}
          className={`rounded-sm border p-3 text-sm ${
            feedback.type === "error"
              ? "border-red-500/30 bg-red-500/10 text-red-300"
              : "border-emerald-500/30 bg-emerald-500/10 text-emerald-300"
          }`}
        >
          {feedback.text}
        </div>
      )}

      {cart.length > 0 && (
        <div className="rounded-md border border-zinc-800 bg-zinc-900/60 p-5 space-y-4">
          <div className="flex items-center justify-between">
            <h2 className="font-semibold text-white">Shopping Cart ({cart.length})</h2>
            <span className="text-sm font-semibold text-white">Subtotal: {formatPrice(cartSubtotal)}</span>
          </div>
          <div className="space-y-2">
            {cart.map((c, idx) => (
              <div key={`${c.targetId}-${c.variantLabel}-${idx}`} className="flex flex-wrap items-center justify-between gap-3 border-b border-zinc-800/60 pb-2 text-sm text-zinc-300">
                <div className="min-w-0 flex-1">
                  <span className="font-medium text-white">{c.title}</span>
                  <span className="ml-2 text-xs text-zinc-400">({c.variantLabel})</span>
                </div>
                <div className="flex items-center gap-2">
                  <button
                    type="button"
                    aria-label="Decrease quantity"
                    disabled={checkingOut || Number(c.quantity) <= 1}
                    onClick={() => updateCartQty(idx, -1)}
                    className="rounded-sm border border-zinc-700 p-1 hover:bg-zinc-800 disabled:opacity-40"
                  >
                    <Minus className="h-3.5 w-3.5" />
                  </button>
                  <span className="w-6 text-center text-xs font-medium">{c.quantity}</span>
                  <button
                    type="button"
                    aria-label="Increase quantity"
                    disabled={checkingOut || (Number(c.maxStock) > 0 && Number(c.quantity) >= Number(c.maxStock))}
                    onClick={() => updateCartQty(idx, 1)}
                    className="rounded-sm border border-zinc-700 p-1 hover:bg-zinc-800 disabled:opacity-40"
                  >
                    <Plus className="h-3.5 w-3.5" />
                  </button>
                </div>
                <div className="flex items-center gap-3">
                  <span className="w-16 text-right">{formatPrice(Number(c.unitPrice) * Number(c.quantity))}</span>
                  <button
                    type="button"
                    aria-label="Remove item"
                    disabled={checkingOut}
                    onClick={() => setCart(cart.filter((_, i) => i !== idx))}
                    className="text-zinc-500 hover:text-red-400 disabled:opacity-40"
                  >
                    <Trash2 className="h-4 w-4" />
                  </button>
                </div>
              </div>
            ))}
          </div>
          <div className="flex flex-wrap gap-3 items-center">
            <input
              value={address}
              onChange={(e) => setAddress(e.target.value)}
              placeholder="Shipping Address"
              className="flex-1 rounded-sm border border-zinc-800 bg-zinc-950 px-3 py-2 text-sm text-white"
            />
            <button
              type="button"
              disabled={checkingOut}
              onClick={handleCheckoutCart}
              className="rounded-sm px-4 py-2 text-sm font-semibold text-white disabled:opacity-50"
              style={{ backgroundColor: "#e11d48" }}
            >
              {checkingOut ? "Placing orders..." : "Checkout Cart"}
            </button>
          </div>
        </div>
      )}

      {loading ? (
        <div className="py-12 text-center"><Loader2 className="mx-auto h-6 w-6 animate-spin" /></div>
      ) : records.length === 0 ? (
        <div className="rounded-md border border-zinc-800 bg-zinc-900/40 p-10 text-center text-zinc-400">No orders placed yet.</div>
      ) : (
        <div className="space-y-4">
          {records.map((rec) => (
            <div key={rec._id} className="rounded-md border border-zinc-800 bg-zinc-900/60 p-5 flex flex-wrap items-center justify-between gap-3">
              <div>
                <span className="font-mono text-xs text-zinc-400">{rec.referenceCode}</span>
                <h3 className="text-base font-semibold text-white">{rec.targetTitle}</h3>
                <p className="text-xs text-zinc-400">
                  {rec.variantLabel || "Standard"} · Qty {rec.quantity} · Total {formatPrice(rec.totalPrice)}
                  {rec.shippingAddress ? ` · Ship to: ${rec.shippingAddress}` : ""}
                </p>
              </div>
              <div className="flex items-center gap-2">
                <span className="rounded-sm bg-zinc-800 px-2.5 py-1 text-xs font-medium capitalize text-zinc-200">{rec.status}</span>
                {CANCELLABLE_STATUSES.has(rec.status) && (
                  <button
                    type="button"
                    disabled={cancellingId === rec._id}
                    onClick={() => handleCancel(rec._id)}
                    className="inline-flex items-center gap-1 rounded-sm border border-red-500/40 px-2.5 py-1 text-xs text-red-300 hover:bg-red-500/10 disabled:opacity-50"
                  >
                    <XCircle className="h-3.5 w-3.5" /> {cancellingId === rec._id ? "Cancelling..." : "Cancel"}
                  </button>
                )}
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
