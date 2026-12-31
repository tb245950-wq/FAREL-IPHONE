"use client";

import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { createContext, useContext, useEffect, useState } from "react";
import { api, messageOf } from "../lib/api";
import type { Organization, User } from "../lib/types";
import { Button, Loading } from "./ui";

type PortalContext = { user: User; organization: Organization; permissions: string[]; loading: boolean; can: (key: string) => boolean; base: string };
const Context = createContext<PortalContext | null>(null);
export function usePortal() { const value = useContext(Context); if (!value) throw new Error("Portal context missing"); return value; }

const navigation = [
  { href: "/", label: "Overview", permission: "" },
  { href: "/assets", label: "Assets", permission: "target.read" },
  { href: "/targets", label: "Targets & scopes", permission: "target.read", alternative: "scope.approve" },
  { href: "/assessments", label: "Assessments", permission: "assessment.create" },
  { href: "/findings", label: "Findings & risk", permission: "finding.read" },
  { href: "/remediation", label: "Remediation", permission: "remediation.read" },
  { href: "/administration", label: "Administration", permission: "member.read", alternative: "role.list" },
  { href: "/settings", label: "Profile & security", permission: "" },
];

export function PortalShell({ user, children }: { user: User; children: React.ReactNode }) {
  const [organizationID, setOrganizationID] = useState(user.organizations[0].id);
  const [permissions, setPermissions] = useState<string[]>([]);
  const [loading, setLoading] = useState(true);
  const [notice, setNotice] = useState("");
  const [theme, setTheme] = useState<"light" | "dark">("light");
  const [mobile, setMobile] = useState(false);
  const path = usePathname();
  const router = useRouter();
  const organization = user.organizations.find(x => x.id === organizationID) ?? user.organizations[0];

  useEffect(() => {
    const controller = new AbortController();
    const refresh = () => api<string[]>(`/organizations/${organizationID}/permissions`, { signal: controller.signal })
      .then(setPermissions).catch(error => { if (!controller.signal.aborted) { setPermissions([]); setNotice(messageOf(error)); } })
      .finally(() => { if (!controller.signal.aborted) setLoading(false); });
    void refresh();
    window.addEventListener("focus", refresh);
    return () => { controller.abort(); window.removeEventListener("focus", refresh); };
  }, [organizationID, path]);
  useEffect(() => { const expired = () => { router.replace("/login?expired=1"); router.refresh(); }; window.addEventListener("vulnsight:session-expired", expired); return () => window.removeEventListener("vulnsight:session-expired", expired); }, [router]);

  async function logout() {
    try { await api("/auth/logout", { method: "POST" }); router.replace("/login"); router.refresh(); }
    catch (error) { setNotice(messageOf(error)); }
  }
  const can = (key: string) => permissions.includes(key);
  const current = navigation.find(x => x.href === path)?.label ?? "Workspace";
  const items = navigation.filter(x => !x.permission || can(x.permission) || (x.alternative && can(x.alternative)));

  return <Context.Provider value={{ user, organization, permissions, loading, can, base: `/organizations/${organization.id}` }}>
    <div className="app-shell" data-theme={theme}>
      <a className="skip-link" href="#main-content">Skip to content</a>
      <aside className={`app-sidebar ${mobile ? "is-open" : ""}`} aria-label="Main navigation">
        <Link href="/" className="brand" onClick={() => setMobile(false)}><span className="brand-mark">V</span><span>VulnSight<small>Operational workspace</small></span></Link>
        <p className="sidebar-label">WORKSPACE</p>
        <nav className="space-y-1">{items.map(item => <Link key={item.href} href={item.href} aria-current={path === item.href ? "page" : undefined} className="nav-link" onClick={() => setMobile(false)}>{item.label}</Link>)}</nav>
        <div className="sidebar-foot"><span className="online-dot" />Offline assessment workflow<br /><span className="text-xs opacity-70">Active scanning disabled</span></div>
      </aside>
      {mobile && <button className="mobile-backdrop" aria-label="Close navigation" onClick={() => setMobile(false)} />}
      <div className="app-main">
        <header className="app-topbar">
          <div className="flex items-center gap-3"><Button variant="ghost" className="mobile-toggle" aria-label="Open navigation" aria-expanded={mobile} onClick={() => setMobile(!mobile)}>☰</Button><div><p className="text-xs text-muted">Workspace / {current}</p><strong className="text-sm">{organization.name}</strong></div></div>
          <div className="flex flex-wrap items-center justify-end gap-2">
            <label className="sr-only" htmlFor="organization-choice">Organization</label>
            <select id="organization-choice" className="ui-input org-choice" value={organizationID} onChange={event => { setLoading(true); setPermissions([]); setOrganizationID(event.target.value); }} aria-label="Current organization">{user.organizations.map(org => <option value={org.id} key={org.id}>{org.name}</option>)}</select>
            <Button variant="ghost" aria-label={`Switch to ${theme === "light" ? "dark" : "light"} theme`} onClick={() => setTheme(theme === "light" ? "dark" : "light")}>{theme === "light" ? "◐" : "☀"}</Button>
            <details className="profile-menu"><summary className="ui-button ui-button-secondary" aria-label="Account menu">{user.email.split("@")[0]} <span aria-hidden="true">⌄</span></summary><div className="profile-popover"><p className="text-xs text-muted break-all">{user.email}</p><Link href="/settings">Profile & security</Link><button type="button" onClick={() => void logout()}>Sign out</button></div></details>
          </div>
        </header>
        <main id="main-content" className="app-content" key={organizationID}>
          {notice && <p role="alert" className="ui-alert ui-alert-error mb-4">{notice}</p>}
          {loading ? <Loading label="Checking organization access…" /> : children}
        </main>
      </div>
    </div>
  </Context.Provider>;
}

export function PermissionGate({ any, children }: { any: string[]; children: React.ReactNode }) {
  const { can, loading } = usePortal();
  if (loading) return <Loading />;
  if (!any.some(can)) return <div className="ui-card"><h1 className="text-2xl font-semibold">Access denied</h1><p className="mt-2 text-muted">This organization does not grant permission for this screen.</p><Link className="ui-link mt-4 inline-block" href="/">Return to overview</Link></div>;
  return children;
}
