import { useState } from "react"
import { useAppStore } from "../../../store/app"
import { runWeeklySummary, postToSlack } from "../../../lib/api"
import { Button } from "../../ui/button"
import { Textarea } from "../../ui/textarea"
import { Play, Send } from "lucide-react"

interface Initiative { name: string; key: string }

function loadInitiatives(): Initiative[] {
  try {
    return JSON.parse(localStorage.getItem("devos:initiatives") || "[]")
  } catch {
    return []
  }
}

const DEFAULT_CHANNEL = "#eng-weekly"

function isoDate(d: Date) {
  return d.toISOString().slice(0, 10)
}

function defaultDates() {
  const today = new Date()
  const weekAgo = new Date(today)
  weekAgo.setDate(today.getDate() - 7)
  return { start: isoDate(weekAgo), end: isoDate(today) }
}

export function WeeklySummaryPanel() {
  const { weeklyOutput, isStreaming, setOutput } = useAppStore()
  const initiatives = loadInitiatives()
  const [selected, setSelected] = useState<Set<string>>(new Set(initiatives.map((i) => i.key)))
  const [channel, setChannel] = useState(DEFAULT_CHANNEL)
  const [posting, setPosting] = useState(false)
  const [dates, setDates] = useState(defaultDates)

  const toggle = (key: string) =>
    setSelected((prev) => {
      const next = new Set(prev)
      next.has(key) ? next.delete(key) : next.add(key)
      return next
    })

  const handleRun = async () => {
    const chosen = initiatives.filter((i) => selected.has(i.key))
    await runWeeklySummary(chosen, dates.start, dates.end)
  }

  const handlePost = async () => {
    if (!weeklyOutput) return
    setPosting(true)
    try { await postToSlack(channel, weeklyOutput) } finally { setPosting(false) }
  }

  return (
    <div className="flex flex-col h-full">
      <div className="flex items-center justify-between px-6 py-4 border-b border-slate-800">
        <div>
          <h1 className="text-base font-semibold">Weekly Summary</h1>
          <p className="text-xs text-slate-500">By initiative · Jira + GitHub → Claude</p>
        </div>
        <div className="flex items-center gap-2">
          <label className="text-xs text-slate-500">From</label>
          <input
            type="date"
            value={dates.start}
            max={dates.end}
            onChange={(e) => setDates((d) => ({ ...d, start: e.target.value }))}
            className="bg-slate-800 border border-slate-700 rounded px-2 py-1 text-xs text-slate-200"
          />
          <label className="text-xs text-slate-500">To</label>
          <input
            type="date"
            value={dates.end}
            min={dates.start}
            onChange={(e) => setDates((d) => ({ ...d, end: e.target.value }))}
            className="bg-slate-800 border border-slate-700 rounded px-2 py-1 text-xs text-slate-200"
          />
          <Button onClick={handleRun} disabled={isStreaming || selected.size === 0} size="sm">
            <Play size={14} className="mr-1" />
            {isStreaming ? "Running…" : "Run"}
          </Button>
        </div>
      </div>

      {!weeklyOutput && (
        <div className="px-6 py-3 border-b border-slate-800 flex flex-wrap gap-3">
          {initiatives.length === 0 ? (
            <p className="text-xs text-slate-500">No initiatives configured — add them in Settings.</p>
          ) : (
            initiatives.map((i) => (
              <label key={i.key} className="flex items-center gap-2 text-sm text-slate-300 cursor-pointer">
                <input
                  type="checkbox"
                  checked={selected.has(i.key)}
                  onChange={() => toggle(i.key)}
                  className="accent-blue-500"
                />
                {i.name}
              </label>
            ))
          )}
        </div>
      )}

      <div className="flex-1 overflow-auto px-6 py-4">
        {weeklyOutput ? (
          <Textarea
            value={weeklyOutput}
            onChange={(e) => setOutput("weekly", e.target.value)}
            className="min-h-64 bg-slate-900 border-slate-700 font-mono text-sm resize-none"
          />
        ) : (
          <div className="flex items-center justify-center h-32 text-slate-600 text-sm">
            {isStreaming ? "Generating…" : "Select initiatives and hit Run"}
          </div>
        )}
      </div>

      {weeklyOutput && (
        <div className="flex items-center gap-3 px-6 py-3 border-t border-slate-800">
          <input
            value={channel}
            onChange={(e) => setChannel(e.target.value)}
            className="bg-slate-800 border border-slate-700 rounded px-3 py-1 text-sm text-slate-300 w-40"
            placeholder="#channel"
          />
          <div className="flex-1" />
          <Button onClick={handlePost} disabled={posting} size="sm">
            <Send size={14} className="mr-1" />
            {posting ? "Posting…" : "Post to Slack"}
          </Button>
        </div>
      )}
    </div>
  )
}
