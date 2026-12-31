"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";
import { usePortal } from "../../../components/portal-shell";
import { Button, Card, Input, Notice, PageHeader } from "../../../components/ui";
import { api, messageOf } from "../../../lib/api";

export default function SettingsPage() {
  const { user, organization } = usePortal();
  const router = useRouter();
  const [currentPassword, setCurrentPassword] = useState("");
  const [newPassword, setNewPassword] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  return <><PageHeader eyebrow="ACCOUNT" title="Profile & security" description="Review your signed-in identity and manage your password. Account access is controlled through organization membership." /><Notice error={error} /><div className="grid gap-5 lg:grid-cols-2"><Card title="Your profile"><dl className="space-y-4 text-sm"><div><dt className="text-muted">Email</dt><dd className="font-semibold">{user.email}</dd></div><div><dt className="text-muted">Selected organization</dt><dd className="font-semibold">{organization.name}</dd></div><div><dt className="text-muted">User ID</dt><dd className="break-all">{user.id}</dd></div></dl><p className="mt-5 text-xs text-muted">Personal profile editing is unavailable because the current Go API has no profile-update operation.</p></Card><Card title="Change password"><p className="mb-4 text-sm text-muted">A successful change revokes existing sessions. You will need to sign in again.</p><form className="space-y-3" onSubmit={async event => { event.preventDefault(); setBusy(true); setError(""); try { await api("/auth/password", { method: "POST", body: { currentPassword, newPassword } }); setCurrentPassword(""); setNewPassword(""); router.replace("/login"); router.refresh(); } catch (reason) { setError(messageOf(reason)); } finally { setBusy(false); } }}><Input label="Current password" type="password" required autoComplete="current-password" value={currentPassword} onChange={event => setCurrentPassword(event.target.value)} /><Input label="New password" type="password" required minLength={15} autoComplete="new-password" value={newPassword} onChange={event => setNewPassword(event.target.value)} hint="At least 15 characters; passwords of 64 or more are supported." /><Button disabled={busy}>Change password</Button></form></Card></div></>;
}
