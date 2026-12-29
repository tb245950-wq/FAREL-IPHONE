"use client";

import { useCallback, useEffect, useState } from "react";
import { useRouter } from "next/navigation";

type Organization = { id: string; name: string };
type Task = { id: string; finding_id: string; assignee_id: string; state: string; version: number };
type Evidence = { id: string; filename: string; sha256: string; size: number };
type Event = { event: string; from: string; to: string; reason: string; created_at: string };
type Verification = { id: string; outcome: string; justification: string; verified_at: string };
type Note = { id: string; note: string; author_id: string; created_at: string };

export default function RemediationWorkbench() {
  const router = useRouter();
  const [organizations, setOrganizations] = useState<Organization[]>([]);
  const [organization, setOrganization] = useState("");
  const [permissions, setPermissions] = useState<string[]>([]);
  const [findingID, setFindingID] = useState("");
  const [taskID, setTaskID] = useState("");
  const [task, setTask] = useState<Task | null>(null);
  const [tasks, setTasks] = useState<Task[]>([]);
  const [assigneeID, setAssigneeID] = useState("");
  const [reason, setReason] = useState("");
  const [note, setNote] = useState("");
  const [file, setFile] = useState<File | null>(null);
  const [evidence, setEvidence] = useState<Evidence[]>([]);
  const [events, setEvents] = useState<Event[]>([]);
  const [verifications, setVerifications] = useState<Verification[]>([]);
  const [notes, setNotes] = useState<Note[]>([]);
  const [scopeID, setScopeID] = useState("");
  const [targetID, setTargetID] = useState("");
  const [runID, setRunID] = useState("");
  const [endpoint, setEndpoint] = useState("");
  const [method, setMethod] = useState("GET");
  const [vulnerabilityContext, setVulnerabilityContext] = useState("");
  const [procedure, setProcedure] = useState("");
  const [observedState, setObservedState] = useState("INCONCLUSIVE");
  const [evidenceRef, setEvidenceRef] = useState("");
  const [evidenceDigest, setEvidenceDigest] = useState("");
  const [outcome, setOutcome] = useState("INSUFFICIENT_EVIDENCE");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [message, setMessage] = useState("");

  const call = useCallback(async function call<T>(path: string, method = "GET", body?: unknown): Promise<T> {
    const response = await fetch("/backend" + path, { method, headers: body === undefined ? undefined : { "Content-Type": "application/json" }, body: body === undefined ? undefined : JSON.stringify(body), cache: "no-store" });
    if (response.status === 401) { router.push("/login?expired=1"); throw new Error("Session expired"); }
    if (response.status === 403) { router.push("/forbidden"); throw new Error("Permission denied"); }
    const payload = await response.json().catch(() => ({})) as { data?: T; error?: { message?: string; reasons?: { code: string; task_id?: string }[] } };
    if (!response.ok) throw new Error((payload.error?.message ?? "Request failed") + (payload.error?.reasons?.length ? ": " + payload.error.reasons.map(x => x.code + (x.task_id ? " (" + x.task_id + ")" : "")).join(", ") : ""));
    return payload.data as T;
  }, [router]);

  useEffect(() => { call<{ organizations: Organization[] }>("/auth/me").then(x => { setOrganizations(x.organizations); setOrganization(x.organizations[0]?.id ?? ""); }).catch(e => setError(String(e))); }, [call]);
  useEffect(() => { if (organization) call<string[]>("/organizations/" + organization + "/permissions").then(setPermissions).catch(e => setError(String(e))); }, [call, organization]);
  const can = (key: string) => permissions.includes(key);
  const org = "/organizations/" + organization;
  const taskPath = org + "/remediation-tasks/" + taskID.trim();
  const findingPath = org + "/findings/" + findingID.trim();
  async function run(action: () => Promise<void>) { setBusy(true); setError(""); setMessage(""); try { await action(); } catch (e) { setError(e instanceof Error ? e.message : "Request failed"); } finally { setBusy(false); } }
  async function loadTasks() { if (!organization) throw new Error("Select organization"); setTasks(await call<Task[]>(org + "/remediation-tasks")); }
  async function loadTask() { if (!taskID.trim()) throw new Error("Enter task ID"); const [detail, history, files, outcomes, updates] = await Promise.all([call<Task>(taskPath), call<Event[]>(taskPath + "/history"), call<Evidence[]>(taskPath + "/evidence"), call<Verification[]>(taskPath + "/verifications"), call<Note[]>(taskPath + "/notes")]); setTask(detail); setFindingID(detail.finding_id); setAssigneeID(detail.assignee_id); setEvents(history); setEvidence(files); setVerifications(outcomes); setNotes(updates); }
  async function mutate(path: string, body: unknown, notice: string) { await call(path, "POST", body); setMessage(notice); if (taskID) await loadTask(); await loadTasks(); }
  async function upload() { if (!file || !taskID.trim()) throw new Error("Select task and file"); const form = new FormData(); form.append("file", file); const response = await fetch("/backend" + taskPath + "/evidence", { method: "POST", body: form }); if (response.status === 401) { router.push("/login?expired=1"); throw new Error("Session expired"); } if (!response.ok) throw new Error("Evidence upload rejected (type, content, size or permission)"); setMessage("Evidence uploaded"); await loadTask(); }
  async function download(id: string) { const response = await fetch("/backend" + taskPath + "/evidence/" + id + "/download", { cache: "no-store" }); if (response.status === 401) { router.push("/login?expired=1"); throw new Error("Session expired"); } if (!response.ok) throw new Error("Evidence download denied"); const blob = await response.blob(); const url = URL.createObjectURL(blob); const link = document.createElement("a"); link.href = url; link.download = evidence.find(x => x.id === id)?.filename ?? "evidence"; link.click(); URL.revokeObjectURL(url); }
  async function reassess() { if (!taskID || !findingID || !targetID || !scopeID || !reason || !endpoint || !vulnerabilityContext || !procedure || !evidenceRef || !/^[a-fA-F0-9]{64}$/.test(evidenceDigest)) throw new Error("Complete task, finding, scope, procedure and evidence fields"); const at = new Date().toISOString(); const result = await call<{ id: string }>(org + "/reassessments", "POST", { targetID, findingID, scopeID, sourceTool: "MANUAL", startedAt: at, finishedAt: at, artifactRef: evidenceRef, coverage: [{ taskID, endpoint, method, vulnerabilityContext, procedure, observedState, evidenceRef, evidenceDigest, limitations: "none documented" }] }); setRunID(result.id); setMessage("Offline reassessment recorded: " + result.id); }

  return <section className="mt-8 space-y-4 rounded border bg-white p-4" aria-labelledby="remediation-title">
    <h2 id="remediation-title" className="text-xl font-semibold">Remediation and verification</h2>
    {error && <p role="alert" className="rounded bg-red-50 p-3 text-red-800">{error}</p>}
    {message && <p role="status" className="rounded bg-green-50 p-3 text-green-800">{message}</p>}
    <label className="block">Organization <select className="ml-2 rounded border p-2" value={organization} onChange={e => { setOrganization(e.target.value); setTask(null); }}><option value="">Select</option>{organizations.map(x => <option key={x.id} value={x.id}>{x.name}</option>)}</select></label>
    {can("remediation.read") && <><button disabled={busy} className="rounded border px-3 py-2" onClick={() => run(loadTasks)}>Load tasks</button><ul>{tasks.map(x => <li key={x.id}><button className="underline" onClick={() => { setTaskID(x.id); setTask(null); }}>{x.id}</button> · {x.state} · finding {x.finding_id}</li>)}</ul></>}
    <label className="block">Finding ID <input className="w-full rounded border p-2" value={findingID} onChange={e => setFindingID(e.target.value)} /></label>
    <label className="block">Task ID <input className="w-full rounded border p-2" value={taskID} onChange={e => setTaskID(e.target.value)} /></label>
    {can("remediation.read") && <button disabled={busy} className="rounded border px-3 py-2" onClick={() => run(loadTask)}>Load task and history</button>}
    {task && <p>Task {task.id}: {task.state}; assignee {task.assignee_id}; version {task.version}</p>}
    <label className="block">Developer user ID <input className="w-full rounded border p-2" value={assigneeID} onChange={e => setAssigneeID(e.target.value)} /></label>
    <label className="block">Action justification <textarea className="w-full rounded border p-2" value={reason} onChange={e => setReason(e.target.value)} /></label>
    {can("remediation.assign") && <div className="flex gap-2"><button disabled={busy} className="rounded border px-3 py-2" onClick={() => run(async () => { const x = await call<{ id: string }>(org + "/remediation-tasks", "POST", { findingID, assigneeID, reason }); setTaskID(x.id); setMessage("Task assigned"); await loadTasks(); })}>Assign task</button><button disabled={busy || !task} className="rounded border px-3 py-2" onClick={() => run(() => mutate(taskPath + "/reassign", { assigneeID, reason, version: task?.version }, "Task reassigned"))}>Reassign task</button></div>}
    {can("remediation.progress.update") && task && <div className="flex gap-2">{["IN_PROGRESS", "SUBMITTED"].map(state => <button key={state} disabled={busy} className="rounded border px-3 py-2" onClick={() => run(() => mutate(taskPath + "/progress", { state, version: task.version, reason }, "Task updated"))}>{state}</button>)}</div>}
    {can("remediation.note.add") && <div><label className="block">Remediation note <textarea className="w-full rounded border p-2" value={note} onChange={e => setNote(e.target.value)} /></label><button disabled={busy} className="rounded border px-3 py-2" onClick={() => run(() => mutate(taskPath + "/notes", { note }, "Note saved"))}>Add note</button></div>}
    {can("remediation.evidence.add") && <div><label>Evidence file (PDF, PNG, JPEG, TXT, JSON or LOG, max 10 MiB) <input type="file" accept=".pdf,.png,.jpg,.jpeg,.txt,.json,.log" onChange={e => setFile(e.target.files?.[0] ?? null)} /></label><button disabled={busy || !file} className="rounded border px-3 py-2" onClick={() => run(upload)}>Upload private evidence</button></div>}
    {can("remediation.read") && <><h3 className="font-semibold">Evidence metadata</h3><ul>{evidence.map(x => <li key={x.id}>{x.filename} · {x.size} bytes · SHA-256 {x.sha256} {can("remediation.evidence.read") && <button className="underline" onClick={() => run(() => download(x.id))}>Download</button>}</li>)}</ul><h3 className="font-semibold">Task history</h3><ul>{events.map((x, i) => <li key={i}>{x.event}: {x.from} → {x.to} · {x.reason} · {x.created_at}</li>)}</ul><h3 className="font-semibold">Remediation notes</h3><ul>{notes.map(x => <li key={x.id}>{x.note} · {x.author_id} · {x.created_at}</li>)}</ul><h3 className="font-semibold">Verification history</h3><ul>{verifications.map(x => <li key={x.id}>{x.outcome} · {x.justification} · {x.verified_at}</li>)}</ul></>}
    {can("reassessment.create") && <div className="space-y-2"><h3 className="font-semibold">Offline reassessment</h3><p>Enter an approved scope and independent verification evidence. Scanner execution is disabled.</p><label className="block">Target ID <input className="w-full rounded border p-2" value={targetID} onChange={e => setTargetID(e.target.value)} /></label><label className="block">Scope ID <input className="w-full rounded border p-2" value={scopeID} onChange={e => setScopeID(e.target.value)} /></label><label className="block">Exact endpoint <input className="w-full rounded border p-2" value={endpoint} onChange={e => setEndpoint(e.target.value)} /></label><label className="block">HTTP method <input className="w-full rounded border p-2" value={method} onChange={e => setMethod(e.target.value)} /></label><label className="block">Source vulnerability identifier <input className="w-full rounded border p-2" value={vulnerabilityContext} onChange={e => setVulnerabilityContext(e.target.value)} /></label><label className="block">Verification procedure <textarea className="w-full rounded border p-2" value={procedure} onChange={e => setProcedure(e.target.value)} /></label><label className="block">Observed result <select className="ml-2 rounded border p-2" value={observedState} onChange={e => setObservedState(e.target.value)}>{["REMEDIATED", "PERSISTENT", "INCONCLUSIVE"].map(x => <option key={x}>{x}</option>)}</select></label><label className="block">Private result reference <input className="w-full rounded border p-2" value={evidenceRef} onChange={e => setEvidenceRef(e.target.value)} /></label><label className="block">Result SHA-256 <input className="w-full rounded border p-2" value={evidenceDigest} onChange={e => setEvidenceDigest(e.target.value)} /></label><button disabled={busy} className="rounded border px-3 py-2" onClick={() => run(reassess)}>Record reassessment</button></div>}
    {can("verification.decide") && <div className="space-y-2"><button disabled={busy || !task} className="rounded border px-3 py-2" onClick={() => run(() => mutate(taskPath + "/verification/start", { version: task?.version, reason }, "Verification started"))}>Start verification</button><label className="block">Reassessment run ID <input className="w-full rounded border p-2" value={runID} onChange={e => setRunID(e.target.value)} /></label><label className="block">Outcome <select className="ml-2 rounded border p-2" value={outcome} onChange={e => setOutcome(e.target.value)}>{["PASSED", "FAILED", "INSUFFICIENT_EVIDENCE"].map(x => <option key={x}>{x}</option>)}</select></label><button disabled={busy || !task} className="rounded border px-3 py-2" onClick={() => run(() => mutate(taskPath + "/verification", { runID, outcome, justification: reason, version: task?.version }, "Verification recorded"))}>Record verification</button></div>}
    {can("finding.close") && <button disabled={busy} className="rounded border px-3 py-2" onClick={() => run(async () => { const finding = await call<{ version: number }>(findingPath); await mutate(findingPath + "/close", { version: finding.version, justification: reason }, "Finding closed"); })}>Close finding</button>}
    {can("finding.reopen") && <button disabled={busy} className="rounded border px-3 py-2" onClick={() => run(async () => { const finding = await call<{ version: number }>(findingPath); await mutate(findingPath + "/reopen", { version: finding.version, justification: reason }, "Finding reopened"); })}>Reopen confirmed recurrence</button>}
  </section>;
}
