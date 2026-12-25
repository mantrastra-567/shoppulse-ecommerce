import { useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import api, { uploadImage } from "../api";

export default function RegisterPage() {
  const [name, setName] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [avatarFile, setAvatarFile] = useState(null);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const navigate = useNavigate();

  const handleSubmit = async (e) => {
    e.preventDefault();
    if (submitting) return;
    setError("");
    setNotice("");
    setSubmitting(true);
    try {
      let avatarUrl = "";
      if (avatarFile) {
        try {
          avatarUrl = await uploadImage(avatarFile);
        } catch {
          setNotice("Avatar upload failed; registering without a profile photo.");
        }
      }
      await api.post("/auth/register", {
        name: name.trim(),
        email: email.trim(),
        password,
        avatarUrl,
      });
      navigate("/login");
    } catch (err) {
      setError(err.response?.data?.error || "Registration failed");
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <div className="mx-auto max-w-md px-4 py-14">
      <div className="rounded-md border border-zinc-800 bg-zinc-900/60 p-6 space-y-5">
        <h1 className="text-2xl font-bold text-white">Create Account</h1>
        {error && (
          <div role="alert" className="rounded-sm border border-red-500/30 bg-red-500/10 p-3 text-xs text-red-300">
            {error}
          </div>
        )}
        {notice && (
          <div className="rounded-sm border border-amber-500/30 bg-amber-500/10 p-3 text-xs text-amber-300">
            {notice}
          </div>
        )}
        <form onSubmit={handleSubmit} className="space-y-4">
          <input
            placeholder="Full Name"
            value={name}
            onChange={(e) => setName(e.target.value)}
            required
            className="w-full rounded-sm border border-zinc-800 bg-zinc-950 px-3 py-2 text-sm text-white"
          />
          <input
            type="email"
            placeholder="Email"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            required
            className="w-full rounded-sm border border-zinc-800 bg-zinc-950 px-3 py-2 text-sm text-white"
          />
          <input
            type="password"
            placeholder="Strong password (8+ chars, A-Z, a-z, 0-9, symbol)"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            required
            className="w-full rounded-sm border border-zinc-800 bg-zinc-950 px-3 py-2 text-sm text-white"
          />
          <div>
            <label className="block text-xs text-zinc-400 mb-1">Profile Avatar (Optional)</label>
            <input
              type="file"
              accept="image/*"
              onChange={(e) => setAvatarFile(e.target.files?.[0] || null)}
              className="text-xs text-zinc-400"
            />
          </div>
          <button
            type="submit"
            disabled={submitting}
            className="w-full rounded-sm py-2.5 text-sm font-semibold text-white disabled:opacity-50"
            style={{ backgroundColor: "#e11d48" }}
          >
            {submitting ? "Creating account..." : "Register"}
          </button>
        </form>
        <p className="text-center text-xs text-zinc-400">
          Already registered?{" "}
          <Link to="/login" className="underline text-white">
            Sign In
          </Link>
        </p>
      </div>
    </div>
  );
}