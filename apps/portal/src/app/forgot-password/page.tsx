"use client";

import Link from "next/link";
import { useState } from "react";
import { Button, Input, Notice } from "../../components/ui";
import { api, messageOf } from "../../lib/api";

export default function ForgotPassword() {
  const [email, setEmail] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [done, setDone] = useState(false);
  return <main className="mx-auto flex min-h-screen max-w-md flex-col justify-center gap-6 px-6 py-12"><div><p className="ui-eyebrow">ACCOUNT RECOVERY</p><h1 className="text-3xl font-semibold">Reset your password</h1><p className="mt-2 text-sm text-slate-600">If this account exists, a reset link will be sent through the configured mail transport.</p></div><form className="ui-card space-y-4" onSubmit={async event => { event.preventDefault(); setBusy(true); setError(""); try { await api("/auth/recovery", { method: "POST", body: { email } }); setDone(true); } catch (reason) { setError(messageOf(reason)); } finally { setBusy(false); } }}><Input label="Account email" type="email" required autoComplete="email" value={email} onChange={event => setEmail(event.target.value)} /><Button disabled={busy}>Request reset link</Button></form><Notice error={error} success={done ? "If the account exists, check its email for the reset link." : ""} /><Link className="ui-link text-sm" href="/login">Back to sign in</Link></main>;
}
