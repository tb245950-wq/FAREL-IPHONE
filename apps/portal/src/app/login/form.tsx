"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import Link from "next/link";
import { Button, Input, Notice } from "../../components/ui";

export default function LoginForm({ expired }: { expired: boolean }) {
  const router = useRouter();
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);
  return <main className="mx-auto flex min-h-screen max-w-md flex-col justify-center gap-6 px-6 py-12">
    <div><p className="ui-eyebrow">VULNSIGHT PORTAL</p><h1 className="text-3xl font-semibold">Welcome back</h1><p className="mt-2 text-sm text-slate-600">Sign in with your invited account to access authorized work.</p></div>
    <form className="ui-card space-y-4" onSubmit={async event => {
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
      <Input label="Email" required type="email" name="email" autoComplete="username" />
      <Input label="Password" required type="password" name="password" autoComplete="current-password" />
      <Button disabled={busy} className="w-full">{busy ? "Signing in…" : "Sign in"}</Button>
      <Link className="ui-link block text-sm" href="/forgot-password">Forgot your password?</Link>
    </form>
    <Notice error={message || (expired ? "Your session ended. Sign in again." : "")} />
    <p className="text-center text-sm text-slate-600">Access is by invitation. <Link className="ui-link" href="/invite">Accept an invitation</Link></p>
  </main>;
}
