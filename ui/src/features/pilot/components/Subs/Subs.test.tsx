import type { SessionFacts } from "@kam/api"
import { render, screen, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { describe, expect, it, vi } from "vitest"
import { SubsContext } from "./context"
import { countsOf, SubBlock } from "./SubBlock"
import { lineOf, worst } from "./states"

const sub = (id: string, more: Partial<SessionFacts> = {}): SessionFacts => ({
    id,
    title: "Task " + id,
    kind: "sub",
    state: "done",
    failure: "",
    role: "main",
    model: "claude",
    startedAt: "2026-12-29T10:00:00Z",
    endedAt: "2026-12-29T10:01:12Z",
    usedAt: "2026-12-29T10:01:12Z",
    tokens: 100,
    cost: 0.04,
    lastStep: "",
    resultStart: "Found " + id,
    notes: 0,
    ...more,
})

const block = (subs: SessionFacts[] | undefined, ids: string[], collectors = false) => {
    const open = vi.fn()
    render(
        <SubsContext value={{ subs, open, advise: vi.fn() }}>
            <SubBlock ids={ids} collectors={collectors} />
        </SubsContext>,
    )
    return open
}

describe("a sub session's card", () => {
    it("shows the task, the state, the time and cost, and opens on a click", async () => {
        const open = block([sub("a")], ["a"])
        const card = screen.getByRole("button", { name: /Task a/ })
        expect(within(card).getByRole("img", { name: "Done" })).toBeTruthy()
        expect(card.textContent).toContain("Sub session")
        expect(card.textContent).toContain("1 min 12 s · $0.04")
        expect(card.textContent).toContain("Found a")
        await userEvent.click(card)
        expect(open).toHaveBeenCalledWith("a")
    })

    it("says why one has no result, in its own words for each end", () => {
        expect(lineOf(sub("a", { state: "empty", notes: 3 }))).toBe(
            "It looked things up and wrote nothing. It kept 3 notes.",
        )
        expect(lineOf(sub("a", { state: "failed", failure: "The model is not reachable." }))).toBe(
            "The model is not reachable.",
        )
        expect(lineOf(sub("a", { resultStart: "PCK has **5 open** items.\n\n| Key |" }))).toBe(
            "PCK has 5 open items. Key",
        )
        expect(lineOf(sub("a", { state: "working", lastStep: "Read ATL-212" }))).toBe(
            "Read ATL-212",
        )
        expect(lineOf(sub("a", { state: "timed_out", notes: 1 }))).toContain("It kept 1 note.")
    })

    it("says so when the sub session is gone", () => {
        block([], ["gone"])
        expect(screen.getByText("This sub session is no longer there.")).toBeTruthy()
    })
})

describe("several from one step", () => {
    it("stay open with a count while one works or needs a look", () => {
        block(
            [sub("a"), sub("b", { state: "working", endedAt: null }), sub("c", { state: "empty" })],
            ["a", "b", "c"],
            true,
        )
        const header = screen.getByRole("button", {
            name: "3 collectors · 1 working · 1 done · 1 ended without an answer",
        })
        expect(header.getAttribute("aria-expanded")).toBe("true")
        expect(screen.getByRole("button", { name: /Task c/ })).toBeTruthy()
    })

    it("fold to one line once all are done", () => {
        block([sub("a"), sub("b")], ["a", "b"])
        const header = screen.getByRole("button", { name: "2 sub sessions · all done" })
        expect(header.getAttribute("aria-expanded")).toBe("false")
        expect(screen.queryByRole("button", { name: /Task a/ })).toBeNull()
    })

    it("count each state and find the worst", () => {
        expect(countsOf([sub("a", { state: "failed" })], false)).toBe("1 sub session · 1 failed")
        expect(worst(["done", "working", "empty"])).toBe("empty")
        expect(worst(["done", "working"])).toBe("working")
        expect(worst(["done", "stopped"])).toBeUndefined()
    })
})
