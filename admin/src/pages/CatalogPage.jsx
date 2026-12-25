import { useCallback, useEffect, useState } from "react";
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
  const [editing, setEditing] = useState(null);
  const [msg, setMsg] = useState("");

 const load = useCallback(async () => {
    const [sRes, iRes] = await Promise.all([
      api.get("/admin/stats"),
      api.get("/products?limit=60&includeExpired=true"),
    ]);
    setStats(sRes.data?.data || { items: 0, records: 0, users: 0 });
    setItems(iRes.data?.data?.items || []);
 }, []);

  useEffect(() => { load().catch(() => {}); }, [load]);
  const handleCreate = async (e) => {
    e.preventDefault();
    setMsg("");
    try {
      let imageUrl = "";
      if (file) imageUrl = await uploadImage(file);
      await api.post("/products", {
        title,
        subtitle: `${category} Collection`,
        description: description || `Managed ${category} offering`,
        category,
        price: Number(price),
        capacity: Number(capacity),
        imageUrl,
      });
      setTitle("");
      setDescription("");
      setFile(null);
      setMsg("Created successfully");
      load();
    await load();
      setMsg(err.response?.data?.error || "Create failed");
    }
  };

  const handleSaveEdit = async (e) => {
    e.preventDefault();
    if (!editing) return;
    await api.put(`/products/${editing._id}`, {
      title: editing.title,
      category: editing.category,
      price: Number(editing.price),
      capacity: Number(editing.capacity),
      description: editing.description,
      status: editing.status,
    });
    setEditing(null);
    setMsg("Saved changes");
    load();
  };

  const handleUpdateDate = async (id) => {
    await api.put(`/products/${id}`, { expiresAt, status: "active" });
    setMsg("Updated expiry date");
    load();
  };

  const handleDelete = async (id) => {
    await api.delete(`/products/${id}`);
    setMsg("Deleted item");
    load();
  };

  return (
    <div className="mx-auto max-w-6xl px-4 py-8 space-y-8">
      <div className="grid grid-cols-1 gap-4 sm:grid-cols-3">
        <div className="rounded-md border border-zinc-800 bg-zinc-900/60 p-4"><p className="text-xs text-zinc-400">Active Products</p><p className="text-2xl font-bold text-white">{stats.items}</p></div>
        <div className="rounded-md border border-zinc-800 bg-zinc-900/60 p-4"><p className="text-xs text-zinc-400">Total Orders</p><p className="text-2xl font-bold text-white">{stats.records}</p></div>
        <div className="rounded-md border border-zinc-800 bg-zinc-900/60 p-4"><p className="text-xs text-zinc-400">Registered Users</p><p className="text-2xl font-bold text-white">{stats.users}</p></div>
      </div>

      {msg && <div className="rounded-sm border border-amber-500/30 bg-amber-500/10 p-3 text-xs text-amber-300">{msg}</div>}

      <form onSubmit={handleCreate} className="rounded-md border border-zinc-800 bg-zinc-900/60 p-5 space-y-4">
        <h2 className="text-base font-semibold text-white">Add New Product</h2>
        <div className="grid grid-cols-1 gap-3 sm:grid-cols-4">
          <input placeholder="Title" value={title} onChange={(e) => setTitle(e.target.value)} required className="rounded-sm border border-zinc-800 bg-zinc-950 px-3 py-2 text-sm text-white" />
          <input placeholder="Category" value={category} onChange={(e) => setCategory(e.target.value)} className="rounded-sm border border-zinc-800 bg-zinc-950 px-3 py-2 text-sm text-white" />
          <input type="number" placeholder="Price" value={price} onChange={(e) => setPrice(e.target.value)} className="rounded-sm border border-zinc-800 bg-zinc-950 px-3 py-2 text-sm text-white" />
          <input type="number" placeholder="Stock" value={capacity} onChange={(e) => setCapacity(e.target.value)} className="rounded-sm border border-zinc-800 bg-zinc-950 px-3 py-2 text-sm text-white" />
        </div>
        <input placeholder="Description (optional)" value={description} onChange={(e) => setDescription(e.target.value)} className="w-full rounded-sm border border-zinc-800 bg-zinc-950 px-3 py-2 text-sm text-white" />
        <div className="flex flex-wrap items-center justify-between gap-3">
          <input type="file" accept="image/*" onChange={(e) => setFile(e.target.files?.[0] || null)} className="text-xs text-zinc-400" />
          <button type="submit" className="rounded-sm px-4 py-2 text-sm font-semibold text-white" style={{ backgroundColor: "#e11d48" }}>Create Product</button>
        </div>
      </form>

      {editing && (
        <form onSubmit={handleSaveEdit} className="rounded-md border border-zinc-700 bg-zinc-900 p-5 space-y-3">
          <h3 className="text-sm font-semibold text-white">Edit Product: {editing.title}</h3>
          <div className="grid grid-cols-1 gap-3 sm:grid-cols-4">
            <input value={editing.title} onChange={(e) => setEditing({ ...editing, title: e.target.value })} className="rounded-sm border border-zinc-700 bg-zinc-950 px-3 py-1.5 text-sm text-white" />
            <input value={editing.category} onChange={(e) => setEditing({ ...editing, category: e.target.value })} className="rounded-sm border border-zinc-700 bg-zinc-950 px-3 py-1.5 text-sm text-white" />
            <input type="number" value={editing.price} onChange={(e) => setEditing({ ...editing, price: e.target.value })} className="rounded-sm border border-zinc-700 bg-zinc-950 px-3 py-1.5 text-sm text-white" />
            <input type="number" value={editing.capacity} onChange={(e) => setEditing({ ...editing, capacity: e.target.value })} className="rounded-sm border border-zinc-700 bg-zinc-950 px-3 py-1.5 text-sm text-white" />
          </div>
          <div className="flex gap-2">
            <button type="submit" className="rounded-sm px-3 py-1.5 text-xs font-semibold text-white" style={{ backgroundColor: "#e11d48" }}>Save Changes</button>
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
            <thead><tr className="border-b border-zinc-800 text-xs text-zinc-400"><th className="py-2">Title</th><th className="py-2">Category</th><th className="py-2">Price</th><th className="py-2">Stock</th><th className="py-2">Status</th><th className="py-2 text-right">Actions</th></tr></thead>
            <tbody>
              {items.map((it) => (
                <tr key={it._id} className="border-b border-zinc-800/60 last:border-0">
                  <td className="py-2.5 font-medium text-white">{it.title}</td>
                  <td className="py-2.5 text-zinc-400">{it.category}</td>
                  <td className="py-2.5">${Number(it.price).toFixed(2)}</td>
                  <td className="py-2.5">{it.capacity}</td>
                  <td className="py-2.5"><span className="rounded-sm bg-zinc-800 px-2 py-0.5 text-xs">{it.status}</span></td>
                  <td className="py-2.5 text-right space-x-2">
                    <button type="button" onClick={() => setEditing(it)} className="rounded-sm border border-zinc-700 px-2.5 py-1 text-xs hover:bg-zinc-800">Edit</button>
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