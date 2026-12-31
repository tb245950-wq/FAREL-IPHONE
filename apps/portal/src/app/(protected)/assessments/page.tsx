"use client";

import { useEffect, useState } from "react";
import { PermissionGate, usePortal } from "../../../components/portal-shell";
import { Badge, Button, Card, Empty, Input, Loading, Notice, PageHeader, Pager, Select, Table, Timeline } from "../../../components/ui";
import { api, messageOf, query } from "../../../lib/api";
import type { Assessment, Scope, Target } from "../../../lib/types";

type Run = { id: string; source_tool: string; status: string; started_at: string; finished_at: string };
type History = { action: string; at: string };
export default function AssessmentsPage() { return <PermissionGate any={["assessment.create"]}><Assessments /></PermissionGate>; }
function Assessments() {
  const { base, can } = usePortal();
  const [items, setItems] = useState<Assessment[]>([]);
  const [targets, setTargets] = useState<Target[]>([]);
  const [scopes, setScopes] = useState<Scope[]>([]);
  const [targetID, setTargetID] = useState("");
  const [scopeID, setScopeID] = useState("");
  const [selected, setSelected] = useState("");
  const [detail, setDetail] = useState<Assessment | null>(null);
  const [runs, setRuns] = useState<Run[]>([]);
  const [history, setHistory] = useState<History[]>([]);
  const [page, setPage] = useState(1);
  const [reload, setReload] = useState(0);
  const [format, setFormat] = useState("nuclei-jsonl");
  const [sourceVersion, setSourceVersion] = useState("");
  const [artifactRef, setArtifactRef] = useState("");
  const [file, setFile] = useState<File | null>(null);
  const [busy, setBusy] = useState(false);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [success, setSuccess] = useState("");
  useEffect(() => { const controller = new AbortController(); Promise.all([api<Assessment[]>(base + "/assessments" + query({ page, limit: 20 }), { signal: controller.signal }), api<Target[]>(base + "/targets?limit=100", { signal: controller.signal })]).then(([list, inventory]) => { setItems(list); setTargets(inventory); }).catch(e => { if (!controller.signal.aborted) setError(messageOf(e)); }).finally(() => { if (!controller.signal.aborted) setLoading(false); }); return () => controller.abort(); }, [base, page, reload]);
  useEffect(() => { if (!targetID) return; const controller = new AbortController(); api<Scope[]>(base + "/targets/" + targetID + "/scopes", { signal: controller.signal }).then(setScopes).catch(e => { if (!controller.signal.aborted) setError(messageOf(e)); }); return () => controller.abort(); }, [base, targetID]);
  useEffect(() => { if (!selected) return; const controller = new AbortController(); Promise.all([api<Assessment>(base + "/assessments/" + selected, { signal: controller.signal }), api<Run[]>(base + "/assessments/" + selected + "/runs", { signal: controller.signal }), api<History[]>(base + "/assessments/" + selected + "/history", { signal: controller.signal })]).then(([assessment, resultRuns, events]) => { setDetail(assessment); setRuns(resultRuns); setHistory(events); }).catch(e => { if (!controller.signal.aborted) setError(messageOf(e)); }); return () => controller.abort(); }, [base, selected, reload]);
  async function run(action: () => Promise<void>, message: string) { setBusy(true); setError(""); setSuccess(""); try { await action(); setSuccess(message); setReload(x => x + 1); } catch (e) { setError(messageOf(e)); } finally { setBusy(false); } }
  return <><PageHeader eyebrow="OFFLINE ASSESSMENT" title="Assessments" description="Create records only within approved scope. Import Nuclei JSONL or OWASP ZAP Traditional JSON; VulnSight does not run scanners." /><Notice error={error} success={success} />
  <div className="grid gap-5 xl:grid-cols-[1fr_380px]"><Card title="Assessment records">{loading ? <Loading /> : items.length ? <><Table headings={["Assessment", "Target", "Status", "Action"]}>{items.map(item => <tr key={item.id}><td className="break-all text-xs">{item.id}</td><td className="break-all text-xs">{item.target_id}</td><td><Badge value={item.status} /></td><td><Button variant="secondary" onClick={() => { setSelected(item.id); setDetail(null); }}>Open</Button></td></tr>)}</Table><Pager page={page} count={items.length} limit={20} onChange={setPage} /></> : <Empty title="No assessments yet" />}</Card>
  <Card title="Create assessment"><form className="space-y-3" onSubmit={event => { event.preventDefault(); void run(async () => { const result = await api<{ id: string }>(base + "/assessments", { method: "POST", body: { targetID, scopeID } }); setSelected(result.id); }, "Assessment created"); }}><Select label="Authorized target" required value={targetID} onChange={event => { setTargetID(event.target.value); setScopeID(""); setScopes([]); }}><option value="">Choose target</option>{targets.filter(x => x.status === "authorized").map(x => <option key={x.id} value={x.id}>{x.name}</option>)}</Select><Select label="Approved scope" required value={scopeID} onChange={event => setScopeID(event.target.value)}><option value="">Choose current scope</option>{scopes.filter(x => x.status === "APPROVED").map(x => <option key={x.id} value={x.id}>{x.boundary_url}</option>)}</Select><Button disabled={busy || !scopeID}>Create assessment</Button></form></Card></div>
  {selected && <div className="mt-5 grid gap-5 xl:grid-cols-2">{!detail ? <Loading label="Loading assessment…" /> : <><Card title="Assessment detail" action={<Badge value={detail.status} />}><p className="break-all text-sm">Target: {detail.target_id}</p><p className="break-all text-sm">Scope: {detail.scope_id}</p><p className="mt-2 text-xs text-muted">Created {new Date(detail.created_at).toLocaleString()}</p><h3 className="mt-5 font-semibold">Runs</h3>{runs.length ? <Timeline items={runs.map(x => ({ id: x.id, title: `${x.source_tool} · ${x.status}`, at: x.finished_at }))} /> : <Empty title="No runs yet" />}<h3 className="mt-5 font-semibold">Assessment history</h3><Timeline items={history.map((x, index) => ({ id: String(index), title: x.action, at: x.at }))} /></Card>
  {can("assessment.import") && detail.status === "draft" && <Card title="Import result file"><form className="space-y-3" onSubmit={event => { event.preventDefault(); void run(async () => { if (!file) throw new Error("Choose a report file"); if (file.size > 1024 * 1024) throw new Error("Report exceeds 1 MiB"); const report = await file.text(); await api(base + "/assessments/" + selected + "/import", { method: "POST", body: { format, sourceVersion, artifactRef, report } }); setFile(null); }, "Assessment results imported"); }}><Select label="Format" value={format} onChange={event => setFormat(event.target.value)}><option value="nuclei-jsonl">Nuclei JSONL</option><option value="zap-traditional-json">OWASP ZAP Traditional JSON</option></Select><Input label="Source version" maxLength={80} value={sourceVersion} onChange={event => setSourceVersion(event.target.value)} hint="Use the scanner version when known." /><Input label="Artifact reference" required maxLength={200} value={artifactRef} onChange={event => setArtifactRef(event.target.value)} /><label className="ui-field"><span>Offline report file</span><input className="ui-input" type="file" accept=".jsonl,.json,application/json" required onChange={event => setFile(event.target.files?.[0] ?? null)} /><small>Maximum 1 MiB. Imported URLs are never fetched.</small></label><Button disabled={busy || !file}>{busy ? "Importing…" : "Import results"}</Button></form></Card>}</>}</div>}
  </>;
}
