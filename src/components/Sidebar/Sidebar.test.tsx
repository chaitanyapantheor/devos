import { describe, it, expect, vi } from "vitest"
import { render, screen, fireEvent } from "@testing-library/react"
import { Sidebar } from "./Sidebar"

describe("Sidebar", () => {
  it("renders pipeline nav items", () => {
    render(<Sidebar activePanel="daily" onNavigate={vi.fn()} />)
    expect(screen.getByText("Daily Standup")).toBeInTheDocument()
    expect(screen.getByText("Weekly Summary")).toBeInTheDocument()
  })

  it("calls onNavigate when item clicked", () => {
    const nav = vi.fn()
    render(<Sidebar activePanel="daily" onNavigate={nav} />)
    fireEvent.click(screen.getByText("Weekly Summary"))
    expect(nav).toHaveBeenCalledWith("weekly")
  })

  it("highlights the active panel", () => {
    render(<Sidebar activePanel="weekly" onNavigate={vi.fn()} />)
    const weeklyItem = screen.getByText("Weekly Summary").closest("button")
    expect(weeklyItem).toHaveClass("bg-slate-800")
  })
})
