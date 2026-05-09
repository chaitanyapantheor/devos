import { useAppStore } from "../store/app"

const BASE = "http://localhost:7474"

export async function runDailyStandup(): Promise<void> {
  useAppStore.getState().resetOutput("daily")
  useAppStore.getState().setStreaming(true)
  await fetch(`${BASE}/api/pipeline/standup`, { method: "POST" })
}

export async function runWeeklySummary(
  initiatives: { name: string; key: string }[]
): Promise<void> {
  useAppStore.getState().resetOutput("weekly")
  useAppStore.getState().setStreaming(true)
  await fetch(`${BASE}/api/pipeline/weekly`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ initiatives }),
  })
}

export async function postToSlack(channel: string, text: string): Promise<void> {
  await fetch(`${BASE}/api/pipeline/post`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ channel, text }),
  })
}
