import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { act, renderHook } from "@testing-library/react"
import type { ReactNode } from "react"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"
import { itemsApi } from "../../../shared/api/hooks/items"
import type { LiveChange } from "../../board/liveChanges"
import type { ItemTab } from "../components/ItemPanel/context"
import { useItemPanelReads } from "./useItemPanelReads"

const change = (id: number, field: string): LiveChange => ({
    id,
    itemId: "i1",
    number: 7,
    field,
    at: "2026-12-20T09:00:00Z",
    actorName: "Kai",
    mentionsMe: false,
    newValue: "",
    commentId: null,
    reaction: "",
})
const comment = change(5, "comment")
const status = change(6, "state")

let inFront = true
beforeEach(() => {
    vi.useFakeTimers()
    inFront = true
    vi.spyOn(document, "hasFocus").mockImplementation(() => inFront)
})
afterEach(() => {
    vi.useRealTimers()
    vi.restoreAllMocks()
    document.body.replaceChildren()
})

const box = (top: number, bottom: number) => () => ({ top, bottom }) as DOMRect

async function open(props: { unread: LiveChange[]; current: ItemTab; quiet?: boolean }, top = 100) {
    const markRead = vi.fn()
    const feed = { current: document.createElement("div") }
    feed.current.getBoundingClientRect = box(0, 500)
    const line = document.createElement("li")
    line.id = "comment-5"
    line.getBoundingClientRect = () => box(top, top + 80)()
    document.body.append(line)
    const client = new QueryClient()
    const wrapper = ({ children }: { children: ReactNode }) => (
        <QueryClientProvider client={client}>{children}</QueryClientProvider>
    )
    const at = { key: "ATL", item: "i1" }
    const hook = renderHook(
        (each: typeof props) =>
            useItemPanelReads({ opened: true, at, workspace: "main", markRead, feed, ...each }),
        { initialProps: props, wrapper },
    )
    await pass(1)
    return { hook, markRead, scroll: (to: number) => (top = to) }
}
const pass = (time: number) => act(() => vi.advanceTimersByTimeAsync(time))

describe("What an open item marks as read", () => {
    beforeEach(() => {
        vi.spyOn(itemsApi, "viewItem").mockResolvedValue(undefined)
    })

    it("reads a comment after a second on screen, with no pointer or scroll", async () => {
        const { markRead } = await open({ unread: [comment], current: "Comments" })
        await pass(700)
        expect(markRead).not.toHaveBeenCalled()
        await pass(600)
        expect(markRead.mock.calls).toEqual([[[comment]]])
    })

    it("reads a reaction to the person's comment where that comment is, not on opening", async () => {
        const reaction = { ...change(9, "reaction"), commentId: 5, reaction: "👍" }
        const { hook, markRead } = await open({ unread: [reaction], current: "Overview" })
        await pass(5_000)
        expect(markRead).not.toHaveBeenCalled()
        expect(hook.result.current.unreadComments).toEqual([5])
        hook.rerender({ unread: [reaction], current: "Comments" })
        await pass(1_300)
        expect(markRead.mock.calls).toEqual([[[reaction]]])
    })

    it("leaves a comment unread in another tab, off screen, or in a window behind", async () => {
        const other = await open({ unread: [comment], current: "Overview" })
        await pass(5_000)
        expect(other.markRead).not.toHaveBeenCalled()
        document.body.replaceChildren()
        const below = await open({ unread: [comment], current: "Comments" }, 480)
        await pass(5_000)
        expect(below.markRead).not.toHaveBeenCalled()
        below.scroll(200)
        await pass(1_300)
        expect(below.markRead).toHaveBeenCalledTimes(1)
        document.body.replaceChildren()
        inFront = false
        const behind = await open({ unread: [comment], current: "Comments" })
        await pass(5_000)
        expect(behind.markRead).not.toHaveBeenCalled()
    })

    it("tells a change that arrives and reads it after two seconds, but never a comment", async () => {
        const { hook, markRead } = await open({ unread: [], current: "Overview" })
        hook.rerender({ unread: [comment, status], current: "Overview" })
        expect(hook.result.current.notices).toEqual([comment, status])
        await pass(1_500)
        expect(markRead).not.toHaveBeenCalled()
        await pass(1_000)
        expect(markRead.mock.calls).toEqual([[[status]]])
    })

    it("puts a notice away without reading its comment, and tells none when they are off", async () => {
        const { hook, markRead } = await open({ unread: [comment], current: "Overview" })
        act(() => hook.result.current.dismiss())
        expect(hook.result.current.notices).toEqual([])
        expect(hook.result.current.unreadComments).toEqual([5])
        expect(markRead).not.toHaveBeenCalled()
        const off = await open({ unread: [comment], current: "Comments", quiet: true })
        expect(off.hook.result.current.notices).toEqual([])
        await pass(1_300)
        expect(off.markRead).toHaveBeenCalledTimes(1)
    })

    it("does not send what could not be marked again and again", async () => {
        const { markRead } = await open({ unread: [comment], current: "Comments" })
        await pass(10_000)
        expect(markRead).toHaveBeenCalledTimes(1)
    })
})

it("says when the opening could not be recorded", async () => {
    vi.spyOn(itemsApi, "viewItem").mockRejectedValue(new Error("offline"))
    const { hook } = await open({ unread: [], current: "Overview" })
    await pass(10_000)
    expect(hook.result.current.error?.message).toContain("Could not mark")
})
