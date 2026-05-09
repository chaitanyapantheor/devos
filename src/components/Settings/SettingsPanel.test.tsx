import { describe, it, expect } from "vitest"
import { render, screen, fireEvent } from "@testing-library/react"
import { SettingsPanel } from "./SettingsPanel"

describe("SettingsPanel", () => {
  it("renders credential fields", () => {
    render(<SettingsPanel />)
    expect(screen.getByLabelText(/jira base url/i)).toBeInTheDocument()
    expect(screen.getByLabelText(/jira email/i)).toBeInTheDocument()
    expect(screen.getByLabelText(/jira token/i)).toBeInTheDocument()
    expect(screen.getByLabelText(/github token/i)).toBeInTheDocument()
    expect(screen.getByLabelText(/slack token/i)).toBeInTheDocument()
  })

  it("saves credentials to localStorage on Save", () => {
    render(<SettingsPanel />)
    fireEvent.change(screen.getByLabelText(/jira base url/i), { target: { value: "https://acme.atlassian.net" } })
    fireEvent.click(screen.getByRole("button", { name: /save/i }))
    const saved = JSON.parse(localStorage.getItem("devos:credentials") || "{}")
    expect(saved["JIRA_BASE_URL"]).toBe("https://acme.atlassian.net")
  })

  it("renders initiative management section", () => {
    render(<SettingsPanel />)
    expect(screen.getByText(/initiatives/i)).toBeInTheDocument()
    expect(screen.getByRole("button", { name: /add initiative/i })).toBeInTheDocument()
  })

  it("renders prompt template fields", () => {
    render(<SettingsPanel />)
    expect(screen.getByLabelText(/daily standup template/i)).toBeInTheDocument()
    expect(screen.getByLabelText(/weekly summary template/i)).toBeInTheDocument()
  })

  it("saves custom prompt template", () => {
    render(<SettingsPanel />)
    const field = screen.getByLabelText(/daily standup template/i)
    fireEvent.change(field, { target: { value: "Custom prompt" } })
    fireEvent.click(screen.getByRole("button", { name: /save/i }))
    const saved = JSON.parse(localStorage.getItem("devos:templates") || "{}")
    expect(saved["daily"]).toBe("Custom prompt")
  })
})
