import { useCallback, useEffect, useRef, useState } from "react";
import { Link } from "react-router-dom";
import { ArrowRight, RefreshCw, Search, Sparkles, Star } from "lucide-react";
import api, { resolveMediaUrl } from "../api";

const CATEGORIES = ["All", "Electronics", "Apparel", "Accessories", "Workspace", "Clearance"];
const FALLBACK_SVG = "data:image/svg+xml;utf8," + encodeURIComponent('<svg xmlns="http://www.w3.org/2000/svg" width="640" height="360"><rect width="640" height="360" fill="#18181b"/><text x="320" y="185" text-anchor="middle" fill="#71717a" font-family="sans-serif" font-size="18">ShopPulse Preview</text></svg>');

const formatPrice = (price) => {
  const n = Number(price ?? 0);
  return n === 0 ? "Free" : `$${n.toFixed(2)}`;
};

const handleImgError = (e) => {
  e.currentTarget.onerror = null;
  e.currentTarget.src = FALLBACK_SVG;
};

export default function HomePage() {
  const [items, setItems] = useState([]);
  const [trending, setTrending] = useState([]);
  const [category, setCategory] = useState("All");
  const [searchInput, setSearchInput] = useState("");
  const [activeSearch, setActiveSearch] = useState("");
  const [sort, setSort] = useState("newest");
  const [page, setPage] = useState(1);
  const [totalPages, setTotalPages] = useState(1);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const abortRef = useRef(null);
  const requestIdRef = useRef(0);

  const fetchCatalog = useCallback(async () => {
    if (abortRef.current) {
      abortRef.current.abort();
    }
    const controller = new AbortController();
    abortRef.current = controller;
    const reqId = ++requestIdRef.current;

    setLoading(true);
    setError("");
    try {
      const params = { page, limit: 9, sort };
      if (category !== "All") params.category = category;
      if (activeSearch) params.search = activeSearch;
      const res = await api.get("/products", { params, signal: controller.signal });
      if (reqId !== requestIdRef.current) return;
      const data = res.data?.data || {};
      setItems(data.items || []);
      setTotal(data.total || 0);
      setTotalPages(Math.max(1, data.totalPages || 1));
    } catch (err) {
      if (err.name === "CanceledError" || err.code === "ERR_CANCELED" || reqId !== requestIdRef.current) return;
      setError(err.response?.data?.error || "Could not load products. Ensure the backend API is running.");
    } finally {
      if (reqId === requestIdRef.current) {
        setLoading(false);
      }
    }
  }, [category, sort, page, activeSearch]);

  useEffect(() => {
    fetchCatalog();
    return () => {
      if (abortRef.current) abortRef.current.abort();
    };
  }, [fetchCatalog]);

  useEffect(() => {
    api.get("/products/trending").then((r) => setTrending(r.data?.data || [])).catch(() => {});
  }, []);

  const handleSearchSubmit = (e) => {
    e.preventDefault();
    const trimmed = searchInput.trim();
    if (page !== 1) setPage(1);
    if (trimmed === activeSearch && page === 1) {
      fetchCatalog();
    } else {
      setActiveSearch(trimmed);
    }
  };

  return (
    <div className="mx-auto max-w-6xl px-4 py-8 space-y-10">
      <section className="rounded-md border border-zinc-800 bg-gradient-to-br from-rose-950/30 via-zinc-950 to-black p-6 sm:p-10">
        <div className="inline-flex items-center gap-2 rounded-sm border border-white/10 bg-white/5 px-3 py-1 text-xs font-medium text-zinc-200 mb-4">
          <Sparkles className="h-3.5 w-3.5" style={{ color: "#e11d48" }} />
          Curated Tech, Apparel &amp; Gear Storefront
        </div>
        <h1 className="text-3xl sm:text-4xl font-bold tracking-tight text-white">ShopPulse Products</h1>
        <p className="mt-2 max-w-2xl text-sm sm:text-base text-zinc-300">
          Full-stack e-commerce storefront with variant selection, persistent shopping cart, simulated checkout, order history, and an admin inventory &amp; fulfillment portal.
        </p>
      </section>

      {trending.length > 0 && (
        <section className="space-y-3">
          <h2 className="text-sm font-semibold uppercase tracking-wider text-zinc-400">Popular Now</h2>
          <div className="grid grid-cols-1 gap-3 sm:grid-cols-3">
            {trending.slice(0, 3).map((t) => (
              <Link key={t._id} to={`/items/${t._id}`} className="flex items-center gap-3 rounded-md border border-zinc-800 bg-zinc-900/60 p-3 hover:border-zinc-600 transition">
                <img
                  src={resolveMediaUrl(t.imageUrl) || FALLBACK_SVG}
                  onError={handleImgError}
                  alt={t.title}
                  className="h-14 w-14 rounded-sm object-cover bg-zinc-800"
                />
                <div className="min-w-0 flex-1">
                  <p className="truncate text-sm font-semibold text-white">{t.title}</p>
                  <p className="text-xs text-zinc-400">{t.category} · {formatPrice(t.price)}</p>
                </div>
              </Link>
            ))}
          </div>
        </section>
      )}

      <section className="space-y-5">
        <div className="flex flex-col gap-3 md:flex-row md:items-center md:justify-between">
          <div className="flex flex-wrap gap-2">
            {CATEGORIES.map((c) => (
              <button
                key={c}
                type="button"
                onClick={() => { setCategory(c); setPage(1); }}
                className={`rounded-sm px-3.5 py-1.5 text-xs font-medium border transition ${category === c ? "border-transparent text-white" : "border-zinc-800 bg-zinc-900 text-zinc-300 hover:border-zinc-700"}`}
                style={category === c ? { backgroundColor: "#e11d48" } : undefined}
              >
                {c}
              </button>
            ))}
          </div>
          <div className="flex flex-wrap items-center gap-2">
            <form onSubmit={handleSearchSubmit} className="relative">
              <Search className="absolute left-2.5 top-1/2 h-4 w-4 -translate-y-1/2 text-zinc-500" />
              <input
                value={searchInput}
                onChange={(e) => {
                  const val = e.target.value;
                  setSearchInput(val);
                  if (val.trim() === "" && activeSearch !== "") {
                    setActiveSearch("");
                    setPage(1);
                  }
                }}
                placeholder="Search products..."
                className="rounded-sm border border-zinc-800 bg-zinc-900 py-1.5 pl-8 pr-3 text-sm text-white placeholder:text-zinc-500 focus:outline-none focus:border-zinc-600"
              />
            </form>
            <select
              value={sort}
              onChange={(e) => { setSort(e.target.value); setPage(1); }}
              className="rounded-sm border border-zinc-800 bg-zinc-900 px-3 py-1.5 text-sm text-zinc-200"
            >
              <option value="newest">Newest</option>
              <option value="price_asc">Price: Low to High</option>
              <option value="price_desc">Price: High to Low</option>
              <option value="rating">Top Rated</option>
            </select>
          </div>
        </div>

        {error && (
          <div className="flex items-center justify-between rounded-md border border-red-500/30 bg-red-500/10 p-4 text-sm text-red-300">
            <span>{error}</span>
            <button type="button" onClick={fetchCatalog} className="inline-flex items-center gap-1 rounded-sm border border-red-500/40 px-3 py-1 text-xs hover:bg-red-500/20">
              <RefreshCw className="h-3.5 w-3.5" /> Retry
            </button>
          </div>
        )}

        {loading ? (
          <div className="grid grid-cols-1 gap-5 sm:grid-cols-2 lg:grid-cols-3">
            {Array.from({ length: 6 }).map((_, i) => (
              <div key={i} className="h-72 animate-pulse rounded-md border border-zinc-800 bg-zinc-900/60" />
            ))}
          </div>
        ) : items.length === 0 ? (
          <div className="rounded-md border border-zinc-800 bg-zinc-900/40 p-12 text-center">
            <p className="text-base font-medium text-white">No products found</p>
            <p className="mt-1 text-sm text-zinc-400">Try clearing your search or choosing another category.</p>
          </div>
        ) : (
          <div className="grid grid-cols-1 gap-5 sm:grid-cols-2 lg:grid-cols-3">
            {items.map((item) => (
              <Link key={item._id} to={`/items/${item._id}`} className="group flex flex-col overflow-hidden rounded-md border border-zinc-800 bg-zinc-900/60 hover:border-zinc-600 transition">
                <div className="relative h-44 w-full overflow-hidden bg-zinc-900">
                  <img
                    src={resolveMediaUrl(item.imageUrl) || FALLBACK_SVG}
                    onError={handleImgError}
                    alt={item.title}
                    className="h-full w-full object-cover group-hover:scale-105 transition duration-300"
                  />
                  <span className="absolute left-3 top-3 rounded-sm bg-black/75 px-2 py-0.5 text-[11px] font-medium text-zinc-200">{item.category}</span>
                  {item.capacity === 0 && <span className="absolute right-3 top-3 rounded-sm bg-amber-600 px-2 py-0.5 text-[11px] font-semibold text-white">Out of Stock</span>}
                </div>
                <div className="flex flex-1 flex-col justify-between p-4 space-y-3">
                  <div>
                    <div className="flex items-start justify-between gap-2">
                      <h3 className="font-semibold text-white group-hover:underline line-clamp-1">{item.title}</h3>
                      <span className="inline-flex items-center gap-1 text-xs text-amber-400">
                        <Star className="h-3.5 w-3.5 fill-amber-400" />
                        {Number(item.rating || 0).toFixed(1)}
                      </span>
                    </div>
                    <p className="mt-1 text-xs text-zinc-400 line-clamp-2">{item.description}</p>
                  </div>
                  <div className="flex items-center justify-between border-t border-zinc-800/80 pt-3 text-sm">
                    <span className={`font-bold ${Number(item.price) === 0 ? "text-emerald-400" : "text-white"}`}>
                      {formatPrice(item.price)}
                    </span>
                    <span className="inline-flex items-center gap-1 text-xs font-medium" style={{ color: "#e11d48" }}>
                      View Details <ArrowRight className="h-3.5 w-3.5" />
                    </span>
                  </div>
                </div>
              </Link>
            ))}
          </div>
        )}

        {totalPages > 1 && (
          <div className="flex items-center justify-between border-t border-zinc-800 pt-4 text-sm text-zinc-400">
            <span>Showing page {page} of {totalPages} ({total} total)</span>
            <div className="flex gap-2">
              <button type="button" disabled={page <= 1} onClick={() => setPage((p) => p - 1)} className="rounded-sm border border-zinc-800 px-3 py-1 disabled:opacity-40 hover:bg-zinc-900">Previous</button>
              <button type="button" disabled={page >= totalPages} onClick={() => setPage((p) => p + 1)} className="rounded-sm border border-zinc-800 px-3 py-1 disabled:opacity-40 hover:bg-zinc-900">Next</button>
            </div>
          </div>
        )}
      </section>
    </div>
  );
}
