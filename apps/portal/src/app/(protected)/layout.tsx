import { cookies } from "next/headers";
import { redirect } from "next/navigation";
import { Suspense } from "react";
import { PortalShell } from "../../components/portal-shell";
import type { User } from "../../lib/types";

export default function ProtectedLayout({ children }: { children: React.ReactNode }) {
  return <Suspense fallback={<main className="p-8">Loading your account…</main>}><AuthenticatedLayout>{children}</AuthenticatedLayout></Suspense>;
}

async function AuthenticatedLayout({ children }: { children: React.ReactNode }) {
  const cookie = (await cookies()).toString();
  let response: Response;
  try {
    response = await fetch((process.env.API_INTERNAL_URL ?? "http://127.0.0.1:8083") + "/auth/me", {
      headers: { Cookie: cookie },
      cache: "no-store",
    });
  } catch {
    return <main className="mx-auto max-w-2xl p-8" role="alert">Authentication service is unavailable. Please try again.</main>;
  }
  if (response.status === 401) redirect("/login?expired=1");
  if (!response.ok) return <main className="mx-auto max-w-2xl p-8" role="alert">Unable to load your account.</main>;
  const body = await response.json() as { data: User };
  if (body.data.organizations.length === 0) redirect("/forbidden");
  return <PortalShell user={body.data}>{children}</PortalShell>;
}
