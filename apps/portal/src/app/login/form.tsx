"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";

export default function LoginForm({ expired }: { expired: boolean }) {
  const router = useRouter();
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);
  return <main className="mx-auto flex min-h-screen max-w-md flex-col justify-center gap-6 px-6">
    <h1 className="text-3xl font-semibold">Sign in to VulnSight</h1>
    <form className="space-y-4" onSubmit={async event => {
      event.preventDefault();
      setBusy(true);
      setMessage("");
      const data = new FormData(event.currentTarget);
      try {
        const response = await fetch("/backend/auth/login", {
          method: "POST", headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ email: data.get("email"), password: data.get("password") }),
        });
        if (response.ok) { router.push("/"); router.refresh(); return; }
        setMessage(response.status === 429 ? "Too many attempts. Try again later." : "Sign in failed. Check your credentials.");
      } catch { setMessage("Authentication service is unavailable."); }
      setBusy(false);
    }}>
      <label className="block">Email<input required type="email" name="email" autoComplete="username" className="mt-1 w-full rounded border p-2" /></label>
      <label className="block">Password<input required type="password" name="password" autoComplete="current-password" className="mt-1 w-full rounded border p-2" /></label>
      <button disabled={busy} className="w-full rounded bg-sky-700 p-2 text-white disabled:opacity-50">{busy ? "Signing in…" : "Sign in"}</button>
    </form>
    {(message || expired) && <p role="alert">{message || "Your session ended. Sign in again."}</p>}
  </main>;
}
