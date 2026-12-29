"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";

export default function Logout() {
  const router = useRouter();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  return <div><button disabled={busy} className="rounded bg-slate-900 px-4 py-2 text-white disabled:opacity-50"
    onClick={async () => {
      setBusy(true);
      setError("");
      try {
        const response = await fetch("/backend/auth/logout", { method: "POST" });
        if (response.ok) { router.push("/login"); router.refresh(); return; }
      } catch { /* Show the same retry state for network failure. */ }
      setError("Sign out failed. Please try again.");
      setBusy(false);
    }}>{busy ? "Signing out…" : "Sign out"}</button>{error && <p role="alert">{error}</p>}</div>;
}
