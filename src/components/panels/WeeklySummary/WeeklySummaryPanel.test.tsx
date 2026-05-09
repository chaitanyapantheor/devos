import { describe, it, expect, vi, beforeEach } from "vitest"
import { render, screen } from "@testing-library/react"
import { WeeklySummaryPanel } from "./WeeklySummaryPanel"
import { useAppStore } from "../../../store/app"

vi.mock("../../../lib/api", () => ({
  runWeeklySummary: vi.fn(),
  postToSlack: vi.fn(),
}))

const mockInitiatives = [{ name: "Auth Revamp", key: "AUTH-INIT-1" }]

describe("WeeklySummaryPanel", () => {
  beforeEach(() => {
    useAppStore.setState({ weeklyOutput: "", isStreaming: false })
    localStorage.setItem("devos:initiatives", JSON.stringify(mockInitiatives))
  })

  it("renders initiative checkboxes from localStorage", () => {
    render(<WeeklySummaryPanel />)
    expect(screen.getByText("Auth Revamp")).toBeInTheDocument()
  })

  it("renders Run button", () => {
    render(<WeeklySummaryPanel />)
    expect(screen.getByRole("button", { name: /run/i })).toBeInTheDocument()
  })

  it("shows output when store has content", () => {
    useAppStore.setState({ weeklyOutput: "## Auth Revamp\n**Progress:** Done" })
    render(<WeeklySummaryPanel />)
    expect(screen.getByText(/Auth Revamp/)).toBeInTheDocument()
  })
})
