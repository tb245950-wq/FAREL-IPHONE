"use client";

import { useCallback, useEffect, useState } from "react";
import { useRouter } from "next/navigation";

type Organization = { id: string; name: string };
type Risk = { id: string; calculation_status: string; risk_score: number | null; risk_class: string; methodology: string; missing_reasons: string[]; outdated: boolean };
type Factor = { factor: string; normalized: number | null; weight: number; contribution: number | null };
type Prediction = { id: string; priority: string; model_version: string; confidence: number | null; provenance: string };
type Decision = { id: string; priority: string; provenance: string; justification?: string; at: string };

export default function RiskWorkbench() {
  const router = useRouter();
  const [organizations, setOrganizations] = useState<Organization[]>([]);
  const [organization, setOrganization] = useState("");
  const [asset, setAsset] = useState("");
  const [finding, setFinding] = useState("");
  const [criticality, setCriticality] = useState("");
  const [exposure, setExposure] = useState("UNKNOWN");
  const [justification, setJustification] = useState("");
  const [source, setSource] = useState("");
  const [risk, setRisk] = useState<Risk | null>(null);
  const [factors, setFactors] = useState<Factor[]>([]);
  const [predictions, setPredictions] = useState<Prediction[]>([]);
  const [decisions, setDecisions] = useState<Decision[]>([]);
  const [prediction, setPrediction] = useState("");
  const [priority, setPriority] = useState("P2");
  const [reason, setReason] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [message, setMessage] = useState("");

  const call = useCallback(async function call<T>(path: string, method = "GET", body?: unknown): Promise<T> {
    const response = await fetch("/backend" + path, {
      method,
      headers: body === undefined ? undefined : { "Content-Type": "application/json" },
      body: body === undefined ? undefined : JSON.stringify(body),
      cache: "no-store",
    });
    if (response.status === 401) { router.push("/login?expired=1"); throw new Error("Session expired"); }
    if (response.status === 403) { router.push("/forbidden"); throw new Error("Permission denied"); }
    if (response.status === 404) throw new Error("Resource not found or no assessment yet");
    const payload = await response.json().catch(() => ({})) as { data?: T; error?: { message?: string } };
    if (!response.ok) throw new Error(payload.error?.message ?? "Service unavailable");
    return payload.data as T;
  }, [router]);

  useEffect(() => {
    call<{ organizations: Organization[] }>("/auth/me").then(data => {
      setOrganizations(data.organizations);
      setOrganization(data.organizations[0]?.id ?? "");
    }).catch(e => setError(String(e)));
  }, [call]);

  const org = "/organizations/" + organization;
  const findingPath = org + "/findings/" + finding.trim();

  async function run(action: () => Promise<void>) {
    setBusy(true); setError(""); setMessage("");
    try { await action(); } catch (e) { setError(e instanceof Error ? e.message : "Request failed"); }
    finally { setBusy(false); }
  }

  async function loadAsset() {
    if (!organization || !asset.trim()) throw new Error("Select an organization and enter an asset ID");
    const data = await call<{ criticality: number | null; exposure: string }>(org + "/assets/" + asset.trim() + "/context");
    setCriticality(data.criticality?.toString() ?? ""); setExposure(data.exposure);
  }

  async function loadFinding() {
    if (!organization || !finding.trim()) throw new Error("Select an organization and enter a finding ID");
    const [history, recommendations, current] = await Promise.all([
      call<Decision[]>(findingPath + "/priority-decisions"),
      call<Prediction[]>(findingPath + "/predictions"),
      call<Risk>(findingPath + "/risk-assessments/current").catch(() => null),
    ]);
    setDecisions(history); setPredictions(recommendations); setRisk(current);
    setPrediction(recommendations[0]?.id ?? "");
    setFactors(current ? await call<Factor[]>(findingPath + "/risk-assessments/" + current.id + "/factors") : []);
  }

  async function decide(mode: "manual" | "accept" | "override") {
    if (!finding.trim()) throw new Error("Enter a finding ID");
    if (mode !== "accept" && !reason.trim()) throw new Error("Justification is required");
    if (mode !== "manual" && !prediction) throw new Error("Select a real prediction");
    const body = mode === "manual" ? { priority, justification: reason } : mode === "accept" ? { predictionID: prediction } : { predictionID: prediction, priority, justification: reason };
    await call(findingPath + "/priority-decisions/" + mode, "POST", body);
    setReason(""); setMessage("Priority decision recorded"); await loadFinding();
  }

  return <div className="mt-8 space-y-8">
    {error && <p role="alert" className="rounded bg-red-50 p-3 text-red-800">{error}</p>}
    {message && <p role="status" className="rounded bg-green-50 p-3 text-green-800">{message}</p>}
    <label className="block">Organization
      <select className="ml-3 rounded border p-2" value={organization} onChange={e => setOrganization(e.target.value)}>
        {organizations.map(item => <option key={item.id} value={item.id}>{item.name}</option>)}
      </select>
    </label>
    <section className="space-y-3 rounded border bg-white p-4" aria-labelledby="asset-context-title">
      <h2 id="asset-context-title" className="text-xl font-semibold">Asset context</h2>
      <label className="block">Asset ID <input className="w-full rounded border p-2" value={asset} onChange={e => setAsset(e.target.value)} /></label>
      <button disabled={busy} className="rounded border px-3 py-2" onClick={() => run(loadAsset)}>Load context</button>
      <label className="block">Criticality
        <select className="ml-3 rounded border p-2" value={criticality} onChange={e => setCriticality(e.target.value)}>
          <option value="">Unknown</option>{[1, 2, 3, 4, 5].map(n => <option key={n} value={n}>{n}</option>)}
        </select>
      </label>
      <label className="block">Exposure
        <select className="ml-3 rounded border p-2" value={exposure} onChange={e => setExposure(e.target.value)}>
          {["UNKNOWN", "INTERNET", "INTERNAL", "ISOLATED"].map(x => <option key={x}>{x}</option>)}
        </select>
      </label>
      <label className="block">Information source <input className="w-full rounded border p-2" value={source} onChange={e => setSource(e.target.value)} /></label>
      <label className="block">Change justification <textarea className="w-full rounded border p-2" value={justification} onChange={e => setJustification(e.target.value)} /></label>
      <button disabled={busy} className="rounded bg-blue-700 px-3 py-2 text-white" onClick={() => run(async () => {
        if (!asset.trim() || !source.trim() || !justification.trim()) throw new Error("Asset ID, source and justification are required");
        await call(org + "/assets/" + asset.trim() + "/context", "PATCH", { criticality: criticality ? Number(criticality) : null, exposure, source, justification });
        setMessage("Asset context saved");
      })}>Save context</button>
    </section>
    <section className="space-y-3 rounded border bg-white p-4" aria-labelledby="risk-title">
      <h2 id="risk-title" className="text-xl font-semibold">Finding risk and priority</h2>
      <label className="block">Finding ID <input className="w-full rounded border p-2" value={finding} onChange={e => setFinding(e.target.value)} /></label>
      <button disabled={busy} className="rounded border px-3 py-2" onClick={() => run(loadFinding)}>Load finding</button>{" "}
      <button disabled={busy} className="rounded border px-3 py-2" onClick={() => run(async () => { await call(findingPath + "/risk-assessments", "POST", {}); await loadFinding(); setMessage("Risk assessment recorded"); })}>Recalculate risk</button>
      {risk ? <div className="space-y-1" aria-live="polite">
        <p>Status: {risk.calculation_status}; score: {risk.risk_score?.toFixed(2) ?? "unavailable"}; class: {risk.risk_class || "unavailable"}</p>
        <p>Methodology: {risk.methodology}{risk.outdated ? " (outdated; recalculate)" : ""}</p>
        {risk.missing_reasons?.length > 0 && <p>Missing factors: {risk.missing_reasons.join(", ")}</p>}
        <ul>{factors.map(x => <li key={x.factor}>{x.factor}: {x.normalized ?? "unknown"} × {x.weight}; contribution {x.contribution ?? "unavailable"}</li>)}</ul>
      </div> : <p>No risk assessment loaded.</p>}
      <h3 className="font-semibold">ML recommendation</h3>
      <p>Real priority inference is unavailable while the trained model and feature contract are pending.</p>
      {predictions.length > 0 && <label className="block">Prediction
        <select className="ml-3 rounded border p-2" value={prediction} onChange={e => setPrediction(e.target.value)}>
          {predictions.map(x => <option key={x.id} value={x.id}>{x.priority} · {x.model_version} · confidence {x.confidence ?? "unsupported"}</option>)}
        </select>
      </label>}
      <ul aria-label="Prediction history">{predictions.map(x => <li key={x.id}>{x.priority} · model {x.model_version} · confidence {x.confidence ?? "unsupported"} · {x.provenance}</li>)}</ul>
      <label className="block">Final priority
        <select className="ml-3 rounded border p-2" value={priority} onChange={e => setPriority(e.target.value)}>{["P1", "P2", "P3", "P4"].map(x => <option key={x}>{x}</option>)}</select>
      </label>
      <label className="block">Decision justification <textarea className="w-full rounded border p-2" value={reason} onChange={e => setReason(e.target.value)} /></label>
      <div className="flex flex-wrap gap-2">
        <button disabled={busy} className="rounded bg-blue-700 px-3 py-2 text-white" onClick={() => run(() => decide("manual"))}>Record manual decision</button>
        <button disabled={busy || !prediction} className="rounded border px-3 py-2" onClick={() => run(() => decide("accept"))}>Accept recommendation</button>
        <button disabled={busy || !prediction} className="rounded border px-3 py-2" onClick={() => run(() => decide("override"))}>Override recommendation</button>
      </div>
      <h3 className="font-semibold">Decision history</h3>
      <ul>{decisions.map(x => <li key={x.id}>{x.priority} · {x.provenance} · {new Date(x.at).toLocaleString()} {x.justification ? "· " + x.justification : ""}</li>)}</ul>
    </section>
  </div>;
}
