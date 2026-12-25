import { useEffect, useState } from "react";
import api from "../api";

export default function UsersPage({ currentAdmin }) {
  const [users, setUsers] = useState([]);
  const [search, setSearch] = useState("");
  const [resetUser, setResetUser] = useState(null);
  const [resetPw, setResetPw] = useState("");
  const [resetting, setResetting] = useState(false);
  const [newName, setNewName] = useState("");
  const [newEmail, setNewEmail] = useState("");
  const [newPassword, setNewPassword] = useState("");
  const [creatingAdmin, setCreatingAdmin] = useState(false);
  const [feedback, setFeedback] = useState({ type: "", text: "" });

  const isSuperAdmin = currentAdmin?.role === "super_admin";
  const load = () =>
    api.get("/admin/users")
      .then((r) => setUsers(r.data?.data || []))
      .catch(() => {
        setUsers([]);
        setFeedback({ type: "error", text: "Failed to load users" });
      });

  useEffect(() => {
    load();
  }, []);

  const query = search.trim().toLowerCase();
  const filtered = users.filter((u) => {
    if (!query) return true;
    return (
      u.name?.toLowerCase().includes(query) ||
      u.email?.toLowerCase().includes(query) ||
      u.userCode?.toLowerCase().includes(query)
    );
  });

  const openReset = (u) => {
    setResetPw("");
    setResetUser(u);
    setFeedback({ type: "", text: "" });
  };

  const handleReset = async () => {
    if (!resetUser || resetting) return;
    setResetting(true);
    setFeedback({ type: "", text: "" });
    try {
      const res = await api.post(`/admin/users/${resetUser._id}/reset-password`);
      setResetPw(res.data?.newPassword || "");
    } catch (err) {
      setFeedback({ type: "error", text: err.response?.data?.error || "Password reset failed" });
    } finally {
      setResetting(false);
    }
  };

  const handleCreateAdmin = async (e) => {
    e.preventDefault();
    if (creatingAdmin) return;
    setFeedback({ type: "", text: "" });
    setCreatingAdmin(true);
    try {
      await api.post("/admin/admins", {
        name: newName.trim(),
        email: newEmail.trim(),
        password: newPassword,
        role: "admin",
      });
      setNewName("");
      setNewEmail("");
      setNewPassword("");
      setFeedback({ type: "success", text: "Admin created" });
      await load();
    } catch (err) {
      setFeedback({ type: "error", text: err.response?.data?.error || "Failed to create admin" });
    } finally {
      setCreatingAdmin(false);
    }
  };

  const handleDelete = async (id) => {
    setFeedback({ type: "", text: "" });
    try {
      await api.delete(`/admin/admins/${id}`);
      setFeedback({ type: "success", text: "User deleted" });
      await load();
    } catch (err) {
      setFeedback({ type: "error", text: err.response?.data?.error || "Failed to delete user" });
    }
  };

  return (
    <div className="mx-auto max-w-6xl px-4 py-8 space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <h1 className="text-xl font-bold text-white">Customers &amp; Admins</h1>
        <input
          placeholder="Search by name, email, or code..."
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          className="w-64 rounded-sm border border-zinc-800 bg-zinc-900 px-3 py-1.5 text-sm text-white"
        />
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

      {isSuperAdmin && (
        <form onSubmit={handleCreateAdmin} className="flex flex-wrap gap-2 rounded-md border border-zinc-800 bg-zinc-900/60 p-4">
          <input
            type="text"
            placeholder="Admin name"
            value={newName}
            onChange={(e) => setNewName(e.target.value)}
            required
            className="rounded-sm border border-zinc-800 bg-zinc-950 px-3 py-1.5 text-sm text-white"
          />
          <input
            type="email"
            placeholder="New admin email"
            value={newEmail}
            onChange={(e) => setNewEmail(e.target.value)}
            required
            className="rounded-sm border border-zinc-800 bg-zinc-950 px-3 py-1.5 text-sm text-white"
          />
          <input
            type="password"
            placeholder="Strong password (8+ chars, A-z, 0-9, symbol)"
            value={newPassword}
            onChange={(e) => setNewPassword(e.target.value)}
            required
            className="w-72 rounded-sm border border-zinc-800 bg-zinc-950 px-3 py-1.5 text-sm text-white"
          />
          <button type="submit" disabled={creatingAdmin} className="rounded-sm px-4 py-1.5 text-sm font-medium text-white disabled:opacity-50" style={{ backgroundColor: "#e11d48" }}>
            {creatingAdmin ? "Adding..." : "Add Admin"}
          </button>
        </form>
      )}

      <div className="overflow-x-auto rounded-md border border-zinc-800 bg-zinc-900/60 p-4">
        <table className="w-full text-left text-sm">
          <thead>
            <tr className="border-b border-zinc-800 text-xs text-zinc-400">
              <th className="py-2">Code</th>
              <th className="py-2">Name</th>
              <th className="py-2">Email</th>
              <th className="py-2">Role</th>
              <th className="py-2 text-right">Actions</th>
            </tr>
          </thead>
          <tbody>
            {filtered.map((u) => (
              <tr key={u._id} className="border-b border-zinc-800/60 last:border-0">
                <td className="py-2.5 font-mono text-xs text-zinc-400">{u.userCode}</td>
                <td className="py-2.5 font-medium text-white">{u.name}</td>
                <td className="py-2.5 text-zinc-300">{u.email}</td>
                <td className="py-2.5"><span className="rounded-sm bg-zinc-800 px-2 py-0.5 text-xs">{u.role}</span></td>
                <td className="py-2.5 text-right space-x-2 whitespace-nowrap">
                  <button type="button" onClick={() => openReset(u)} className="rounded-sm border border-amber-500/40 px-2.5 py-1 text-xs text-amber-300">
                    Reset Password
                  </button>
                  {isSuperAdmin && u._id !== currentAdmin?._id && (
                    <button type="button" onClick={() => handleDelete(u._id)} className="rounded-sm border border-red-500/40 px-2.5 py-1 text-xs text-red-300">
                      Delete
                    </button>
                  )}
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
            <button
              type="button"
              disabled={resetting}
              onClick={handleReset}
              className="rounded-sm px-3 py-1.5 text-xs font-semibold text-white disabled:opacity-50"
              style={{ backgroundColor: "#e11d48" }}
            >
              {resetting ? "Generating..." : "Generate Password"}
            </button>
            <button type="button" onClick={() => { setResetPw(""); setResetUser(null); }} className="rounded-sm border border-zinc-700 px-3 py-1.5 text-xs">
              Close
            </button>
          </div>
        </div>
      )}
    </div>
  );
}
