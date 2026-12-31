import type { Comment } from "@kam/api"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"
import { itemsApi } from "../../shared/api/hooks/items"
import { dropOldComments, memoryOutbox, type OutboxRecord } from "../../shared/lib/outbox"
import { unreachable } from "../../shared/lib/request"
import { CommentOutbox } from "./commentOutbox"

const post = vi.spyOn(itemsApi, "comment")
const read = vi.spyOn(itemsApi, "itemComments")
const item = "/api/v1/projects/ATL/items/i1"

beforeEach(() => {
    vi.useFakeTimers()
    post.mockResolvedValue()
    read.mockResolvedValue({ comments: [], next: null })
})
afterEach(() => {
    vi.useRealTimers()
    vi.resetAllMocks()
})

const day = 24 * 60 * 60_000
const kept = (localId: string, change: Partial<OutboxRecord> = {}): OutboxRecord => ({
    author: "me",
    item,
    replyTo: null,
    thread: null,
    body: "Hello",
    attachments: [],
    images: [],
    after: 10,
    localId,
    twins: 0,
    createdAt: Date.now(),
    state: "sending",
    problem: "",
    ...change,
})
async function reload(...records: OutboxRecord[]) {
    const store = memoryOutbox(records)
    const outbox = new CommentOutbox(store)
    return { store, outbox, cutShort: await outbox.load(item, "me") }
}

describe("after a reload", () => {
    it("brings back the person's comments on the item and sends none", async () => {
        const { outbox, cutShort } = await reload(
            kept("a", { state: "failed", problem: "Busy." }),
            kept("b", { createdAt: Date.now() + 1 }),
            kept("c", { author: "p2" }),
            kept("d", { item: item + "2" }),
        )
        expect(outbox.list().map((one) => one.localId)).toEqual(["a", "b"])
        expect(cutShort).toEqual(["b"])
        await expect(outbox.recover("b")).rejects.toThrow()
        await vi.advanceTimersByTimeAsync(60_000)
        expect(outbox.list().map((one) => one.state)).toEqual(["failed", "failed"])
        expect(post).not.toHaveBeenCalled()
    })

    it("drops one that arrived before the reload", async () => {
        const there = { id: 11, author: { id: "me", name: "Ada" }, body: "Hello", replyTo: null }
        read.mockResolvedValue({ comments: [there as Comment], next: null })
        const { store, outbox } = await reload(kept("a"))
        await outbox.recover("a")
        expect(await store.list()).toEqual([])
        expect(post).not.toHaveBeenCalled()
    })

    it("leaves one that another tab sent meanwhile", async () => {
        const { store, outbox } = await reload(kept("a"))
        await store.remove("a")
        await outbox.recover("a")
        expect(read).not.toHaveBeenCalled()
        expect(post).not.toHaveBeenCalled()
    })

    it("sends one with Retry", async () => {
        const { outbox } = await reload(kept("a", { state: "failed" }))
        await outbox.retry("a")
        expect(post).toHaveBeenCalledTimes(1)
    })

    it("forgets comments after two days", async () => {
        const old = kept("old", { createdAt: Date.now() - 2 * day - 1 })
        const recent = kept("recent", { createdAt: Date.now() - 2 * day + 1_000 })
        const { store, outbox } = await reload(old, recent)
        expect(outbox.list().map((one) => one.localId)).toEqual(["recent"])
        await dropOldComments(store)
        expect((await store.list()).map((one) => one.localId)).toEqual(["recent"])
    })
})

describe("two tabs", () => {
    it("holds a lock for the comment while it is tried", async () => {
        const held: string[] = []
        const request = async (name: string, run: () => Promise<void>) => {
            held.push(name)
            await run()
            held.pop()
        }
        vi.stubGlobal("navigator", { locks: { request } })
        const outbox = new CommentOutbox(memoryOutbox())
        post.mockRejectedValueOnce(unreachable())
        const id = await outbox.add(kept("a"))
        const done = outbox.send(id)
        await vi.advanceTimersByTimeAsync(2_000)
        expect(held).toEqual(["kam-outbox:" + id])
        await vi.advanceTimersByTimeAsync(1_000)
        await done
        expect(held).toEqual([])
        vi.unstubAllGlobals()
    })
})
