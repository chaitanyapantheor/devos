import type { ActivePanel } from "../../App"

export function Sidebar(_props: { activePanel: ActivePanel; onNavigate: (p: ActivePanel) => void }) {
  return <aside className="w-48 bg-slate-950 border-r border-slate-800" />
}
