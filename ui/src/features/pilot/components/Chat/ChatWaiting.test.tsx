import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { render, screen } from "@testing-library/react"
import { describe, expect, it, vi } from "vitest"
import type { PilotChat } from "../../hooks/usePilotChat"
import { Thread } from "./Thread"

describe("What a chat still expects", () => {
    it("shows what waits for Pilot under its answer, and that a sub session still works", () => {
        const chat = {
            workspace: "w",
            place: { id: "c1" },
            chat: { data: {} },
            entries: [],
            visible: [],
            waiting: [
                { at: "2026-12-28T10:00:00Z", role: "user", parts: [{ text: "And the date?" }] },
            ],
            subWorking: true,
            send: { isPending: false },
        }
        render(
            <QueryClientProvider client={new QueryClient()}>
                <Thread chat={chat as unknown as PilotChat} ask={vi.fn()} />
            </QueryClientProvider>,
        )
        expect(screen.getByText("And the date?")).toBeTruthy()
        expect(screen.getByText("Waits for Pilot")).toBeTruthy()
        expect(screen.getByText("A sub session is working")).toBeTruthy()
    })
})
