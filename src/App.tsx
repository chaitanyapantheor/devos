import { useEffect } from "react"
import { useAppStore } from "./store/app"
import { Sidebar } from "./components/Sidebar/Sidebar"
import { DailyStandupPanel } from "./components/panels/DailyStandup/DailyStandupPanel"
import { WeeklySummaryPanel } from "./components/panels/WeeklySummary/WeeklySummaryPanel"
import { SettingsPanel } from "./components/Settings/SettingsPanel"
import { connectWS } from "./lib/ws"

export default function App() {
  const { activePanel, setActivePanel } = useAppStore()

  useEffect(() => { connectWS() }, [])

  return (
    <div className="flex h-screen bg-slate-950 text-slate-100">
      <Sidebar activePanel={activePanel} onNavigate={setActivePanel} />
      <main className="flex-1 overflow-hidden">
        {activePanel === "daily" && <DailyStandupPanel />}
        {activePanel === "weekly" && <WeeklySummaryPanel />}
        {activePanel === "settings" && <SettingsPanel />}
      </main>
    </div>
  )
}
