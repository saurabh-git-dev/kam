import { act, fireEvent, screen, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"
import { itemsApi } from "../../../../shared/api/hooks/items"
import { dayOnly } from "../../../../shared/lib/dates"
import { threadsOf } from "../../hooks/useItemPanelHistory"
import { Comments } from "./Comments"
import type { Entry } from "./context"
import { Activities } from "./Feed"
import { detailOf, historyFor, panelDefaults, renderPanel } from "./testing"

let at = Date.parse("2026-12-10T09:00:00Z")
const comment = (id: number, change: Partial<Entry> = {}) =>
    ({
        id,
        field: "comment",
        actorId: "p1",
        name: id % 2 ? "Ada" : "Grace",
        newValue: "Comment " + id,
        oldValue: "",
        via: "web",
        at: new Date((at += 60_000)).toISOString(),
        mine: false,
        ...change,
    }) as Entry

const replies = (from: number, count: number, replyTo: number) =>
    Array.from({ length: count }, (_, i) => comment(from + i, { replyTo }))

const dayLines = () =>
    screen.getAllByRole("listitem").filter((one) => one.dataset.dayLine !== undefined)
const list = () =>
    screen
        .getAllByRole("listitem")
        .filter((one) => !dayLines().includes(one))
        .map((one) => one.id)
const drawn = () => list().filter((id) => id.startsWith("comment-"))

describe("Threads of comments", () => {
    it("puts each reply under its comment, also when the comment was deleted", () => {
        const threads = threadsOf([
            comment(1),
            comment(3, { replyTo: 1 }),
            comment(4, { replyTo: 2 }),
            comment(5, { replyTo: 1 }),
        ])
        expect(threads.map((one) => [one.id, one.first?.id, one.replies.map((r) => r.id)])).toEqual(
            [
                [1, 1, [3, 5]],
                [2, undefined, [4]],
            ],
        )
    })
})

describe("The Comments tab", () => {
    const long = [comment(1), ...replies(2, 6, 1)]

    it("folds a long thread to its last replies, and opens it on request", async () => {
        const toggleThread = vi.fn()
        const { commenting } = panelDefaults()
        renderPanel(
            <ol>
                <Comments />
            </ol>,
            {
                canComment: false,
                detail: detailOf({ history: long }),
                commenting: { ...commenting, toggleThread },
            },
        )
        expect(list()).toEqual(["comment-1", "comment-5", "comment-6", "comment-7"])
        const fold = screen.getByRole("button", { name: "Show 3 earlier replies" })
        expect(fold.getAttribute("aria-expanded")).toBe("false")
        await userEvent.click(fold)
        expect(toggleThread).toHaveBeenCalledWith(1)
    })

    it("shows every reply of an open thread", () => {
        const { commenting } = panelDefaults()
        renderPanel(
            <ol>
                <Comments />
            </ol>,
            {
                canComment: false,
                detail: detailOf({ history: long }),
                commenting: { ...commenting, openThreads: new Set([1]) },
            },
        )
        expect(list()).toHaveLength(7)
        expect(screen.getByRole("button", { name: "Show fewer replies" })).toBeTruthy()
    })

    it("does not fold the reply a link points to", () => {
        renderPanel(
            <ol>
                <Comments />
            </ol>,
            { canComment: false, detail: detailOf({ history: long }), linked: "comment-2" },
        )
        expect(list()).toHaveLength(7)
        expect(screen.queryByRole("button", { name: /earlier replies/ })).toBeNull()
    })

    it("keeps the replies of a deleted comment together", () => {
        renderPanel(
            <ol>
                <Comments />
            </ol>,
            { canComment: false, detail: detailOf({ history: replies(4, 2, 2) }) },
        )
        expect(screen.getByText("This comment was deleted.")).toBeTruthy()
        expect(list()).toEqual(["", "comment-4", "comment-5"])
    })

    it("has a line with the day over the first comment of each day, not over replies", () => {
        const day = 24 * 60 * 60 * 1000
        const on = (days: number) => ({ at: new Date(Date.now() - days * day).toISOString() })
        renderPanel(
            <ol>
                <Comments />
            </ol>,
            {
                canComment: false,
                detail: detailOf({
                    history: [
                        comment(1, { at: "2026-03-04T12:00:00Z" }),
                        comment(2, { at: "2026-03-04T12:05:00Z" }),
                        comment(3, on(1)),
                        comment(4, on(0)),
                        comment(5, { ...on(0), replyTo: 1 }),
                    ],
                }),
            },
        )
        expect(dayLines().map((one) => one.textContent)).toEqual([
            dayOnly("2026-03-04T12:00:00Z"),
            "Yesterday",
            "Today",
        ])
        expect(dayLines().map((one) => one.nextElementSibling!.id)).toEqual([
            "comment-1",
            "comment-3",
            "comment-4",
        ])
    })

    it("offers a reply to who may comment, and the delete only for their own", async () => {
        const setReplying = vi.fn()
        const { commenting } = panelDefaults()
        renderPanel(
            <ol>
                <Comments />
            </ol>,
            {
                detail: detailOf({ history: [comment(1), comment(2, { mine: true })] }),
                commenting: { ...commenting, setReplying },
            },
        )
        const first = within(document.getElementById("comment-1")!)
        await userEvent.click(first.getByRole("button", { name: "Reply to Ada" }))
        expect(setReplying).toHaveBeenCalledWith(1)
        await userEvent.click(first.getByRole("button", { name: /^More for the comment/ }))
        expect(screen.getByRole("menuitem", { name: /Copy link/, hidden: true })).toBeTruthy()
        expect(screen.queryByRole("menuitem", { name: /Delete/, hidden: true })).toBeNull()
        await userEvent.keyboard("{Escape}")
        const own = within(document.getElementById("comment-2")!)
        await userEvent.click(own.getByRole("button", { name: /^More for the comment/ }))
        expect(screen.getByRole("menuitem", { name: /Edit/, hidden: true })).toBeTruthy()
        expect(screen.getByRole("menuitem", { name: /Delete/, hidden: true })).toBeTruthy()
    })
})

describe("The Activities tab", () => {
    it("shows each comment as one line, newest first, whose word opens it", async () => {
        const read = vi.spyOn(itemsApi, "textVersions").mockResolvedValue({
            versions: [
                {
                    version: 1,
                    body: "Said once",
                    editedAt: "2026-12-01T10:00:00Z",
                    editedBy: "p1",
                    editor: "Ada",
                },
            ],
        })
        renderPanel(
            <ol>
                <Activities />
            </ol>,
            {
                canComment: false,
                current: "Activities",
                detail: detailOf({ history: [comment(1), comment(2, { replyTo: 1 })] }),
            },
        )
        const lines = screen.getAllByRole("listitem").map((one) => one.textContent)
        expect(lines[0]).toContain("replied to a comment")
        expect(lines[1]).toContain("commented on the item")
        expect(lines.join(" ")).not.toContain("Answers Ada")
        fireEvent.click(screen.getByRole("button", { name: "commented" }))
        expect(await screen.findByText("Comment by Ada")).toBeTruthy()
        expect(screen.getByText("Said once")).toBeTruthy()
        expect(read).toHaveBeenCalledWith(
            expect.objectContaining({ comment: 1 }),
            expect.anything(),
        )
    })
})

describe("A long list of comments", () => {
    // jsdom scrolls nothing: the test says when the earlier comments come near.
    let near: (() => void) | undefined
    beforeEach(() =>
        vi.stubGlobal(
            "IntersectionObserver",
            class {
                constructor(seen: (entries: { isIntersecting: boolean }[]) => void) {
                    near = () => seen([{ isIntersecting: true }])
                }
                observe() {}
                disconnect() {}
            },
        ),
    )
    afterEach(() => vi.unstubAllGlobals())
    const many = Array.from({ length: 70 }, (_, i) => comment(i + 1))
    const show = (linked?: string) =>
        renderPanel(
            <ol>
                <Comments />
            </ol>,
            { canComment: false, detail: detailOf({ history: many }), linked },
        )

    it("draws the newest 30 first and earlier ones in batches as they come near", () => {
        show()
        expect(drawn()).toHaveLength(30)
        expect(drawn()[0]).toBe("comment-41")
        expect(drawn().at(-1)).toBe("comment-70")
        act(() => near?.())
        expect(drawn()).toHaveLength(60)
        act(() => near?.())
        expect(drawn()).toHaveLength(70)
        expect(screen.queryByRole("button", { name: /earlier comments/ })).toBeNull()
    })

    it("offers the earlier comments with a button that does not count them", async () => {
        show()
        const button = screen.getByRole("button", { name: /earlier comments/ })
        expect(button.textContent).toBe("Show earlier comments")
        await userEvent.click(button)
        expect(drawn()).toHaveLength(70)
    })

    it("reads older ones as the first of those read comes near, but not during another read", () => {
        const loadMore = vi.fn()
        const history = historyFor({ history: many.slice(0, 3) }, "Comments")
        const showWith = (change: Partial<typeof history.reading>) => {
            near = undefined
            const reading = { ...history.reading, loadMore, more: true, ...change }
            return renderPanel(
                <ol>
                    <Comments />
                </ol>,
                { history: { ...history, reading } },
            ).unmount
        }
        for (const change of [{ fetching: true }, { error: new Error("no") }, { more: false }]) {
            const leave = showWith(change)
            expect(near).toBeUndefined()
            leave()
        }
        showWith({})
        act(() => near?.())
        expect(loadMore).toHaveBeenCalledTimes(1)
    })

    it("draws an old comment a link points to, and those after it", () => {
        show("comment-5")
        expect(document.getElementById("comment-5")).toBeTruthy()
        expect(drawn()).toHaveLength(66)
    })

    it("has a line over the first new comment", () => {
        renderPanel(
            <ol>
                <Comments />
            </ol>,
            { newFrom: 2, detail: detailOf({ history: [comment(1), comment(2), comment(3)] }) },
        )
        expect(document.getElementById("comment-2")!.previousElementSibling!.textContent).toBe(
            "New",
        )
        expect(screen.getAllByText("New")).toHaveLength(1)
    })
})
