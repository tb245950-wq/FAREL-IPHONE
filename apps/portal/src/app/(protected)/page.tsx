"use client";

import Link from "next/link";
import { usePortal } from "../../components/portal-shell";
import { Card, Empty, PageHeader } from "../../components/ui";

export default function Home() {
  const { organization, can } = usePortal();
  const modules = [
    { title: "Assets & targets", href: "/assets", permission: "target.read", description: "Inventory and authorized assessment boundaries." },
    { title: "Assessments", href: "/assessments", permission: "assessment.create", description: "Review offline runs and import supported reports." },
    { title: "Findings & risk", href: "/findings", permission: "finding.read", description: "Inspect normalized findings and contextual risk." },
    { title: "Remediation", href: "/remediation", permission: "remediation.read", description: "Track assigned work, evidence and verification." },
    { title: "Administration", href: "/administration", permission: "member.read", description: "Manage memberships, roles and approval scopes." },
  ].filter(item => can(item.permission));
  return <>
    <PageHeader eyebrow="VULNSIGHT WORKSPACE" title={`Welcome to ${organization.name}`} description="Move from authorized assessment results to reviewed remediation decisions and evidence-backed verification." />
    <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">{modules.map(item => <Link className="ui-card module-card" href={item.href} key={item.href}><h2 className="text-lg font-semibold">{item.title}</h2><p className="mt-2 text-sm text-muted">{item.description}</p><span className="ui-link mt-5 inline-block">Open module →</span></Link>)}</div>
    {modules.length === 0 && <Empty title="No operational modules assigned">Your administrator can review your organization membership and role.</Empty>}
    <div className="mt-6 grid gap-4 lg:grid-cols-2"><Card title="Operational boundaries"><p className="text-sm text-muted">Active scanning is disabled. Assessment data enters through authorized offline import and scope review. Analyst priority decisions remain separate from ML recommendations.</p></Card><Card title="Dashboard reporting"><p className="text-sm text-muted">Aggregated metrics, trends, exports and audit views await Phase 08 backend capabilities. This screen does not estimate counts from partial records.</p></Card></div>
  </>;
}
