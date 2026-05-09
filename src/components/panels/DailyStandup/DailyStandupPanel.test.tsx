import { describe, it, expect, vi, beforeEach } from "vitest"
import { render, screen } from "@testing-library/react"
import { DailyStandupPanel } from "./DailyStandupPanel"
import { useAppStore } from "../../../store/app"

vi.mock("../../../lib/api", () => ({
  runDailyStandup: vi.fn(),
  postToSlack: vi.fn(),
}))

describe("DailyStandupPanel", () => {
  beforeEach(() => {
    useAppStore.setState({ standupOutput: "", isStreaming: false })
  })

  it("renders Run button", () => {
    render(<DailyStandupPanel />)
    expect(screen.getByRole("button", { name: /run/i })).toBeInTheDocument()
  })

  it("shows output when store has content", () => {
    useAppStore.setState({ standupOutput: "**Yesterday:** Fixed auth" })
    render(<DailyStandupPanel />)
    expect(screen.getByText(/Fixed auth/)).toBeInTheDocument()
  })

  it("shows Post to Slack button when output is present", () => {
    useAppStore.setState({ standupOutput: "**Yesterday:** done" })
    render(<DailyStandupPanel />)
    expect(screen.getByRole("button", { name: /post to slack/i })).toBeInTheDocument()
  })
})
