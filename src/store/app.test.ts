import { describe, it, expect, beforeEach } from "vitest"
import { useAppStore } from "./app"
import { act } from "@testing-library/react"

describe("useAppStore", () => {
  beforeEach(() => {
    useAppStore.setState({
      activePanel: "daily",
      standupOutput: "",
      weeklyOutput: "",
      isStreaming: false,
    })
  })

  it("sets active panel", () => {
    act(() => useAppStore.getState().setActivePanel("weekly"))
    expect(useAppStore.getState().activePanel).toBe("weekly")
  })

  it("appends streamed chunk", () => {
    act(() => useAppStore.getState().appendChunk("daily", "Hello "))
    act(() => useAppStore.getState().appendChunk("daily", "world"))
    expect(useAppStore.getState().standupOutput).toBe("Hello world")
  })

  it("sets streaming state", () => {
    act(() => useAppStore.getState().setStreaming(true))
    expect(useAppStore.getState().isStreaming).toBe(true)
  })
})
