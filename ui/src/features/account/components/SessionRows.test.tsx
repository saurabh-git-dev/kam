import { render, screen, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, describe, expect, it, vi } from "vitest"
import { setShow } from "../../../shared/lib/confirm"
import { SessionRows } from "./SessionRows"

afterEach(() => setShow(undefined))

const sessionOf = (id: string, device: string, usedAt: string, current = false) => ({
    id,
    current,
    device,
    provider: "",
    createdAt: usedAt,
    usedAt,
})

const rows = () => within(screen.getByRole("list", { name: "Sessions" })).getAllByRole("listitem")

describe("The session rows", () => {
    it("group one browser's sessions, show the latest five, and revoke a group at once", async () => {
        setShow((_question, go) => go())
        const onEnd = vi.fn()
        const sessions = [
            sessionOf("me", "Chrome on Windows", "2026-12-09T10:00:00Z", true),
            sessionOf("c1", "Chrome on Windows", "2026-12-08T10:00:00Z"),
            sessionOf("c2", "Chrome on Windows", "2026-12-07T10:00:00Z"),
            ...["Firefox", "Safari", "Edge", "Opera", "Brave"].map((name, i) =>
                sessionOf(name, name + " on Mac", "2026-12-0" + (6 - i) + "T10:00:00Z"),
            ),
        ]
        render(<SessionRows sessions={sessions} busy={false} onEnd={onEnd} />)
        expect(rows()).toHaveLength(5)
        expect(rows()[0].textContent).toContain("This device")
        expect(rows()[1].textContent).toContain("2 sessions")
        await userEvent.click(within(rows()[1]).getByRole("button", { name: "Revoke all" }))
        expect(onEnd.mock.calls.map(([one]) => one.id)).toEqual(["c1", "c2"])
        await userEvent.click(screen.getByRole("button", { name: "Show all 7" }))
        expect(rows()).toHaveLength(7)
    })
})
