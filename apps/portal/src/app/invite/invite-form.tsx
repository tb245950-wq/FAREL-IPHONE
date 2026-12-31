"use client";

import Link from "next/link";
import { useState } from "react";
import { Button, Input, Notice } from "../../components/ui";
import { api, messageOf } from "../../lib/api";

export default function InviteForm({ token }: { token: string }) {
  const [password, setPassword] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [done, setDone] = useState(false);
  return <main className="mx-auto flex min-h-screen max-w-md flex-col justify-center gap-6 px-6 py-12"><div><p className="ui-eyebrow">INVITATION</p><h1 className="text-3xl font-semibold">Join your organization</h1><p className="mt-2 text-sm text-slate-600">New accounts set a password here. Existing accounts must first sign in as the invited user.</p></div><form className="ui-card space-y-4" onSubmit={async event => { event.preventDefault(); setBusy(true); setError(""); try { await api("/auth/invitations/accept", { method: "POST", body: { token, password } }); setDone(true); setPassword(""); } catch (reason) { setError(messageOf(reason)); } finally { setBusy(false); } }}><Input label="Password for a new account" type="password" minLength={15} autoComplete="new-password" value={password} onChange={event => setPassword(event.target.value)} hint="Leave blank if you are already signed in with the invited account." /><Button disabled={busy || !token}>Accept invitation</Button></form><Notice error={error || (!token ? "This invitation link is incomplete." : "")} success={done ? "Invitation accepted. Sign in to continue." : ""} /><Link className="ui-link text-sm" href="/login">Sign in</Link></main>;
}
