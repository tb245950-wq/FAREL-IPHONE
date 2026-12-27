export default function Home() {
  return (
    <main className="mx-auto flex min-h-screen max-w-4xl flex-col justify-center gap-8 px-6 py-16">
      <p className="text-sm font-semibold uppercase tracking-widest text-sky-700">VulnSight</p>
      <h1 className="text-4xl font-semibold tracking-tight sm:text-6xl">Vulnerability findings, in context.</h1>
      <p className="max-w-2xl text-lg text-slate-600">
        VulnSight is being built to organize authorized web assessment findings, support remediation priority review, and track verification.
      </p>
      <p className="max-w-2xl text-sm text-slate-500">
        The application workflow is under development. ML recommendations will support Security Analysts; analysts remain responsible for decisions.
      </p>
    </main>
  );
}
