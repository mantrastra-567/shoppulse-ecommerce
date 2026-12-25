import { useEffect, useRef, useState } from "react";
import { Link, useNavigate, useParams } from "react-router-dom";
import { ArrowLeft, CheckCircle, Loader2, ShoppingCart, Star } from "lucide-react";
import api, { resolveMediaUrl, uploadImage } from "../api";

const FALLBACK_SVG = "data:image/svg+xml;utf8," + encodeURIComponent('<svg xmlns="http://www.w3.org/2000/svg" width="640" height="360"><rect width="640" height="360" fill="#18181b"/><text x="320" y="185" text-anchor="middle" fill="#71717a" font-family="sans-serif" font-size="18">ShopPulse</text></svg>');

const formatPrice = (price) => {
  const n = Number(price ?? 0);
  return n === 0 ? "Free" : `$${n.toFixed(2)}`;
};

const handleImgError = (e) => {
  e.currentTarget.onerror = null;
  e.currentTarget.src = FALLBACK_SVG;
};

export default function DetailPage({ user, cart, setCart }) {
  const { id } = useParams();
  const navigate = useNavigate();
  const [item, setItem] = useState(null);
  const [activeImage, setActiveImage] = useState("");
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [variant, setVariant] = useState("");
  const [quantity, setQuantity] = useState(1);
  const [shippingAddress, setShippingAddress] = useState("221B Residency Road, Bengaluru");
  const [notes, setNotes] = useState("");
  const [attachFile, setAttachFile] = useState(null);
  const fileInputRef = useRef(null);
  const [submitting, setSubmitting] = useState(false);
  const [successMsg, setSuccessMsg] = useState("");

  useEffect(() => {
    let active = true;
    setLoading(true);
    setError("");
    setSuccessMsg("");
    setQuantity(1);
    setNotes("");
    setAttachFile(null);
    if (fileInputRef.current) fileInputRef.current.value = "";

    api.get(`/products/${id}`)
      .then((r) => {
        if (!active) return;
        const doc = r.data?.data;
        setItem(doc);
        setActiveImage(doc?.gallery?.[0] || doc?.imageUrl || "");
        if (doc?.variants?.length) {
          setVariant(doc.variants[0].label);
        } else {
          setVariant("Standard");
        }
      })
      .catch((err) => {
        if (!active) return;
        setItem(null);
        setError(err.response?.data?.error || "Item not found");
      })
      .finally(() => {
        if (active) setLoading(false);
      });

    return () => { active = false; };
  }, [id]);

  if (loading) return <div className="flex justify-center py-20"><Loader2 className="h-7 w-7 animate-spin text-zinc-400" /></div>;
  if (!item) {
    return (
      <div className="mx-auto max-w-3xl px-4 py-12 text-center">
        <p className="text-red-400">{error || "Not found"}</p>
        <Link to="/" className="mt-4 inline-block text-sm underline">Back to Products</Link>
      </div>
    );
  }

  const selectedVariant = item.variants?.find((v) => v.label === variant);
  const activePrice = selectedVariant ? Number(selectedVariant.price) : Number(item.price ?? 0);
  const availableStock = selectedVariant
    ? Math.min(Number(item.capacity ?? 0), Number(selectedVariant.stock ?? item.capacity ?? 0))
    : Number(item.capacity ?? 0);
  const isExpired = item.status === "expired" || (item.expiresAt && new Date(item.expiresAt).getTime() < Date.now());
  const isUnavailable = item.status === "inactive" || item.status === "archived" || item.status === "draft";
  const isOutOfStock = availableStock <= 0;
  const qtyNum = Math.floor(Number(quantity));
  const orderTotal = Number.isFinite(qtyNum) && qtyNum > 0 ? activePrice * qtyNum : 0;

  const validateQuantity = () => {
    if (!Number.isInteger(qtyNum) || qtyNum < 1) {
      setError("Quantity must be at least 1.");
      return false;
    }
    if (qtyNum > availableStock) {
      setError(`Only ${availableStock} unit(s) available for this selection.`);
      return false;
    }
    return true;
  };

  const handleAction = async (e) => {
    e.preventDefault();
    if (submitting) return;
    if (!user) {
      navigate("/login");
      return;
    }
    setError("");
    setSuccessMsg("");
    if (isExpired || isUnavailable) {
      setError("This product is expired or currently unavailable.");
      return;
    }
    if (isOutOfStock) {
      setError("This product is currently out of stock.");
      return;
    }
    if (!validateQuantity()) return;
    if (!shippingAddress.trim()) {
      setError("Please enter a shipping address.");
      return;
    }

    setSubmitting(true);
    try {
      let attachmentUrl = "";
      if (attachFile) {
        attachmentUrl = await uploadImage(attachFile);
      }
      const payload = {
        targetId: item._id,
        variantLabel: selectedVariant ? selectedVariant.label : variant,
        quantity: qtyNum,
        shippingAddress: shippingAddress.trim(),
        notes: notes.trim(),
        attachmentUrl,
      };
      const res = await api.post("/orders", payload);
      setSuccessMsg(`Confirmed! Reference: ${res.data?.data?.referenceCode}`);
      // Update displayed stock immediately to reflect placed order.
      setItem((prev) => {
        if (!prev) return prev;
        return {
          ...prev,
          capacity: Math.max(0, Number(prev.capacity ?? 0) - qtyNum),
          variants: prev.variants?.map((v) =>
            v.label === payload.variantLabel ? { ...v, stock: Math.max(0, Number(v.stock ?? 0) - qtyNum) } : v
          ),
        };
      });
      setQuantity(1);
      setNotes("");
      setAttachFile(null);
      if (fileInputRef.current) fileInputRef.current.value = "";
    } catch (err) {
      setError(err.response?.data?.error || "Order failed. Please try again.");
    } finally {
      setSubmitting(false);
    }
  };

  const handleAddToCart = () => {
    setError("");
    setSuccessMsg("");
    if (isExpired || isUnavailable) {
      setError("This product is expired or currently unavailable.");
      return;
    }
    if (isOutOfStock) {
      setError("This product is currently out of stock.");
      return;
    }
    if (!validateQuantity()) return;

    const chosenLabel = selectedVariant ? selectedVariant.label : variant;
    const currentCart = Array.isArray(cart) ? cart : [];
    const idx = currentCart.findIndex((c) => c.targetId === item._id && c.variantLabel === chosenLabel);
    if (idx >= 0) {
      const existingQty = Number(currentCart[idx].quantity || 0);
      const nextQty = Math.min(availableStock, existingQty + qtyNum);
      if (nextQty === existingQty) {
        setError(`You already have the maximum available stock (${availableStock}) in your cart.`);
        return;
      }
      const nextCart = currentCart.map((c, i) =>
        i === idx ? { ...c, quantity: nextQty, unitPrice: activePrice, maxStock: availableStock } : c
      );
      setCart(nextCart);
      setSuccessMsg(
        nextQty < existingQty + qtyNum
          ? `Updated cart to max available stock (${availableStock}).`
          : "Updated cart quantity"
      );
      return;
    }

    setCart([
      ...currentCart,
      {
        targetId: item._id,
        title: item.title,
        variantLabel: chosenLabel,
        unitPrice: activePrice,
        quantity: qtyNum,
        maxStock: availableStock,
      },
    ]);
    setSuccessMsg("Added to cart");
  };

  return (
    <div className="mx-auto max-w-5xl px-4 py-8 space-y-6">
      <Link to="/" className="inline-flex items-center gap-1.5 text-sm text-zinc-400 hover:text-white">
        <ArrowLeft className="h-4 w-4" /> Back to Products
      </Link>

      <div className="grid grid-cols-1 gap-8 md:grid-cols-2">
        <div className="space-y-4">
          <img
            src={resolveMediaUrl(activeImage || item.imageUrl) || FALLBACK_SVG}
            onError={handleImgError}
            alt={item.title}
            className="w-full rounded-md border border-zinc-800 object-cover aspect-video bg-zinc-900"
          />
          {item.gallery?.length > 1 && (
            <div className="grid grid-cols-3 gap-2">
              {item.gallery.map((g, i) => (
                <button
                  key={i}
                  type="button"
                  onClick={() => setActiveImage(g)}
                  className={`overflow-hidden rounded-sm border ${activeImage === g ? "border-white" : "border-zinc-800 opacity-75 hover:opacity-100"}`}
                >
                  <img
                    src={resolveMediaUrl(g) || FALLBACK_SVG}
                    onError={handleImgError}
                    alt={`Preview ${i + 1}`}
                    className="h-16 w-full object-cover"
                  />
                </button>
              ))}
            </div>
          )}
        </div>

        <div className="space-y-5 rounded-md border border-zinc-800 bg-zinc-900/50 p-6">
          <div>
            <div className="flex items-center justify-between text-xs text-zinc-400 mb-2">
              <div className="flex items-center gap-2">
                <span className="rounded-sm bg-zinc-800 px-2 py-0.5">{item.category}</span>
                {isExpired && <span className="rounded-sm bg-red-600/80 px-2 py-0.5 text-white">Expired</span>}
                {!isExpired && isOutOfStock && <span className="rounded-sm bg-amber-600 px-2 py-0.5 text-white">Out of Stock</span>}
              </div>
              <span className="inline-flex items-center gap-1 text-amber-400">
                <Star className="h-3.5 w-3.5 fill-amber-400" /> {Number(item.rating || 0).toFixed(1)} ({item.ratingCount || 0})
              </span>
            </div>
            <h1 className="text-2xl font-bold text-white">{item.title}</h1>
            <p className="mt-2 text-sm text-zinc-300">{item.description}</p>
          </div>

          <div className="flex items-baseline justify-between border-y border-zinc-800 py-3">
            <span className={`text-2xl font-bold ${activePrice === 0 ? "text-emerald-400" : "text-white"}`}>
              {formatPrice(activePrice)}
            </span>
            <span className="text-xs text-zinc-400">
              Stock: <strong className={availableStock === 0 ? "text-amber-400" : "text-zinc-200"}>{availableStock}</strong>
            </span>
          </div>

          {error && <div role="alert" className="rounded-sm border border-red-500/30 bg-red-500/10 p-3 text-xs text-red-300">{error}</div>}
          {successMsg && (
            <div className="flex items-center justify-between rounded-sm border border-emerald-500/30 bg-emerald-500/10 p-3 text-xs text-emerald-300">
              <span className="inline-flex items-center gap-1.5"><CheckCircle className="h-4 w-4" /> {successMsg}</span>
              <Link to="/dashboard" className="underline">View Orders</Link>
            </div>
          )}

          <form onSubmit={handleAction} className="space-y-4">
            {item.variants?.length > 0 && (
              <div>
                <label className="block text-xs font-medium text-zinc-400 mb-1">Variant</label>
                <div className="flex flex-wrap gap-2">
                  {item.variants.map((v) => {
                    const vStock = Math.min(Number(item.capacity ?? 0), Number(v.stock ?? item.capacity ?? 0));
                    return (
                      <button
                        key={v.id || v.label}
                        type="button"
                        onClick={() => {
                          setVariant(v.label);
                          setError("");
                          if (qtyNum > vStock && vStock > 0) setQuantity(vStock);
                        }}
                        className={`rounded-sm border px-3 py-1.5 text-xs font-medium ${variant === v.label ? "border-white text-white bg-zinc-800" : "border-zinc-800 text-zinc-400 hover:border-zinc-600"}`}
                      >
                        {v.label} ({formatPrice(v.price)}) {vStock <= 0 ? "· Sold out" : ""}
                      </button>
                    );
                  })}
                </div>
              </div>
            )}

            <div className="grid grid-cols-2 gap-3 items-end">
              <div>
                <label className="block text-xs font-medium text-zinc-400 mb-1">Quantity</label>
                <input
                  type="number"
                  min="1"
                  max={Math.max(1, availableStock)}
                  step="1"
                  value={quantity}
                  disabled={isOutOfStock || isExpired || isUnavailable}
                  onChange={(e) => setQuantity(e.target.value)}
                  className="w-full rounded-sm border border-zinc-800 bg-zinc-950 px-3 py-2 text-sm text-white disabled:opacity-50"
                />
              </div>
              <div className="rounded-sm border border-zinc-800 bg-zinc-950 px-3 py-2 text-sm flex justify-between items-center">
                <span className="text-xs text-zinc-400">Total</span>
                <span className="font-semibold text-white">{formatPrice(orderTotal)}</span>
              </div>
            </div>

            <div>
              <label className="block text-xs font-medium text-zinc-400 mb-1">Shipping Address</label>
              <input
                value={shippingAddress}
                onChange={(e) => setShippingAddress(e.target.value)}
                required
                className="w-full rounded-sm border border-zinc-800 bg-zinc-950 px-3 py-2 text-sm text-white"
              />
            </div>

            <div>
              <label className="block text-xs font-medium text-zinc-400 mb-1">Notes / Preferences (Optional)</label>
              <input
                value={notes}
                onChange={(e) => setNotes(e.target.value)}
                placeholder="Add notes..."
                className="w-full rounded-sm border border-zinc-800 bg-zinc-950 px-3 py-2 text-sm text-white"
              />
            </div>

            <div>
              <label className="block text-xs font-medium text-zinc-400 mb-1">Attachment Image (Optional)</label>
              <input ref={fileInputRef} type="file" accept="image/*" onChange={(e) => setAttachFile(e.target.files?.[0] || null)} className="text-xs text-zinc-400" />
            </div>

            <div className="flex flex-wrap gap-3 pt-2">
              <button
                type="button"
                onClick={handleAddToCart}
                disabled={isOutOfStock || isExpired || isUnavailable}
                className="inline-flex flex-1 items-center justify-center gap-1.5 rounded-sm border border-zinc-700 px-4 py-2.5 text-sm font-medium text-white hover:bg-zinc-800 disabled:opacity-50 disabled:cursor-not-allowed"
              >
                <ShoppingCart className="h-4 w-4" /> Add to Cart
              </button>
              <button
                type="submit"
                disabled={submitting || isOutOfStock || isExpired || isUnavailable}
                className="inline-flex flex-1 items-center justify-center gap-2 rounded-sm px-4 py-2.5 text-sm font-semibold text-white disabled:opacity-50 disabled:cursor-not-allowed"
                style={{ backgroundColor: "#e11d48" }}
              >
                {submitting ? "Processing..." : isExpired ? "Expired" : isOutOfStock ? "Out of Stock" : "Confirm Order"}
              </button>
            </div>
          </form>
        </div>
      </div>
    </div>
  );
}
