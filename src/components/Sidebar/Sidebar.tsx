import { ActivePanel } from "../../store/app"
import { ClipboardList, BarChart3, Settings } from "lucide-react"
import { cn } from "../../lib/utils"

interface Props {
  activePanel: ActivePanel
  onNavigate: (panel: ActivePanel) => void
}

const nav = [
  { id: "daily" as ActivePanel, label: "Daily Standup", icon: ClipboardList },
  { id: "weekly" as ActivePanel, label: "Weekly Summary", icon: BarChart3 },
]

export function Sidebar({ activePanel, onNavigate }: Props) {
  return (
    <aside className="w-48 flex flex-col bg-slate-950 border-r border-slate-800 py-3 px-2">
      <p className="px-2 mb-2 text-xs uppercase tracking-widest text-slate-500">Pipelines</p>
      {nav.map(({ id, label, icon: Icon }) => (
        <button
          key={id}
          onClick={() => onNavigate(id)}
          className={cn(
            "flex items-center gap-2 px-3 py-2 rounded-md text-sm text-left w-full transition-colors",
            activePanel === id
              ? "bg-slate-800 text-slate-100"
              : "text-slate-400 hover:bg-slate-900 hover:text-slate-200"
          )}
        >
          <Icon size={15} />
          {label}
        </button>
      ))}
      <div className="flex-1" />
      <button
        onClick={() => onNavigate("settings")}
        className={cn(
          "flex items-center gap-2 px-3 py-2 rounded-md text-sm text-left w-full transition-colors",
          activePanel === "settings"
            ? "bg-slate-800 text-slate-100"
            : "text-slate-400 hover:bg-slate-900 hover:text-slate-200"
        )}
      >
        <Settings size={15} />
        Settings
      </button>
    </aside>
  )
}
