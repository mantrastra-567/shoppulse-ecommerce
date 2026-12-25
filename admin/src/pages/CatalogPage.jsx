import { useEffect, useRef, useState } from "react";
import api, { uploadImage } from "../api";

export default function CatalogPage() {
  const [stats, setStats] = useState({ items: 0, records: 0, users: 0 });
  const [items, setItems] = useState([]);
  const [title, setTitle] = useState("");
  const [category, setCategory] = useState("Electronics");
  const [price, setPrice] = useState("49");
  const [capacity, setCapacity] = useState("20");
  const [description, setDescription] = useState("");
  const [expiresAt, setExpiresAt] = useState("2027-06-01");
  const [file, setFile] = useState(null);
  const fileInputRef = useRef(null);
  const [editing, setEditing] = useState(null);
  const [submitting, setSubmitting] = useState(false);
  const [feedback, setFeedback] = useState({ type: "", text: "" });

  const load = async () => {
    try {
      const [sRes, iRes] = await Promise.all([
        api.get("/admin/stats"),
        api.get("/products?limit=100&includeExpired=true"),
      ]);
      setStats(sRes.data?.data || { items: 0, records: 0, users: 0 });
      setItems(iRes.data?.data?.items || []);
    } catch (err) {
      setFeedback({ type: "error", text: err.response?.data?.error || "Failed to load catalog data" });
    }
  };

  useEffect(() => {
    load();
  }, []);

  const handleCreate = async (e) => {
    e.preventDefault();
    if (submitting) return;
    setFeedback({ type: "", text: "" });
    const numPrice = Number(price);
    const numCap = Number(capacity);
    if (numPrice < 0 || numCap < 0 || !Number.isInteger(numCap)) {
      setFeedback({ type: "error", text: "Price must be >= 0 and stock must be a non-negative integer." });
      return;
    }
    setSubmitting(true);
    try {
      let imageUrl = "";
      if (file) imageUrl = await uploadImage(file);
      await api.post("/products", {
        title: title.trim(),
        subtitle: `${category} Collection`,
        description: description.trim() || `Managed ${category} offering`,
        category: category.trim(),
        price: numPrice,
        capacity: numCap,
        imageUrl,
      });
      setTitle("");
      setDescription("");
      setFile(null);
      if (fileInputRef.current) fileInputRef.current.value = "";
      setFeedback({ type: "success", text: "Created successfully" });
      await load();
    } catch (err) {
      setFeedback({ type: "error", text: err.response?.data?.error || "Create failed" });
    } finally {
      setSubmitting(false);
    }
  };

  const handleSaveEdit = async (e) => {
    e.preventDefault();
    if (!editing || submitting) return;
    setFeedback({ type: "", text: "" });
    const numPrice = Number(editing.price);
    const numCap = Number(editing.capacity);
    if (numPrice < 0 || numCap < 0 || !Number.isInteger(numCap)) {
      setFeedback({ type: "error", text: "Price must be >= 0 and stock must be a non-negative integer." });
      return;
    }
    let variantsPayload;
    if (Array.isArray(editing.variants) && editing.variants.length > 0) {
      variantsPayload = editing.variants.map((v, idx) => ({
        id: (v.id || `v${idx + 1}`).trim(),
        label: (v.label || "").trim(),
        price: Number(v.price),
        stock: Number(v.stock),
      }));
      for (const v of variantsPayload) {
        if (!v.label) {
          setFeedback({ type: "error", text: "Variant label cannot be empty." });
          return;
        }
        if (v.price < 0 || v.stock < 0 || !Number.isInteger(v.stock)) {
          setFeedback({ type: "error", text: "Variant price must be >= 0 and stock must be a non-negative integer." });
          return;
        }
      }
    }
    setSubmitting(true);
    try {
      const payload = {
        title: editing.title.trim(),
        category: editing.category.trim(),
        price: numPrice,
        capacity: numCap,
        description: editing.description,
        status: editing.status,
      };
      if (variantsPayload) payload.variants = variantsPayload;
      await api.put(`/products/${editing._id}`, payload);
      setEditing(null);
      setFeedback({ type: "success", text: "Saved changes" });
      await load();
    } catch (err) {
      setFeedback({ type: "error", text: err.response?.data?.error || "Failed to save changes" });
    } finally {
      setSubmitting(false);
    }
  };

  const handleUpdateDate = async (id) => {
    setFeedback({ type: "", text: "" });
    if (!expiresAt) {
      setFeedback({ type: "error", text: "Please select an expiry date first." });
      return;
    }
    try {
      await api.put(`/products/${id}`, { expiresAt, status: "active" });
      setFeedback({ type: "success", text: "Updated expiry date" });
      await load();
    } catch (err) {
      setFeedback({ type: "error", text: err.response?.data?.error || "Failed to update expiry date" });
    }
  };

  const handleDelete = async (id) => {
    setFeedback({ type: "", text: "" });
    try {
      await api.delete(`/products/${id}`);
      if (editing?._id === id) setEditing(null);
      setFeedback({ type: "success", text: "Deleted item" });
      await load();
    } catch (err) {
      setFeedback({ type: "error", text: err.response?.data?.error || "Failed to delete item" });
    }
  };

  return (
    <div className="mx-auto max-w-6xl px-4 py-8 space-y-8">
      <div className="grid grid-cols-1 gap-4 sm:grid-cols-3">
        <div className="rounded-md border border-zinc-800 bg-zinc-900/60 p-4"><p className="text-xs text-zinc-400">Active Products</p><p className="text-2xl font-bold text-white">{stats.items}</p></div>
        <div className="rounded-md border border-zinc-800 bg-zinc-900/60 p-4"><p className="text-xs text-zinc-400">Total Orders</p><p className="text-2xl font-bold text-white">{stats.records}</p></div>
        <div className="rounded-md border border-zinc-800 bg-zinc-900/60 p-4"><p className="text-xs text-zinc-400">Registered Users</p><p className="text-2xl font-bold text-white">{stats.users}</p></div>
      </div>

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

      <form onSubmit={handleCreate} className="rounded-md border border-zinc-800 bg-zinc-900/60 p-5 space-y-4">
        <h2 className="text-base font-semibold text-white">Add New Product</h2>
        <div className="grid grid-cols-1 gap-3 sm:grid-cols-4">
          <input placeholder="Title" value={title} onChange={(e) => setTitle(e.target.value)} required className="rounded-sm border border-zinc-800 bg-zinc-950 px-3 py-2 text-sm text-white" />
          <input placeholder="Category" value={category} onChange={(e) => setCategory(e.target.value)} required className="rounded-sm border border-zinc-800 bg-zinc-950 px-3 py-2 text-sm text-white" />
          <input type="number" min="0" step="0.01" placeholder="Price" value={price} onChange={(e) => setPrice(e.target.value)} required className="rounded-sm border border-zinc-800 bg-zinc-950 px-3 py-2 text-sm text-white" />
          <input type="number" min="0" step="1" placeholder="Stock" value={capacity} onChange={(e) => setCapacity(e.target.value)} required className="rounded-sm border border-zinc-800 bg-zinc-950 px-3 py-2 text-sm text-white" />
        </div>
        <input placeholder="Description (optional)" value={description} onChange={(e) => setDescription(e.target.value)} className="w-full rounded-sm border border-zinc-800 bg-zinc-950 px-3 py-2 text-sm text-white" />
        <div className="flex flex-wrap items-center justify-between gap-3">
          <input ref={fileInputRef} type="file" accept="image/*" onChange={(e) => setFile(e.target.files?.[0] || null)} className="text-xs text-zinc-400" />
          <button type="submit" disabled={submitting} className="rounded-sm px-4 py-2 text-sm font-semibold text-white disabled:opacity-50" style={{ backgroundColor: "#e11d48" }}>
            {submitting ? "Saving..." : "Create Product"}
          </button>
        </div>
      </form>

      {editing && (
        <form onSubmit={handleSaveEdit} className="rounded-md border border-zinc-700 bg-zinc-900 p-5 space-y-3">
          <h3 className="text-sm font-semibold text-white">Edit Product: {editing.title}</h3>
          <div className="grid grid-cols-1 gap-3 sm:grid-cols-5">
            <input value={editing.title} onChange={(e) => setEditing({ ...editing, title: e.target.value })} required className="rounded-sm border border-zinc-700 bg-zinc-950 px-3 py-1.5 text-sm text-white" />
            <input value={editing.category} onChange={(e) => setEditing({ ...editing, category: e.target.value })} required className="rounded-sm border border-zinc-700 bg-zinc-950 px-3 py-1.5 text-sm text-white" />
            <input type="number" min="0" step="0.01" value={editing.price} onChange={(e) => setEditing({ ...editing, price: e.target.value })} required className="rounded-sm border border-zinc-700 bg-zinc-950 px-3 py-1.5 text-sm text-white" />
            <input type="number" min="0" step="1" value={editing.capacity} onChange={(e) => setEditing({ ...editing, capacity: e.target.value })} required className="rounded-sm border border-zinc-700 bg-zinc-950 px-3 py-1.5 text-sm text-white" />
            <select value={editing.status || "active"} onChange={(e) => setEditing({ ...editing, status: e.target.value })} className="rounded-sm border border-zinc-700 bg-zinc-950 px-3 py-1.5 text-sm text-white">
              <option value="active">active</option>
              <option value="expired">expired</option>
              <option value="inactive">inactive</option>
              <option value="draft">draft</option>
              <option value="archived">archived</option>
            </select>
          </div>
          <input value={editing.description || ""} onChange={(e) => setEditing({ ...editing, description: e.target.value })} placeholder="Description" className="w-full rounded-sm border border-zinc-700 bg-zinc-950 px-3 py-1.5 text-sm text-white" />
          {Array.isArray(editing.variants) && editing.variants.length > 0 && (
            <div className="space-y-2 border-t border-zinc-800 pt-3">
              <p className="text-xs font-medium text-zinc-400">Variants (Label / Price / Stock)</p>
              {editing.variants.map((v, idx) => (
                <div key={v.id || idx} className="grid grid-cols-1 gap-2 sm:grid-cols-3">
                  <input
                    value={v.label}
                    onChange={(e) => {
                      const next = editing.variants.map((item, i) => (i === idx ? { ...item, label: e.target.value } : item));
                      setEditing({ ...editing, variants: next });
                    }}
                    placeholder="Variant label"
                    required
                    className="rounded-sm border border-zinc-700 bg-zinc-950 px-3 py-1.5 text-xs text-white"
                  />
                  <input
                    type="number"
                    min="0"
                    step="0.01"
                    value={v.price}
                    onChange={(e) => {
                      const next = editing.variants.map((item, i) => (i === idx ? { ...item, price: e.target.value } : item));
                      setEditing({ ...editing, variants: next });
                    }}
                    placeholder="Variant price"
                    required
                    className="rounded-sm border border-zinc-700 bg-zinc-950 px-3 py-1.5 text-xs text-white"
                  />
                  <input
                    type="number"
                    min="0"
                    step="1"
                    value={v.stock}
                    onChange={(e) => {
                      const next = editing.variants.map((item, i) => (i === idx ? { ...item, stock: e.target.value } : item));
                      setEditing({ ...editing, variants: next });
                    }}
                    placeholder="Variant stock"
                    required
                    className="rounded-sm border border-zinc-700 bg-zinc-950 px-3 py-1.5 text-xs text-white"
                  />
                </div>
              ))}
            </div>
          )}
          <div className="flex gap-2">
            <button type="submit" disabled={submitting} className="rounded-sm px-3 py-1.5 text-xs font-semibold text-white disabled:opacity-50" style={{ backgroundColor: "#e11d48" }}>Save Changes</button>
            <button type="button" onClick={() => setEditing(null)} className="rounded-sm border border-zinc-700 px-3 py-1.5 text-xs">Cancel</button>
          </div>
        </form>
      )}

      <div className="rounded-md border border-zinc-800 bg-zinc-900/60 p-5 space-y-3">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <h2 className="text-base font-semibold text-white">Manage Products ({items.length})</h2>
          <div className="flex items-center gap-2 text-xs">
            <span className="text-zinc-400">New Expiry Date:</span>
            <input type="date" value={expiresAt} onChange={(e) => setExpiresAt(e.target.value)} className="rounded-sm border border-zinc-800 bg-zinc-950 px-2 py-1 text-white" />
          </div>
        </div>
        <div className="overflow-x-auto">
          <table className="w-full text-left text-sm">
            <thead>
              <tr className="border-b border-zinc-800 text-xs text-zinc-400">
                <th className="py-2">Title</th>
                <th className="py-2">Category</th>
                <th className="py-2">Price</th>
                <th className="py-2">Stock</th>
                <th className="py-2">Status</th>
                <th className="py-2 text-right">Actions</th>
              </tr>
            </thead>
            <tbody>
              {items.map((it) => (
                <tr key={it._id} className="border-b border-zinc-800/60 last:border-0">
                  <td className="py-2.5 font-medium text-white">{it.title}</td>
                  <td className="py-2.5 text-zinc-400">{it.category}</td>
                  <td className="py-2.5">{Number(it.price) === 0 ? "Free" : `$${Number(it.price).toFixed(2)}`}</td>
                  <td className="py-2.5">{it.capacity}</td>
                  <td className="py-2.5"><span className="rounded-sm bg-zinc-800 px-2 py-0.5 text-xs">{it.status}</span></td>
                  <td className="py-2.5 text-right space-x-2 whitespace-nowrap">
                    <button
                      type="button"
                      onClick={() =>
                        setEditing({
                          ...it,
                          variants: Array.isArray(it.variants) ? it.variants.map((v) => ({ ...v })) : [],
                        })
                      }
                      className="rounded-sm border border-zinc-700 px-2.5 py-1 text-xs hover:bg-zinc-800"
                    >
                      Edit
                    </button>
                    <button type="button" onClick={() => handleUpdateDate(it._id)} className="rounded-sm border border-zinc-700 px-2.5 py-1 text-xs hover:bg-zinc-800">Update Date</button>
                    <button type="button" onClick={() => handleDelete(it._id)} className="rounded-sm border border-red-500/40 px-2.5 py-1 text-xs text-red-300 hover:bg-red-500/10">Delete</button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  );
}
