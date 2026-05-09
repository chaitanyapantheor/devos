import { useState } from "react"
import { Sidebar } from "./components/Sidebar/Sidebar"

export type ActivePanel = "daily" | "weekly" | "settings"

export function App() {
  const [activePanel, setActivePanel] = useState<ActivePanel>("daily")
  return (
    <div className="flex h-screen bg-slate-950 text-slate-100">
      <Sidebar activePanel={activePanel} onNavigate={setActivePanel} />
      <main className="flex-1 overflow-hidden">
        {/* panels render here in later tasks */}
      </main>
    </div>
  )
}

export default App
