"use client";

import { useEffect, useState } from "react";
import { PermissionGate, usePortal } from "../../../components/portal-shell";
import { Badge, Button, Card, Confirm, Empty, Input, Loading, Notice, PageHeader, Pager, Select, Table, Textarea, Timeline } from "../../../components/ui";
import { api, messageOf, query } from "../../../lib/api";
import type { Asset, AssetContext } from "../../../lib/types";

type Change = { id: string; previous_criticality: number | null; criticality: number | null; previous_exposure: string; exposure: string; changed_at: string; justification?: string; information_source?: string };
export default function AssetsPage() { return <PermissionGate any={["target.read"]}><Assets /></PermissionGate>; }

function Assets() {
  const { base, can } = usePortal();
  const [items, setItems] = useState<Asset[]>([]);
  const [page, setPage] = useState(1);
  const [reload, setReload] = useState(0);
  const [selected, setSelected] = useState("");
  const [detail, setDetail] = useState<Asset | null>(null);
  const [context, setContext] = useState<AssetContext | null>(null);
  const [history, setHistory] = useState<Change[]>([]);
  const [name, setName] = useState("");
  const [kind, setKind] = useState("");
  const [criticality, setCriticality] = useState("");
  const [exposure, setExposure] = useState("UNKNOWN");
  const [source, setSource] = useState("");
  const [justification, setJustification] = useState("");
  const [busy, setBusy] = useState(false);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [success, setSuccess] = useState("");

  useEffect(() => { const controller = new AbortController(); api<Asset[]>(base + "/assets" + query({ page, limit: 20 }), { signal: controller.signal }).then(setItems).catch(e => { if (!controller.signal.aborted) setError(messageOf(e)); }).finally(() => { if (!controller.signal.aborted) setLoading(false); }); return () => controller.abort(); }, [base, page, reload]);
  useEffect(() => { if (!selected) return; const controller = new AbortController(); Promise.all([api<Asset>(base + "/assets/" + selected, { signal: controller.signal }), api<AssetContext>(base + "/assets/" + selected + "/context", { signal: controller.signal }), api<Change[]>(base + "/assets/" + selected + "/context/history", { signal: controller.signal })]).then(([asset, current, changes]) => { setDetail(asset); setContext(current); setHistory(changes); setName(asset.name); setKind(asset.kind); setCriticality(current.criticality?.toString() ?? ""); setExposure(current.exposure); }).catch(e => { if (!controller.signal.aborted) setError(messageOf(e)); }); return () => controller.abort(); }, [base, selected, reload]);
  async function run(action: () => Promise<void>, message: string) { setBusy(true); setError(""); setSuccess(""); try { await action(); setSuccess(message); setReload(x => x + 1); } catch (e) { setError(messageOf(e)); } finally { setBusy(false); } }
  return <><PageHeader eyebrow="INVENTORY" title="Assets" description="Review organization assets and the context used in risk assessment. Unknown criticality remains unassessed." action={can("target.create") ? <a className="ui-link text-sm" href="#create-asset">Add asset</a> : undefined} /><Notice error={error} success={success} />
    <div className="grid gap-5 xl:grid-cols-[1fr_380px]"><Card title="Asset inventory">{loading ? <Loading /> : items.length ? <><Table headings={["Asset", "Kind", "Status", "Action"]}>{items.map(asset => <tr key={asset.id}><td className="font-semibold">{asset.name}</td><td>{asset.kind}</td><td><Badge value={asset.status} /></td><td><Button variant="secondary" onClick={() => { setSelected(asset.id); setDetail(null); }}>View details</Button></td></tr>)}</Table><Pager page={page} count={items.length} limit={20} onChange={setPage} /></> : <Empty title="No authorized assets">Assets will appear here after they are added or assigned through work.</Empty>}</Card>
    {can("target.create") && <Card title="Add asset" className="h-fit" ><form id="create-asset" className="space-y-3" onSubmit={event => { event.preventDefault(); void run(async () => { const created = await api<{ id: string }>(base + "/assets", { method: "POST", body: { name, kind } }); setSelected(created.id); }, "Asset created"); }}><Input label="Asset name" maxLength={200} required value={selected ? "" : name} onChange={event => { setSelected(""); setName(event.target.value); }} /><Input label="Asset kind" maxLength={80} required value={selected ? "" : kind} onChange={event => { setSelected(""); setKind(event.target.value); }} /><Button disabled={busy}>Create asset</Button></form></Card>}</div>
    {selected && <div className="mt-5 grid gap-5 xl:grid-cols-2">{!detail || !context ? <Loading label="Loading asset details…" /> : <><Card title={detail.name} action={<Badge value={detail.status} />}><p className="text-sm text-muted">Kind: {detail.kind}</p><p className="mt-2 break-all text-xs text-muted">ID: {detail.id}</p>{can("target.update") && detail.status === "active" && <form className="mt-5 space-y-3" onSubmit={event => { event.preventDefault(); void run(() => api(base + "/assets/" + selected, { method: "PATCH", body: { name, kind } }), "Asset updated"); }}><Input label="Name" required value={name} onChange={event => setName(event.target.value)} /><Input label="Kind" required value={kind} onChange={event => setKind(event.target.value)} /><Button disabled={busy}>Save attributes</Button></form>}{can("target.archive") && detail.status === "active" && <div className="mt-5"><Confirm title="Archive asset?" detail="Dependent targets must be archived first. History remains available." onConfirm={() => void run(() => api(base + "/assets/" + selected + "/archive", { method: "POST" }), "Asset archived")}>Archive asset</Confirm></div>}</Card>
      <Card title="Risk context" action={<Badge value={context.exposure} />}><p className="text-sm">Criticality: <strong>{context.criticality ?? "Unknown"}</strong> · Exposure: <strong>{context.exposure}</strong></p>{can("asset.context.update") && <form className="mt-5 grid gap-3" onSubmit={event => { event.preventDefault(); void run(() => api(base + "/assets/" + selected + "/context", { method: "PATCH", body: { criticality: criticality ? Number(criticality) : null, exposure, source, justification } }), "Context updated"); }}><Select label="Criticality" value={criticality} onChange={event => setCriticality(event.target.value)}><option value="">Unknown / unassessed</option>{[1,2,3,4,5].map(n => <option value={n} key={n}>{n} · {(["", "Very low", "Low", "Medium", "High", "Critical"])[n]}</option>)}</Select><Select label="Exposure" value={exposure} onChange={event => setExposure(event.target.value)}>{["UNKNOWN","INTERNET","INTERNAL","ISOLATED"].map(x => <option key={x}>{x}</option>)}</Select><Input label="Information source" required maxLength={500} value={source} onChange={event => setSource(event.target.value)} /><Textarea label="Change justification" required maxLength={1000} value={justification} onChange={event => setJustification(event.target.value)} /><Button disabled={busy}>Save context</Button></form>}</Card>
      <Card title="Context history" className="xl:col-span-2"><Timeline items={history.map(x => ({ id: x.id, title: `${x.previous_criticality ?? "Unknown"} / ${x.previous_exposure} → ${x.criticality ?? "Unknown"} / ${x.exposure}`, detail: [x.information_source,x.justification].filter(Boolean).join(" · "), at: x.changed_at }))} /></Card></>}</div>}
  </>;
}
