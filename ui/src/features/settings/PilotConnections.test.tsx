import { fireEvent, screen, waitFor, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"
import type { Connection, ConnectionsAnswer, OwnConnection } from "@kam/api"
import { pilotApi } from "../../shared/api/hooks/pilot"
import { settingsApi } from "../../shared/api/hooks/settings"
import { renderPage } from "../integrations/components/testing"
import { OwnServices, PilotConnections } from "./PilotConnections"

const service = (change: Partial<Connection> = {}): Connection => ({
    allProjects: true,
    enabled: true,
    forEveryone: false,
    headers: [],
    id: "s1",
    loadedAt: "2026-12-01T10:00:00Z",
    name: "Error tracker",
    ownApp: false,
    ownForm: { way: "", headers: [] },
    people: [],
    projects: [],
    roles: [],
    scopes: "",
    signIn: "key",
    signedIn: true,
    tools: [
        {
            about: "Finds issues",
            effect: "reads",
            name: "search",
            on: true,
            problem: "",
            roles: [],
            title: "Search",
        },
        {
            about: "",
            effect: "changes",
            name: "close",
            on: false,
            problem: "",
            roles: [],
            title: "Close issue",
        },
    ],
    url: "https://mcp.example.com/mcp",
    ...change,
})

const answer = (connections: Connection[]): ConnectionsAnswer => ({
    callback: "https://kam.test/callback",
    connections,
    people: [],
    roles: [{ id: "r1", name: "Member" }],
})

beforeEach(() => {
    vi.spyOn(settingsApi, "integrationErrors").mockResolvedValue({ items: [], next: "" })
    vi.spyOn(pilotApi, "aIStatus").mockResolvedValue({
        codeHosts: [],
        enabled: true,
        projects: [],
        models: [],
        chatDefault: null,
        web: false,
    })
})
afterEach(() => vi.restoreAllMocks())

describe("Pilot's other services", () => {
    it("lists each service with its state as an icon and opens it in a dialog", async () => {
        vi.spyOn(pilotApi, "connections").mockResolvedValue(
            answer([service(), service({ id: "s2", name: "Docs", enabled: false })]),
        )
        renderPage(<PilotConnections />)
        const list = await screen.findByRole("list", { name: "Services" })
        expect(within(list).getByRole("img", { name: "1 of 2 tools allowed" })).toBeTruthy()
        expect(within(list).getByRole("img", { name: "Off" })).toBeTruthy()
        await userEvent.click(within(list).getByRole("button", { name: /Error tracker/ }))
        const dialog = await screen.findByRole("dialog", { hidden: true })
        expect(
            within(dialog).getByRole("heading", { name: "Error tracker", hidden: true }),
        ).toBeTruthy()
        expect(
            within(dialog).getByRole("switch", { name: /Close issue/, hidden: true }),
        ).toHaveProperty("disabled", true)
    })

    it("saves a new name with everything else the service had", async () => {
        vi.spyOn(pilotApi, "connections").mockResolvedValue(answer([service()]))
        const change = vi.spyOn(pilotApi, "changeConnection").mockResolvedValue()
        renderPage(<PilotConnections />)
        await userEvent.click(await screen.findByRole("button", { name: /Error tracker/ }))
        const dialog = await screen.findByRole("dialog", { hidden: true })
        const name = within(dialog).getByRole("textbox", { name: "Name", hidden: true })
        fireEvent.change(name, { target: { value: "Tracker" } })
        fireEvent.click(within(dialog).getByRole("button", { name: "Save", hidden: true }))
        await waitFor(() => expect(change).toHaveBeenCalled())
        expect(change.mock.calls[0][0]).toEqual({
            connection: "s1",
            body: expect.objectContaining({ name: "Tracker", enabled: true, roles: [] }),
        })
    })

    it("shows the calls of the activity tab with their outcome as an icon", async () => {
        vi.spyOn(pilotApi, "connections").mockResolvedValue(answer([]))
        vi.spyOn(pilotApi, "toolCalls").mockResolvedValue({
            items: [
                {
                    at: "2026-12-01T10:00:00Z",
                    connection: "s1",
                    connectionName: "Error tracker",
                    id: 1,
                    outcome: "refused",
                    person: "p1",
                    personName: "Ada",
                    tool: "search",
                    toolTitle: "Search",
                },
            ],
            next: "",
        })
        renderPage(<PilotConnections />)
        await userEvent.click(screen.getByRole("tab", { name: "Activity" }))
        const calls = await screen.findByRole("list", { name: "Calls" })
        expect(calls.textContent).toContain("Error tracker · Search")
        expect(within(calls).getByRole("img", { name: "Refused" })).toBeTruthy()
    })
})

const own = (change: Partial<OwnConnection> = {}): OwnConnection => ({
    allowed: true,
    host: "mcp.example.com",
    id: "s1",
    name: "Error tracker",
    ownForm: { way: "bearer", headers: [] },
    signIn: "own_key",
    signedIn: false,
    ...change,
})

describe("someone's own services", () => {
    it("stays away while there are none", async () => {
        const read = vi.spyOn(pilotApi, "ownConnections").mockResolvedValue({ items: [], next: "" })
        const { container } = renderPage(<OwnServices />)
        await waitFor(() => expect(read).toHaveBeenCalled())
        expect(container.textContent).toBe("")
    })

    it("sends an own key from the form that Enter key opens", async () => {
        vi.spyOn(pilotApi, "ownConnections").mockResolvedValue({ items: [own()], next: "" })
        const start = vi.spyOn(pilotApi, "startConnection").mockResolvedValue({ address: "" })
        renderPage(<OwnServices />)
        await userEvent.click(await screen.findByRole("button", { name: "Enter key" }))
        const form = screen.getByRole("form", { name: "Your key for Error tracker" })
        await userEvent.type(within(form).getByLabelText("Key"), "secret")
        await userEvent.click(within(form).getByRole("button", { name: "Save key" }))
        await waitFor(() =>
            expect(start.mock.calls[0][0]).toEqual({
                connection: "s1",
                body: { values: ["secret"] },
            }),
        )
    })
})
