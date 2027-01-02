import { QueryClient } from "@tanstack/react-query"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"
import { forgetCopy, keepCopy, restoreCopy } from "./localCopy"

const me = { id: "p1", instance: "kam.example" }

function signedIn(who = me) {
    const client = new QueryClient()
    const stop = keepCopy(client)
    client.setQueryData(["me"], who)
    return { client, stop }
}

beforeEach(() => vi.useFakeTimers())
afterEach(() => {
    vi.useRealTimers()
    forgetCopy()
})

describe("the local copy", () => {
    it("draws the lists at once on the next visit, dates and all", () => {
        const { client, stop } = signedIn()
        const due = new Date("2027-01-02T10:00:00Z")
        client.setQueryData(["projects", "default"], [{ key: "ATL", due }])
        client.setQueryData(["detail", "/items/1"], { title: "Not kept" })
        vi.advanceTimersByTime(1000)
        stop()
        const next = new QueryClient()
        restoreCopy(next)
        expect(next.getQueryData(["projects", "default"])).toEqual([{ key: "ATL", due }])
        expect(next.getQueryData(["detail", "/items/1"])).toBeUndefined()
        expect(Object.keys(localStorage).some((key) => key.includes("p1"))).toBe(true)
    })

    it("brings maps and sets back as they were, and asks for them again", () => {
        const { client, stop } = signedIn()
        const counts = { byProject: new Map([["ATL", 2]]), seen: new Set(["i1"]) }
        client.setQueryData(["unread-changes", "default", "/counts"], counts)
        vi.advanceTimersByTime(1000)
        stop()
        const next = new QueryClient()
        restoreCopy(next)
        expect(next.getQueryData(["unread-changes", "default", "/counts"])).toEqual(counts)
        expect(next.getQueryState(["unread-changes", "default", "/counts"])?.isInvalidated).toBe(
            true,
        )
    })

    it("keeps a change made just before the page closes", () => {
        const { client, stop } = signedIn()
        client.setQueryData(["projects", "default"], [{ key: "WEB" }])
        window.dispatchEvent(new Event("pagehide"))
        stop()
        const next = new QueryClient()
        restoreCopy(next)
        expect(next.getQueryData(["projects", "default"])).toEqual([{ key: "WEB" }])
    })

    it("keeps only the last three boards", () => {
        const { client, stop } = signedIn()
        for (const key of ["A", "B", "C", "D"]) {
            vi.advanceTimersByTime(10)
            client.setQueryData(["board", "default", key, ""], { key })
        }
        vi.advanceTimersByTime(1000)
        stop()
        const next = new QueryClient()
        restoreCopy(next)
        expect(next.getQueryData(["board", "default", "A", ""])).toBeUndefined()
        expect(next.getQueryData(["board", "default", "D", ""])).toEqual({ key: "D" })
    })

    it("drops the last person's copy when someone else signs in", () => {
        const first = signedIn()
        first.client.setQueryData(["my-work", "default"], ["theirs"])
        vi.advanceTimersByTime(1000)
        first.stop()
        const client = new QueryClient()
        restoreCopy(client)
        const stop = keepCopy(client)
        client.setQueryData(["me"], { id: "p2", instance: me.instance })
        vi.advanceTimersByTime(1000)
        stop()
        expect(client.getQueryData(["my-work", "default"])).toBeUndefined()
        expect(Object.keys(localStorage).some((key) => key.includes("p1"))).toBe(false)
    })

    it("is gone after forgetCopy, as on sign-out", () => {
        const { client, stop } = signedIn()
        client.setQueryData(["my-work", "default"], ["mine"])
        vi.advanceTimersByTime(1000)
        stop()
        forgetCopy()
        const next = new QueryClient()
        restoreCopy(next)
        expect(next.getQueryData(["my-work", "default"])).toBeUndefined()
    })
})
