export default function Unauthorized() {
  return <main className="mx-auto max-w-xl p-8"><h1 className="text-2xl font-semibold">Authentication required</h1><p>Please sign in to continue.</p><a className="text-sky-700 underline" href="/login">Sign in</a></main>;
}
