import { useEffect, useState } from "react";
import { BrowserRouter, Link, Route, Routes, useNavigate } from "react-router-dom";
import { LogOut, Menu, ShoppingBag, User, X } from "lucide-react";
import HomePage from "./pages/HomePage";
import DetailPage from "./pages/DetailPage";
import DashboardPage from "./pages/DashboardPage";
import LoginPage from "./pages/LoginPage";
import RegisterPage from "./pages/RegisterPage";

function Navbar({ cartCount, user, onLogout }) {
  const [open, setOpen] = useState(false);

  return (
    <header className="sticky top-0 z-40 border-b border-zinc-800/80 bg-zinc-950/90 backdrop-blur">
      <div className="mx-auto flex max-w-6xl items-center justify-between px-4 py-3.5">
        <Link to="/" className="flex items-center gap-2.5 text-lg font-bold tracking-tight text-white">
          <span className="inline-block h-3 w-3 rounded-sm" style={{ backgroundColor: "#e11d48" }} />
          ShopPulse
        </Link>
        <nav className="hidden items-center gap-6 text-sm text-zinc-300 md:flex">
          <Link to="/" className="hover:text-white">
            Products
          </Link>
          <Link to="/dashboard" className="hover:text-white">
            My Orders
          </Link>
          <Link
            to="/dashboard"
            className="flex items-center gap-1.5 rounded-sm border border-zinc-800 px-2.5 py-1 hover:border-zinc-700"
          >
            <ShoppingBag className="h-4 w-4" />
            <span>Cart ({cartCount})</span>
          </Link>
          {user ? (
            <div className="flex items-center gap-3">
              <span className="text-xs text-zinc-400">
                <User className="mr-1 inline h-3.5 w-3.5" />
                {user.name}
              </span>
              <button
                type="button"
                onClick={onLogout}
                className="inline-flex items-center gap-1 rounded-sm border border-zinc-700 px-2.5 py-1 text-xs text-zinc-200 hover:bg-zinc-800"
              >
                <LogOut className="h-3.5 w-3.5" /> Logout
              </button>
            </div>
          ) : (
            <div className="flex items-center gap-2">
              <Link
                to="/login"
                className="rounded-sm border border-zinc-700 px-3 py-1.5 text-xs font-medium hover:bg-zinc-900"
              >
                Sign In
              </Link>
              <Link
                to="/register"
                className="rounded-sm px-3 py-1.5 text-xs font-medium text-white"
                style={{ backgroundColor: "#e11d48" }}
              >
                Register
              </Link>
            </div>
          )}
        </nav>
        <button
          type="button"
          onClick={() => setOpen((prev) => !prev)}
          className="rounded-sm border border-zinc-800 p-2 text-zinc-300 md:hidden"
          aria-label="Toggle Menu"
        >
          {open ? <X className="h-5 w-5" /> : <Menu className="h-5 w-5" />}
        </button>
      </div>
      {open && (
        <div className="border-t border-zinc-800 bg-zinc-950 px-4 py-3 space-y-2 text-sm md:hidden">
          <Link to="/" onClick={() => setOpen(false)} className="block py-1 text-zinc-200">
            Products
          </Link>
          <Link to="/dashboard" onClick={() => setOpen(false)} className="block py-1 text-zinc-200">
            My Orders
          </Link>
          <Link to="/dashboard" onClick={() => setOpen(false)} className="block py-1 text-zinc-200">
            Cart ({cartCount})
          </Link>
          {user ? (
            <button
              type="button"
              onClick={() => {
                setOpen(false);
                onLogout();
              }}
              className="block w-full text-left py-1 text-red-400"
            >
              Logout ({user.name})
            </button>
          ) : (
            <>
              <Link to="/login" onClick={() => setOpen(false)} className="block py-1 text-zinc-200">
                Sign In
              </Link>
              <Link to="/register" onClick={() => setOpen(false)} className="block py-1 text-zinc-200">
                Register
              </Link>
            </>
          )}
        </div>
      )}
    </header>
  );
}

function AppShell() {
  const [user, setUser] = useState(() => {
    try {
      return JSON.parse(localStorage.getItem("user") || "null");
    } catch {
      return null;
    }
  });
  const [cart, setCart] = useState(() => {
    try {
      return JSON.parse(localStorage.getItem("cart") || "[]");
    } catch {
      return [];
    }
  });
  const navigate = useNavigate();

  useEffect(() => {
    try {
      localStorage.setItem("cart", JSON.stringify(cart));
    } catch {
      // Ignore storage quota / restricted mode errors
    }
  }, [cart]);

  const handleLogin = (u, token) => {
    try {
      localStorage.setItem("token", token);
      localStorage.setItem("user", JSON.stringify(u));
    } catch {
      // Ignore storage errors
    }
    setUser(u);
  };

  const handleLogout = () => {
    try {
      localStorage.removeItem("token");
      localStorage.removeItem("user");
    } catch {
      // Ignore storage errors
    }
    setUser(null);
    navigate("/");
  };

  return (
    <div className="min-h-screen bg-zinc-950 text-zinc-100">
      <Navbar
        cartCount={cart.reduce((s, c) => s + (Number(c.quantity) || 1), 0)}
        user={user}
        onLogout={handleLogout}
      />
      <Routes>
        <Route path="/" element={<HomePage />} />
        <Route path="/products" element={<HomePage />} />
        <Route path="/items/:id" element={<DetailPage user={user} cart={cart} setCart={setCart} />} />
        <Route path="/dashboard" element={<DashboardPage user={user} cart={cart} setCart={setCart} />} />
        <Route path="/login" element={<LoginPage onLogin={handleLogin} />} />
        <Route path="/register" element={<RegisterPage />} />
        <Route path="*" element={<HomePage />} />
      </Routes>
    </div>
  );
}

export default function App() {
  return (
    <BrowserRouter>
      <AppShell />
    </BrowserRouter>
  );
}