import { describe, it, expect, vi } from "vitest"
import { render, screen, fireEvent } from "@testing-library/react"
import { CommandPalette } from "./CommandPalette"

describe("CommandPalette", () => {
  it("is hidden by default", () => {
    render(<CommandPalette onNavigate={vi.fn()} onRun={vi.fn()} />)
    expect(screen.queryByPlaceholderText(/search/i)).not.toBeInTheDocument()
  })

  it("opens on ⌘K keydown", () => {
    render(<CommandPalette onNavigate={vi.fn()} onRun={vi.fn()} />)
    fireEvent.keyDown(document, { key: "k", metaKey: true })
    expect(screen.getByPlaceholderText(/search/i)).toBeInTheDocument()
  })

  it("shows standup and weekly options", () => {
    render(<CommandPalette onNavigate={vi.fn()} onRun={vi.fn()} />)
    fireEvent.keyDown(document, { key: "k", metaKey: true })
    expect(screen.getByText(/daily standup/i)).toBeInTheDocument()
    expect(screen.getByText(/weekly summary/i)).toBeInTheDocument()
  })
})
