import { create } from "zustand"

export type ActivePanel = "daily" | "weekly" | "settings"

interface AppState {
  activePanel: ActivePanel
  standupOutput: string
  weeklyOutput: string
  isStreaming: boolean
  setActivePanel: (panel: ActivePanel) => void
  appendChunk: (pipeline: "daily" | "weekly", chunk: string) => void
  setOutput: (pipeline: "daily" | "weekly", text: string) => void
  setStreaming: (v: boolean) => void
  resetOutput: (pipeline: "daily" | "weekly") => void
}

export const useAppStore = create<AppState>((set) => ({
  activePanel: "daily",
  standupOutput: "",
  weeklyOutput: "",
  isStreaming: false,
  setActivePanel: (panel) => set({ activePanel: panel }),
  appendChunk: (pipeline, chunk) =>
    set((s) =>
      pipeline === "daily"
        ? { standupOutput: s.standupOutput + chunk }
        : { weeklyOutput: s.weeklyOutput + chunk }
    ),
  setOutput: (pipeline, text) =>
    set(pipeline === "daily" ? { standupOutput: text } : { weeklyOutput: text }),
  setStreaming: (v) => set({ isStreaming: v }),
  resetOutput: (pipeline) =>
    set(pipeline === "daily" ? { standupOutput: "" } : { weeklyOutput: "" }),
}))
