import { cookies } from "next/headers";
import { redirect } from "next/navigation";
import Logout from "./logout";
import { Suspense } from "react";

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
  const body = await response.json() as { data: { email: string; organizations: { id: string; name: string }[] } };
  if (body.data.organizations.length === 0) redirect("/forbidden");
  return (
    <div className="min-h-screen bg-slate-50 text-slate-900">
      <header className="border-b bg-white px-6 py-4">
        <div className="mx-auto flex max-w-4xl items-center justify-between gap-4">
          <div><strong>VulnSight Portal</strong><p className="text-sm text-slate-600">{body.data.email}</p></div>
          <p className="text-sm">Organizations: {body.data.organizations.map(org => org.name).join(", ")}</p>
          <Logout />
        </div>
      </header>
      <main className="mx-auto max-w-4xl p-6">
        <section className="space-y-4">
          <h1 className="text-3xl font-semibold">Your portal</h1>
          <p>Authentication is active. Vulnerability management modules are not available in this phase.</p>
        </section>
        {children}
      </main>
    </div>
  );
}
