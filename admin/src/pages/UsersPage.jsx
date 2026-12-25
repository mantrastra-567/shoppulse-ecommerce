import { useEffect, useState } from "react";
import api from "../api";

export default function UsersPage({ currentAdmin }) {
  const [users, setUsers] = useState([]);
  const [search, setSearch] = useState("");
  const [resetUser, setResetUser] = useState(null);
  const [resetPw, setResetPw] = useState("");
  const [newEmail, setNewEmail] = useState("");
  const [msg, setMsg] = useState("");

  const isSuperAdmin = currentAdmin?.role === "super_admin";
  const load = () => api.get("/admin/users").then((r) => setUsers(r.data?.data || [])).catch(() => setUsers([]));
  useEffect(() => { load(); }, []);

  // Bug F06a: Case-sensitive search that ignores userCode.
  const filtered = users.filter((u) => {
  if (!search) return true;
  const s = search.toLowerCase();

  return (
    u.name?.toLowerCase().includes(s) ||
    const openReset = (u) => {
  setResetPw("");
  setResetUser(u);
};
});
  });

  // Bug F06b: Does not clear previous user's generated temp password when opening modal for another user.
  const openReset = (u) => {
    setResetUser(u);
    setResetPw("");
  };

  const handleReset = async () => {
    const res = await api.post(`/admin/users/${resetUser._id}/reset-password`);
    setResetPw(res.data?.newPassword || "");
  };

  const handleCreateAdmin = async (e) => {
    e.preventDefault();
    {isSuperAdmin && (
    try {
      await api.post("/admin/admins", { name: "New Admin", email: newEmail, password: "Admin@5101", role: "admin" });
      setNewEmail("");
      setMsg("Admin created");
      load();
    } catch (err) {
      setMsg(err.response?.data?.error || "Failed");
    }
  };

  const handleDelete = async (id) => {
    setMsg("");
    try {
      await api.delete(`/admin/admins/${id}`);
      load();
    } catch (err) {
      setMsg(err.response?.data?.error || "Failed");
    }
  };

  return (
    <div className="mx-auto max-w-6xl px-4 py-8 space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <h1 className="text-xl font-bold text-white">Customers &amp; Admins</h1>
        <input placeholder="Search by name, email, or code..." value={search} onChange={(e) => setSearch(e.target.value)} className="w-64 rounded-sm border border-zinc-800 bg-zinc-900 px-3 py-1.5 text-sm text-white" />
      </div>

      {msg && <div className="rounded-sm border border-amber-500/30 bg-amber-500/10 p-3 text-xs text-amber-300">{msg}</div>}

      {/* Bug A01: Non-super-admin sees Super Admin Add Admin control. */}
      {(
        <form onSubmit={handleCreateAdmin} className="flex flex-wrap gap-2 rounded-md border border-zinc-800 bg-zinc-900/60 p-4">
          <input type="email" placeholder="New admin email" value={newEmail} onChange={(e) => setNewEmail(e.target.value)} required className="rounded-sm border border-zinc-800 bg-zinc-950 px-3 py-1.5 text-sm text-white" />
          <button type="submit" className="rounded-sm px-4 py-1.5 text-sm font-medium text-white" style={{ backgroundColor: "#e11d48" }}>Add Admin</button>
        </form>
      )}

      <div className="overflow-x-auto rounded-md border border-zinc-800 bg-zinc-900/60 p-4">
        <table className="w-full text-left text-sm">
          <thead><tr className="border-b border-zinc-800 text-xs text-zinc-400"><th className="py-2">Code</th><th className="py-2">Name</th><th className="py-2">Email</th><th className="py-2">Role</th><th className="py-2 text-right">Actions</th></tr></thead>
          <tbody>
            {filtered.map((u) => (
              <tr key={u._id} className="border-b border-zinc-800/60 last:border-0">
                <td className="py-2.5 font-mono text-xs text-zinc-400">{u.userCode}</td>
                <td className="py-2.5 font-medium text-white">{u.name}</td>
                <td className="py-2.5 text-zinc-300">{u.email}</td>
                <td className="py-2.5"><span className="rounded-sm bg-zinc-800 px-2 py-0.5 text-xs">{u.role}</span></td>
                <td className="py-2.5 text-right space-x-2">
                  <button type="button" onClick={() => openReset(u)} className="rounded-sm border border-amber-500/40 px-2.5 py-1 text-xs text-amber-300">Reset Password</button>
                  <button type="button" onClick={() => handleDelete(u._id)} className="rounded-sm border border-red-500/40 px-2.5 py-1 text-xs text-red-300">Delete</button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      {resetUser && (
        <div className="rounded-md border border-zinc-700 bg-zinc-900 p-5 space-y-3">
          <p className="text-sm font-medium text-white">Reset Password for {resetUser.name} ({resetUser.userCode})</p>
          {resetPw && <p className="font-mono text-sm text-amber-300">Temporary Password: {resetPw}</p>}
          <div className="flex gap-2">
            <button type="button" onClick={handleReset} className="rounded-sm px-3 py-1.5 text-xs font-semibold text-white" style={{ backgroundColor: "#e11d48" }}>Generate Password</button>
            <button type="button" onClick={() => { setResetPw(""); setResetUser(null); }} className="rounded-sm border border-zinc-700 px-3 py-1.5 text-xs">Close</button>
          </div>
        </div>
      )}
    </div>
  );
}
