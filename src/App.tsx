import { useEffect } from "react"
import { useAppStore } from "./store/app"
import { Sidebar } from "./components/Sidebar/Sidebar"
import { DailyStandupPanel } from "./components/panels/DailyStandup/DailyStandupPanel"
import { WeeklySummaryPanel } from "./components/panels/WeeklySummary/WeeklySummaryPanel"
import { SettingsPanel } from "./components/Settings/SettingsPanel"
import { CommandPalette } from "./components/CommandPalette/CommandPalette"
import { connectWS } from "./lib/ws"
import { runDailyStandup } from "./lib/api"

export default function App() {
  const { activePanel, setActivePanel } = useAppStore()

  useEffect(() => { connectWS() }, [])

  const handleRun = (target: "daily-run" | "weekly-run") => {
    if (target === "daily-run") {
      setActivePanel("daily")
      const today = new Date().toISOString().slice(0, 10)
      const yesterday = new Date(Date.now() - 86400000).toISOString().slice(0, 10)
      runDailyStandup(yesterday, today)
    } else {
      setActivePanel("weekly")
      // Weekly requires initiative selection — just navigate to panel
    }
  }

  return (
    <div className="flex h-screen bg-slate-950 text-slate-100">
      <CommandPalette onNavigate={setActivePanel} onRun={handleRun} />
      <Sidebar activePanel={activePanel} onNavigate={setActivePanel} />
      <main className="flex-1 overflow-hidden">
        {activePanel === "daily" && <DailyStandupPanel />}
        {activePanel === "weekly" && <WeeklySummaryPanel />}
        {activePanel === "settings" && <SettingsPanel />}
      </main>
    </div>
  )
}
