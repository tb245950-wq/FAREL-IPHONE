import type { ButtonHTMLAttributes, InputHTMLAttributes, ReactNode, SelectHTMLAttributes, TextareaHTMLAttributes } from "react";

export function Button({ variant = "primary", className = "", ...props }: ButtonHTMLAttributes<HTMLButtonElement> & { variant?: "primary" | "secondary" | "danger" | "ghost" }) {
  return <button {...props} className={`ui-button ui-button-${variant} ${className}`} />;
}
export function Input({ label, hint, ...props }: InputHTMLAttributes<HTMLInputElement> & { label: string; hint?: string }) {
  return <label className="ui-field"><span>{label}</span><input className="ui-input" {...props} />{hint && <small>{hint}</small>}</label>;
}
export function Select({ label, children, ...props }: SelectHTMLAttributes<HTMLSelectElement> & { label: string; children: ReactNode }) {
  return <label className="ui-field"><span>{label}</span><select className="ui-input" {...props}>{children}</select></label>;
}
export function Textarea({ label, ...props }: TextareaHTMLAttributes<HTMLTextAreaElement> & { label: string }) {
  return <label className="ui-field"><span>{label}</span><textarea className="ui-input min-h-24" {...props} /></label>;
}
export function Card({ title, action, children, className = "" }: { title?: string; action?: ReactNode; children: ReactNode; className?: string }) {
  return <section className={`ui-card ${className}`}>{title && <div className="mb-4 flex items-start justify-between gap-4"><h2 className="text-lg font-semibold">{title}</h2>{action}</div>}{children}</section>;
}
export function Badge({ value, kind = "status" }: { value: string | null | undefined; kind?: "status" | "severity" | "risk" | "priority" | "task" }) {
  const text = value || "Unknown";
  return <span className={`ui-badge ui-badge-${kind}`} data-value={text.toLowerCase()}>{text.replaceAll("_", " ")}</span>;
}
export function Notice({ error, success }: { error?: string; success?: string }) {
  return <>{error && <div className="ui-alert ui-alert-error" role="alert">{error}</div>}{success && <div className="ui-alert ui-alert-success" role="status">{success}</div>}</>;
}
export function Empty({ title, children }: { title: string; children?: ReactNode }) {
  return <div className="ui-empty"><p className="font-semibold">{title}</p>{children && <p className="mt-1 text-sm opacity-75">{children}</p>}</div>;
}
export function Loading({ label = "Loading…" }: { label?: string }) { return <div className="ui-skeleton" role="status" aria-live="polite">{label}</div>; }
export function PageHeader({ eyebrow, title, description, action }: { eyebrow?: string; title: string; description?: string; action?: ReactNode }) {
  return <header className="mb-7 flex flex-wrap items-end justify-between gap-4"><div>{eyebrow && <p className="ui-eyebrow">{eyebrow}</p>}<h1 className="text-3xl font-semibold tracking-tight sm:text-4xl">{title}</h1>{description && <p className="mt-2 max-w-2xl text-sm text-muted">{description}</p>}</div>{action}</header>;
}
export function Table({ headings, children }: { headings: string[]; children: ReactNode }) {
  return <div className="overflow-x-auto rounded-xl border border-line"><table className="w-full min-w-[620px] text-left text-sm"><thead className="bg-soft"><tr>{headings.map(x => <th className="px-4 py-3 font-semibold" key={x} scope="col">{x}</th>)}</tr></thead><tbody className="divide-y divide-line">{children}</tbody></table></div>;
}
export function Pager({ page, count, limit, onChange }: { page: number; count: number; limit: number; onChange: (page: number) => void }) {
  return <nav className="mt-4 flex items-center justify-between gap-3 text-sm" aria-label="Pagination"><span>Page {page} · {count} items shown</span><div className="flex gap-2"><Button variant="secondary" disabled={page <= 1} onClick={() => onChange(page - 1)}>Previous</Button><Button variant="secondary" disabled={count < limit} onClick={() => onChange(page + 1)}>Next</Button></div></nav>;
}
export function Timeline({ items }: { items: { id?: string; title: string; detail?: string; at?: string }[] }) {
  return items.length ? <ol className="ui-timeline">{items.map((item, index) => <li key={item.id ?? index}><strong>{item.title}</strong>{item.detail && <p>{item.detail}</p>}{item.at && <time>{new Date(item.at).toLocaleString()}</time>}</li>)}</ol> : <Empty title="No history yet" />;
}
export function Confirm({ title, detail, onConfirm, children }: { title: string; detail: string; onConfirm: () => void; children: ReactNode }) {
  return <Button variant="danger" onClick={() => { if (window.confirm(`${title}\n\n${detail}`)) onConfirm(); }}>{children}</Button>;
}
