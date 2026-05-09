import { useEffect, useState } from "react"
import { ActivePanel } from "../../store/app"

interface Command {
  id: string
  label: string
  action: "navigate" | "run"
  target: ActivePanel | "daily-run" | "weekly-run"
}

const COMMANDS: Command[] = [
  { id: "daily", label: "Daily Standup — open panel", action: "navigate", target: "daily" },
  { id: "weekly", label: "Weekly Summary — open panel", action: "navigate", target: "weekly" },
  { id: "settings", label: "Settings", action: "navigate", target: "settings" },
  { id: "daily-run", label: "Trigger standup pipeline now", action: "run", target: "daily-run" },
  { id: "weekly-run", label: "Trigger initiative summary now", action: "run", target: "weekly-run" },
]

interface Props {
  onNavigate: (panel: ActivePanel) => void
  onRun: (target: "daily-run" | "weekly-run") => void
}

export function CommandPalette({ onNavigate, onRun }: Props) {
  const [open, setOpen] = useState(false)
  const [query, setQuery] = useState("")

  useEffect(() => {
    const handler = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.key === "k") {
        e.preventDefault()
        setOpen((o) => !o)
        setQuery("")
      }
      if (e.key === "Escape") setOpen(false)
    }
    document.addEventListener("keydown", handler)
    return () => document.removeEventListener("keydown", handler)
  }, [])

  const filtered = COMMANDS.filter((c) => c.label.toLowerCase().includes(query.toLowerCase()))

  if (!open) return null

  const select = (cmd: Command) => {
    setOpen(false)
    if (cmd.action === "navigate") onNavigate(cmd.target as ActivePanel)
    else onRun(cmd.target as "daily-run" | "weekly-run")
  }

  return (
    <div className="fixed inset-0 z-50 flex items-start justify-center pt-24" onClick={() => setOpen(false)}>
      <div className="bg-slate-800 border border-slate-700 rounded-lg shadow-2xl w-full max-w-md" onClick={(e) => e.stopPropagation()}>
        <input
          autoFocus
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          placeholder="Search commands…"
          className="w-full bg-transparent px-4 py-3 text-sm text-slate-100 outline-none border-b border-slate-700"
        />
        <ul className="max-h-72 overflow-auto py-2">
          {filtered.map((cmd) => (
            <li key={cmd.id}>
              <button
                onClick={() => select(cmd)}
                className="w-full text-left px-4 py-2 text-sm text-slate-300 hover:bg-slate-700"
              >
                {cmd.label}
              </button>
            </li>
          ))}
          {filtered.length === 0 && (
            <li className="px-4 py-2 text-sm text-slate-500">No commands found</li>
          )}
        </ul>
      </div>
    </div>
  )
}
