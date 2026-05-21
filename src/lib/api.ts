import { useAppStore } from "../store/app"

const BASE = "http://localhost:7474"

export async function runDailyStandup(startDate: string, endDate: string): Promise<void> {
  const store = useAppStore.getState()
  store.resetOutput("daily")
  store.setStreaming(true)
  try {
    const res = await fetch(`${BASE}/api/pipeline/standup`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ startDate, endDate }),
    })
    if (!res.ok) throw new Error(`standup failed: ${res.status}`)
  } catch (err) {
    console.error("runDailyStandup:", err)
    useAppStore.getState().setStreaming(false)
  }
}

export async function runWeeklySummary(
  initiatives: { name: string; key: string }[],
  startDate: string,
  endDate: string,
): Promise<void> {
  const store = useAppStore.getState()
  store.resetOutput("weekly")
  store.setStreaming(true)
  try {
    const res = await fetch(`${BASE}/api/pipeline/weekly`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ initiatives, startDate, endDate }),
    })
    if (!res.ok) throw new Error(`weekly failed: ${res.status}`)
  } catch (err) {
    console.error("runWeeklySummary:", err)
    useAppStore.getState().setStreaming(false)
  }
}

export async function postToSlack(channel: string, text: string): Promise<void> {
  const res = await fetch(`${BASE}/api/pipeline/post`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ channel, text }),
  })
  if (!res.ok) throw new Error(`post to Slack failed: ${res.status}`)
}
