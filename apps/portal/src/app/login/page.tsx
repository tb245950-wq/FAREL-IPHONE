import LoginForm from "./form";
import { Suspense } from "react";

export default function Login({ searchParams }: { searchParams: Promise<{ expired?: string }> }) {
  return <Suspense fallback={<main className="p-8">Loading sign in…</main>}><LoginWithParams searchParams={searchParams} /></Suspense>;
}

async function LoginWithParams({ searchParams }: { searchParams: Promise<{ expired?: string }> }) {
  const params = await searchParams;
  return <LoginForm expired={params.expired === "1"} />;
}
