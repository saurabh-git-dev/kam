import type { Entry } from "@kam/api"
import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { render, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { describe, expect, it, vi } from "vitest"
import type { PilotChat } from "../../hooks/usePilotChat"
import { NoWebNote, WebButton } from "./ChatWeb"
import { Answer } from "./Message"

const chat = (change: { allowed?: boolean; on?: boolean; web?: string[] }) =>
    ({
        ai: { data: { web: change.allowed ?? true } },
        web: change.on ?? false,
        setWeb: vi.fn(),
        chosen: { model: { name: "Small", model: "small", web: change.web ?? [] } },
    }) as unknown as PilotChat

const answer = (parts: Entry["parts"]) => (
    <QueryClientProvider client={new QueryClient()}>
        <Answer
            entry={{ at: "2026-12-25T10:00:00Z", role: "assistant", parts }}
            workspace="w"
            chat="c1"
        />
    </QueryClientProvider>
)

describe("the web in a chat", () => {
    it("is offered only where the workspace allows it, and turns on for the chat", async () => {
        const { rerender } = render(<WebButton chat={chat({ allowed: false })} disabled={false} />)
        expect(screen.queryByRole("button", { name: "Web" })).toBeNull()
        const allowed = chat({})
        rerender(<WebButton chat={allowed} disabled={false} />)
        await userEvent.click(screen.getByRole("button", { name: "Web" }))
        expect(allowed.setWeb).toHaveBeenCalledWith(true)
    })

    it("says so when the picked model can't read the web", () => {
        const { rerender } = render(<NoWebNote chat={chat({ on: true })} />)
        expect(screen.getByRole("status").textContent).toContain("Small can't read it")
        rerender(<NoWebNote chat={chat({ on: true, web: ["web_search"] })} />)
        expect(screen.queryByRole("status")).toBeNull()
        rerender(<NoWebNote chat={chat({ on: false })} />)
        expect(screen.queryByRole("status")).toBeNull()
    })

    it("warns only on answers that used the web, and lists what they looked up", async () => {
        const { rerender } = render(answer([{ text: "From kam only." }]))
        expect(screen.queryByText(/used outside websites/)).toBeNull()
        rerender(
            answer([
                { step: { id: "s1", text: "Searched the web for “kam”", web: true } },
                {
                    step: {
                        id: "s2",
                        text: "Read",
                        url: "https://docs.example.com/a",
                        title: "Docs",
                        web: true,
                    },
                },
                { text: "It is kam." },
            ]),
        )
        expect(screen.getByText(/used outside websites/)).toBeTruthy()
        await userEvent.click(screen.getByText("Web: 1 search, 1 page"))
        // The steps above show it too.
        const links = screen.getAllByRole("link", { name: "Docs" })
        expect(links.map((link) => link.getAttribute("href"))).toEqual([
            "https://docs.example.com/a",
            "https://docs.example.com/a",
        ])
    })
})
