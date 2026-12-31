import { Suspense } from "react";
import ResetForm from "./reset-form";
export default function Reset({ searchParams }: { searchParams: Promise<{ token?: string }> }) { return <Suspense fallback={<main className="p-8">Loading reset…</main>}><ResetParams searchParams={searchParams} /></Suspense>; }
async function ResetParams({ searchParams }: { searchParams: Promise<{ token?: string }> }) { const { token } = await searchParams; return <ResetForm token={token ?? ""} />; }
