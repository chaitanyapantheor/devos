import { useState } from "react"
import { useAppStore } from "../../../store/app"
import { runDailyStandup, postToSlack } from "../../../lib/api"
import { Button } from "../../ui/button"
import { Textarea } from "../../ui/textarea"
import { Play, Send } from "lucide-react"

const DEFAULT_CHANNEL = "#standup"

function isoDate(d: Date) {
  return d.toISOString().slice(0, 10)
}

function defaultDates() {
  const today = new Date()
  const yesterday = new Date(today)
  yesterday.setDate(today.getDate() - 1)
  return { start: isoDate(yesterday), end: isoDate(today) }
}

export function DailyStandupPanel() {
  const { standupOutput, isStreaming, setOutput } = useAppStore()
  const [channel, setChannel] = useState(DEFAULT_CHANNEL)
  const [posting, setPosting] = useState(false)
  const [dates, setDates] = useState(defaultDates)

  const handleRun = async () => {
    await runDailyStandup(dates.start, dates.end)
  }

  const handlePost = async () => {
    if (!standupOutput) return
    setPosting(true)
    try {
      await postToSlack(channel, standupOutput)
    } finally {
      setPosting(false)
    }
  }

  return (
    <div className="flex flex-col h-full">
      <div className="flex items-center justify-between px-6 py-4 border-b border-slate-800">
        <div>
          <h1 className="text-base font-semibold">Daily Standup</h1>
          <p className="text-xs text-slate-500">Jira + GitHub → Claude</p>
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
          <Button onClick={handleRun} disabled={isStreaming} size="sm">
            <Play size={14} className="mr-1" />
            {isStreaming ? "Running…" : "Run"}
          </Button>
        </div>
      </div>

      <div className="flex-1 overflow-auto px-6 py-4">
        {standupOutput ? (
          <Textarea
            value={standupOutput}
            onChange={(e) => setOutput("daily", e.target.value)}
            className="min-h-48 bg-slate-900 border-slate-700 font-mono text-sm resize-none"
          />
        ) : (
          <div className="flex items-center justify-center h-32 text-slate-600 text-sm">
            {isStreaming ? "Generating…" : "Hit Run to generate today's standup"}
          </div>
        )}
      </div>

      {standupOutput && (
        <div className="flex items-center gap-3 px-6 py-3 border-t border-slate-800">
          <input
            value={channel}
            onChange={(e) => setChannel(e.target.value)}
            className="bg-slate-800 border border-slate-700 rounded px-3 py-1 text-sm text-slate-300 w-40"
            placeholder="#channel"
          />
          <div className="flex-1" />
          <Button onClick={handlePost} disabled={posting} variant="default" size="sm">
            <Send size={14} className="mr-1" />
            {posting ? "Posting…" : "Post to Slack"}
          </Button>
        </div>
      )}
    </div>
  )
}
