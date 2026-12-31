"use client";

import Link from "next/link";
import { useState } from "react";
import { Button, Input, Notice } from "../../components/ui";
import { api, messageOf } from "../../lib/api";

export default function ResetForm({ token }: { token: string }) {
  const [password, setPassword] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [done, setDone] = useState(false);
  return <main className="mx-auto flex min-h-screen max-w-md flex-col justify-center gap-6 px-6 py-12"><div><p className="ui-eyebrow">ACCOUNT RECOVERY</p><h1 className="text-3xl font-semibold">Choose a new password</h1></div><form className="ui-card space-y-4" onSubmit={async event => { event.preventDefault(); setBusy(true); setError(""); try { await api("/auth/reset", { method: "POST", body: { token, password } }); setDone(true); setPassword(""); } catch (reason) { setError(messageOf(reason)); } finally { setBusy(false); } }}><Input label="New password" type="password" required minLength={15} autoComplete="new-password" value={password} onChange={event => setPassword(event.target.value)} hint="At least 15 characters." /><Button disabled={busy || !token}>Reset password</Button></form><Notice error={error || (!token ? "This reset link is incomplete." : "")} success={done ? "Password reset. Existing sessions were revoked; sign in again." : ""} /><Link className="ui-link text-sm" href="/login">Back to sign in</Link></main>;
}
