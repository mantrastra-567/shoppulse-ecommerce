import { useEffect, useRef, useState } from "react";
import { Link, useNavigate, useParams } from "react-router-dom";
import { ArrowLeft, Calendar, CheckCircle, Loader2, MapPin, ShoppingCart, Star } from "lucide-react";
import api, { resolveMediaUrl, uploadImage } from "../api";

const FALLBACK_SVG = "data:image/svg+xml;utf8," + encodeURIComponent('<svg xmlns="http://www.w3.org/2000/svg" width="640" height="360"><rect width="640" height="360" fill="#18181b"/><text x="320" y="185" text-anchor="middle" fill="#71717a" font-family="sans-serif" font-size="18">ShopPulse</text></svg>');

export default function DetailPage({ user, cart, setCart }) {
  const { id } = useParams();
  const navigate = useNavigate();
  const [item, setItem] = useState(null);
  const [activeImage, setActiveImage] = useState("");
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [variant, setVariant] = useState("Standard");
  const [quantity, setQuantity] = useState(1);
  const [guests, setGuests] = useState(2);
  const [checkIn, setCheckIn] = useState("2027-03-10");
  const [checkOut, setCheckOut] = useState("2027-03-13");
  const [slotTime, setSlotTime] = useState("09:30 AM");
  const [appointmentDate, setAppointmentDate] = useState("2027-02-15");
  const [shippingAddress, setShippingAddress] = useState("221B Residency Road, Bengaluru");
  const [resumeUrl, setResumeUrl] = useState("https://portfolio.demo.local/resume");
  const [notes, setNotes] = useState("");
  const [attachFile, setAttachFile] = useState(null);
  const [submitting, setSubmitting] = useState(false);
  const submittingRef = useRef(false);
  const [successMsg, setSuccessMsg] = useState("");

  useEffect(() => {
    setLoading(true);
    api.get(`/products/${id}`)
      .then((r) => {
        const doc = r.data?.data;
        setItem(doc);
        setActiveImage(doc?.gallery?.[0] || doc?.imageUrl || "");
        if (doc?.variants?.length) setVariant(doc.variants[0].label);
        if (doc?.slots?.length) setSlotTime(doc.slots[0]);
        if (doc?.scheduleDate) setAppointmentDate(doc.scheduleDate);
      })
      .catch((err) => setError(err.response?.data?.error || "Item not found"))
      .finally(() => setLoading(false));
  }, [id]);

  if (loading) return <div className="flex justify-center py-20"><Loader2 className="h-7 w-7 animate-spin text-zinc-400" /></div>;
  if (!item) return <div className="mx-auto max-w-3xl px-4 py-12 text-center"><p className="text-red-400">{error || "Not found"}</p><Link to="/" className="mt-4 inline-block text-sm underline">Back to Products</Link></div>;

  const selectedVariant = item.variants?.find((v) => v.label === variant);
  const activePrice = selectedVariant ? selectedVariant.price : item.price;
  const nights = Math.max(1, Math.round((new Date(checkOut) - new Date(checkIn)) / 86400000) || 1);
  const cleaningFee = Number(item.cleaningFee || 0);
  const staySubtotal = activePrice * nights * Number(quantity);

  const handleAction = async (e) => {
    e.preventDefault();
    if (!user) {
      navigate("/login");
      return;
    }
    if (submittingRef.current) return;
    submittingRef.current = true;
    setSubmitting(true);
    setError("");
    setSuccessMsg("");
    try {
      let attachmentUrl = "";
      if (attachFile) {
        attachmentUrl = await uploadImage(attachFile);
      }
      const payload = {
        targetId: item._id,
        variantLabel: variant,
        quantity: Number(quantity),
        guests: Number(guests),
        notes,
        attachmentUrl,
      };
      if ("ecommerce" === "booking") {
        payload.checkIn = checkIn;
        payload.checkOut = checkOut;
      }
      if ("ecommerce" === "events") {
        payload.slotTime = slotTime;
        payload.appointmentDate = appointmentDate;
      }
      if ("ecommerce" === "ecommerce") {
        payload.shippingAddress = shippingAddress;
      }
      if ("ecommerce" === "jobs") {
        payload.resumeUrl = resumeUrl;
      }
      const res = await api.post("/orders", payload);
      setSuccessMsg(`Confirmed! Reference: ${res.data?.data?.referenceCode}`);
    } catch (err) {
      setError(err.response?.data?.error || "Action failed");
    } finally {
      submittingRef.current = false;
      setSubmitting(false);
    }
  };

  const handleAddToCart = () => {
    setCart((prev) => [...prev, { targetId: item._id, title: item.title, variantLabel: variant, unitPrice: activePrice, quantity: Number(quantity) }]);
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
            onError={(e) => { e.currentTarget.src = FALLBACK_SVG; }}
            alt={item.title}
            className="w-full rounded-md border border-zinc-800 object-cover aspect-video bg-zinc-900"
          />
          {item.gallery?.length > 1 && (
            <div className="grid grid-cols-3 gap-2">
              {item.gallery.map((g, i) => (
                <button key={i} type="button" onClick={() => setActiveImage(g)} className={`overflow-hidden rounded-sm border ${activeImage === g ? "border-white" : "border-zinc-800 opacity-75 hover:opacity-100"}`}>
                  <img src={resolveMediaUrl(g)} alt={`Preview ${i + 1}`} className="h-16 w-full object-cover" />
                </button>
              ))}
            </div>
          )}
          {item.amenities?.length > 0 && (
            <div className="rounded-md border border-stone-800 bg-stone-900/50 p-4 space-y-2">
              <h3 className="text-xs font-semibold uppercase tracking-wider text-stone-400">Included Amenities</h3>
              <div className="flex flex-wrap gap-2">
                {item.amenities.map((a) => <span key={a} className="rounded-sm bg-stone-800 px-2.5 py-1 text-xs text-stone-200">{a}</span>)}
              </div>
            </div>
          )}
          {item.lessons?.length > 0 && "ecommerce" === "learning" && (
            <div className="rounded-md border border-zinc-800 bg-zinc-900/50 p-4 space-y-2">
              <h3 className="text-sm font-semibold text-white">Course Syllabus ({item.lessons.length} Modules)</h3>
              {item.lessons.map((l) => (
                <div key={l.id} className="flex justify-between text-xs text-zinc-400 border-b border-zinc-800/60 pb-1.5 last:border-0">
                  <span>{l.title}</span>
                  <span>{l.duration}</span>
                </div>
              ))}
            </div>
          )}
        </div>

        <div className="space-y-5 rounded-md border border-zinc-800 bg-zinc-900/50 p-6">
          <div>
            <div className="flex items-center justify-between text-xs text-zinc-400 mb-2">
              <span className="rounded-sm bg-zinc-800 px-2 py-0.5">{item.category}</span>
              <span className="inline-flex items-center gap-1 text-amber-400"><Star className="h-3.5 w-3.5 fill-amber-400" /> {Number(item.rating).toFixed(1)} ({item.ratingCount})</span>
            </div>
            <h1 className="text-2xl font-bold text-white">{item.title}</h1>
            {item.doctorName && <p className="mt-1 text-xs text-cyan-300 flex items-center gap-1.5"><Calendar className="h-3.5 w-3.5" /> {item.doctorName} · Scheduled {item.scheduleDate}</p>}
            {item.experienceLevel && <p className="mt-1 text-xs text-emerald-300 flex items-center gap-1.5"><MapPin className="h-3.5 w-3.5" /> {item.location} · {item.experienceLevel} · {item.salaryRange}</p>}
            {item.instructorName && <p className="mt-1 text-xs text-violet-300">Instructor: {item.instructorName}</p>}
            <p className="mt-2 text-sm text-zinc-300">{item.description}</p>
          </div>

          <div className="flex items-baseline justify-between border-y border-zinc-800 py-3">
            <span className="text-2xl font-bold text-white">{activePrice === 0 ? "Free" : `$${Number(activePrice).toFixed(2)}`}</span>
            <span className="text-xs text-zinc-400">Stock: <strong className="text-zinc-200">{item.capacity}</strong></span>
          </div>

          {error && <div className="rounded-sm border border-red-500/30 bg-red-500/10 p-3 text-xs text-red-300">{error}</div>}
          {successMsg && (
            <div className="flex items-center justify-between rounded-sm border border-emerald-500/30 bg-emerald-500/10 p-3 text-xs text-emerald-300">
              <span className="inline-flex items-center gap-1.5"><CheckCircle className="h-4 w-4" /> {successMsg}</span>
              <Link to="/dashboard" className="underline">View Dashboard</Link>
            </div>
          )}

          <form onSubmit={handleAction} className="space-y-4">
            {item.variants?.length > 0 && (
              <div>
                <label className="block text-xs font-medium text-zinc-400 mb-1">Variant</label>
                <div className="flex flex-wrap gap-2">
                  {item.variants.map((v) => (
                    <button
                      key={v.id}
                      type="button"
                      onClick={() => setVariant(v.label)}
                      className={`rounded-sm border px-3 py-1.5 text-xs font-medium ${variant === v.label ? "border-white text-white bg-zinc-800" : "border-zinc-800 text-zinc-400"}`}
                    >
                      {v.label} (${v.price})
                    </button>
                  ))}
                </div>
              </div>
            )}

            <div className="grid grid-cols-2 gap-3">
              <div>
                <label className="block text-xs font-medium text-zinc-400 mb-1">Quantity / Slots</label>
                <input type="number" min="1" value={quantity} onChange={(e) => setQuantity(e.target.value)} className="w-full rounded-sm border border-zinc-800 bg-zinc-950 px-3 py-2 text-sm text-white" />
              </div>
              
              
            </div>

            

            
            <div>
              <label className="block text-xs font-medium text-zinc-400 mb-1">Shipping Address</label>
              <input value={shippingAddress} onChange={(e) => setShippingAddress(e.target.value)} required className="w-full rounded-sm border border-zinc-800 bg-zinc-950 px-3 py-2 text-sm text-white" />
            </div>

            

            <div>
              <label className="block text-xs font-medium text-zinc-400 mb-1">Notes / Preferences (Optional)</label>
              <input value={notes} onChange={(e) => setNotes(e.target.value)} placeholder="Add notes..." className="w-full rounded-sm border border-zinc-800 bg-zinc-950 px-3 py-2 text-sm text-white" />
            </div>

            <div>
              <label className="block text-xs font-medium text-zinc-400 mb-1">Attachment Image (Optional)</label>
              <input type="file" accept="image/*" onChange={(e) => setAttachFile(e.target.files?.[0] || null)} className="text-xs text-zinc-400" />
            </div>

            <div className="flex flex-wrap gap-3 pt-2">
              
              <button type="button" onClick={handleAddToCart} className="inline-flex flex-1 items-center justify-center gap-1.5 rounded-sm border border-zinc-700 px-4 py-2.5 text-sm font-medium text-white hover:bg-zinc-800">
                <ShoppingCart className="h-4 w-4" /> Add to Cart
              </button>
              <button
                type="submit"
                disabled={submitting}
                aria-busy={submitting}
                className="inline-flex flex-1 items-center justify-center gap-2 rounded-sm px-4 py-2.5 text-sm font-semibold text-white disabled:cursor-not-allowed disabled:opacity-50"
                style={{ backgroundColor: "#e11d48" }}
              >
                {submitting ? "Processing..." : "Confirm Order"}
              </button>
            </div>
          </form>
        </div>
      </div>
    </div>
  );
}