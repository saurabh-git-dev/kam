import { screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { describe, expect, it } from "vitest"
import { showHistoryOptions } from "../../shared/api/hooks/settings"
import { History } from "./History"
import { renderSettings } from "./testing"

const change = (id: number, at: string, action: string, detail = "", actor = "Claude") => ({
    id,
    at,
    actor,
    action,
    detail,
})

describe("History", () => {
    it("merges a run of one change, drops a bare ID and finds by words", async () => {
        renderSettings(<History />, {
            known: [
                [
                    showHistoryOptions().queryKey,
                    [
                        change(4, "2026-12-29T07:21:00Z", "Changed Pilot's models", "Main models"),
                        change(3, "2026-12-29T07:20:00Z", "Changed Pilot's models", "Chat"),
                        change(2, "2026-12-29T07:19:00Z", "Changed Pilot's models", "Main models"),
                        change(
                            1,
                            "2026-12-28T07:00:00Z",
                            "Changed a bot",
                            "00000000-0000-4000-8000-000000000001",
                        ),
                    ],
                ],
            ],
        })
        expect(screen.getByText("Changed Pilot's models · 3 times")).toBeTruthy()
        expect(screen.getByText("Main models, Chat")).toBeTruthy()
        expect(screen.getByText("Changed a bot")).toBeTruthy()
        expect(screen.queryByText(/00000000/)).toBeNull()
        await userEvent.type(
            screen.getByRole("searchbox", { name: "Find a change or a person" }),
            "bot",
        )
        expect(screen.queryByText(/Changed Pilot's models/)).toBeNull()
    })
})
