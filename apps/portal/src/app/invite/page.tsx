import { Suspense } from "react";
import InviteForm from "./invite-form";
export default function Invite({ searchParams }: { searchParams: Promise<{ token?: string }> }) { return <Suspense fallback={<main className="p-8">Loading invitation…</main>}><InviteParams searchParams={searchParams} /></Suspense>; }
async function InviteParams({ searchParams }: { searchParams: Promise<{ token?: string }> }) { const { token } = await searchParams; return <InviteForm token={token ?? ""} />; }
