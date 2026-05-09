import { useState } from "react"
import { Button } from "../ui/button"
import { Plus, Trash2 } from "lucide-react"

const CRED_KEYS = ["JIRA_BASE_URL", "JIRA_EMAIL", "JIRA_TOKEN", "GITHUB_TOKEN", "SLACK_TOKEN"] as const
const CRED_LABELS: Record<string, string> = {
  JIRA_BASE_URL: "Jira Base URL",
  JIRA_EMAIL: "Jira Email",
  JIRA_TOKEN: "Jira Token",
  GITHUB_TOKEN: "GitHub Token",
  SLACK_TOKEN: "Slack Token",
}

interface Initiative { _id: string; name: string; key: string }

function loadCreds(): Record<string, string> {
  try { return JSON.parse(localStorage.getItem("devos:credentials") || "{}") } catch { return {} }
}
function loadInitiatives(): Initiative[] {
  try {
    const raw: { name: string; key: string; _id?: string }[] = JSON.parse(localStorage.getItem("devos:initiatives") || "[]")
    return raw.map((i) => ({ ...i, _id: i._id ?? crypto.randomUUID() }))
  } catch { return [] }
}
function loadTemplates(): Record<string, string> {
  try { return JSON.parse(localStorage.getItem("devos:templates") || "{}") } catch { return {} }
}

export function SettingsPanel() {
  const [creds, setCreds] = useState<Record<string, string>>(loadCreds)
  const [initiatives, setInitiatives] = useState<Initiative[]>(loadInitiatives)
  const [templates, setTemplates] = useState<Record<string, string>>(loadTemplates)
  const [saved, setSaved] = useState(false)

  const handleSave = () => {
    localStorage.setItem("devos:credentials", JSON.stringify(creds))
    localStorage.setItem("devos:initiatives", JSON.stringify(initiatives))
    localStorage.setItem("devos:templates", JSON.stringify(templates))
    setSaved(true)
    setTimeout(() => setSaved(false), 2000)
  }

  const addInitiative = () =>
    setInitiatives((prev) => [...prev, { _id: crypto.randomUUID(), name: "", key: "" }])

  const updateInitiative = (idx: number, field: keyof Initiative, value: string) =>
    setInitiatives((prev) => prev.map((i, n) => n === idx ? { ...i, [field]: value } : i))

  const removeInitiative = (idx: number) =>
    setInitiatives((prev) => prev.filter((_, n) => n !== idx))

  return (
    <div className="overflow-auto h-full px-6 py-6 max-w-lg">
      <h1 className="text-base font-semibold mb-6">Settings</h1>

      <section className="mb-8">
        <h2 className="text-xs uppercase tracking-widest text-slate-500 mb-4">Credentials</h2>
        <div className="flex flex-col gap-4">
          {CRED_KEYS.map((key) => (
            <div key={key}>
              <label htmlFor={key} className="block text-sm text-slate-300 mb-1">
                {CRED_LABELS[key]}
              </label>
              <input
                id={key}
                type={key.includes("TOKEN") ? "password" : "text"}
                value={creds[key] ?? ""}
                onChange={(e) => setCreds((p) => ({ ...p, [key]: e.target.value }))}
                className="w-full bg-slate-800 border border-slate-700 rounded px-3 py-1.5 text-sm text-slate-200"
                placeholder={key.includes("TOKEN") ? "••••••••" : ""}
              />
            </div>
          ))}
        </div>
      </section>

      <section className="mb-8">
        <div className="flex items-center justify-between mb-4">
          <h2 className="text-xs uppercase tracking-widest text-slate-500">Initiatives</h2>
          <Button onClick={addInitiative} size="sm" variant="outline">
            <Plus size={13} className="mr-1" /> Add Initiative
          </Button>
        </div>
        <div className="flex flex-col gap-3">
          {initiatives.map((init, idx) => (
            <div key={init._id} className="flex gap-2 items-center">
              <input
                value={init.name}
                onChange={(e) => updateInitiative(idx, "name", e.target.value)}
                placeholder="Initiative name"
                className="flex-1 bg-slate-800 border border-slate-700 rounded px-3 py-1.5 text-sm text-slate-200"
              />
              <input
                value={init.key}
                onChange={(e) => updateInitiative(idx, "key", e.target.value)}
                placeholder="Jira key e.g. INIT-1"
                className="w-36 bg-slate-800 border border-slate-700 rounded px-3 py-1.5 text-sm text-slate-200"
              />
              <button onClick={() => removeInitiative(idx)} className="text-slate-500 hover:text-red-400">
                <Trash2 size={14} />
              </button>
            </div>
          ))}
        </div>
      </section>

      <section className="mb-8">
        <h2 className="text-xs uppercase tracking-widest text-slate-500 mb-4">Prompt Templates</h2>
        <div className="flex flex-col gap-4">
          <div>
            <label htmlFor="tpl-daily" className="block text-sm text-slate-300 mb-1">
              Daily Standup Template
            </label>
            <textarea
              id="tpl-daily"
              rows={6}
              value={templates["daily"] ?? ""}
              onChange={(e) => setTemplates((p) => ({ ...p, daily: e.target.value }))}
              placeholder="Leave blank to use the built-in template"
              className="w-full bg-slate-800 border border-slate-700 rounded px-3 py-1.5 text-sm text-slate-200 font-mono resize-y"
            />
          </div>
          <div>
            <label htmlFor="tpl-weekly" className="block text-sm text-slate-300 mb-1">
              Weekly Summary Template
            </label>
            <textarea
              id="tpl-weekly"
              rows={6}
              value={templates["weekly"] ?? ""}
              onChange={(e) => setTemplates((p) => ({ ...p, weekly: e.target.value }))}
              placeholder="Leave blank to use the built-in template"
              className="w-full bg-slate-800 border border-slate-700 rounded px-3 py-1.5 text-sm text-slate-200 font-mono resize-y"
            />
          </div>
        </div>
      </section>

      <Button onClick={handleSave}>{saved ? "Saved!" : "Save"}</Button>
    </div>
  )
}
