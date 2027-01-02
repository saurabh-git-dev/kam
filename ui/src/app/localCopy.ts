import type { Query, QueryClient, QueryKey } from "@tanstack/react-query"

// The person's local copy of what pages show first: their answers are kept in the browser, drawn at once on the next
// visit, and refreshed from the server behind them. The copy belongs to one person on one kam and one build of the
// app, and holds only lists the person was shown, never an item's text or files.

const prefix = "kam:copy:"
const ownerKey = "kam:copy-owner"
const maxBytes = 2_000_000
const boardsKept = 3
// The build's own file name changes with every release, so a new version never reads an old copy.
const version = new URL(import.meta.url).pathname

let saving: number | undefined
const restored: QueryKey[] = []

type Me = { id: string; instance: string }
type Entry = { key: QueryKey; data: unknown; at: number }

/** Lists and counts people open often. A board counts only as its own query, not its previews or searches. */
function kept(key: QueryKey) {
    const [root, , project, query] = key
    if (root === "board")
        return (
            typeof project === "string" &&
            typeof query === "string" &&
            !/^(usage|preview)$/.test(query)
        )
    if (root === "inbox") return key[2] === "entries" || key[2] === "unread-count"
    if (root === "unread-changes") return key[2] === "/counts"
    return root === "me" || root === "projects" || root === "members" || root === "my-work"
}

const storageKey = (me: Me) => prefix + me.instance + ":" + me.id + ":" + version

// JSON turns dates into text and maps and sets into empty objects, so they are marked and come back as they were.
function write(value: unknown) {
    return JSON.stringify(value, function (this: Record<string, unknown>, key, plain: unknown) {
        const value = this[key]
        if (value instanceof Date) return { $date: plain }
        if (value instanceof Map) return { $map: [...value] }
        if (value instanceof Set) return { $set: [...value] }
        return plain
    })
}
const only = (value: unknown, mark: string): value is Record<string, unknown> =>
    !!value && typeof value === "object" && mark in value && Object.keys(value).length === 1
const read = (text: string) =>
    JSON.parse(text, (_, value: unknown) => {
        if (only(value, "$date")) return new Date(value.$date as string)
        if (only(value, "$map")) return new Map(value.$map as [unknown, unknown][])
        if (only(value, "$set")) return new Set(value.$set as unknown[])
        return value
    }) as unknown

/** Removes every copy in this browser. With the client, also what the page drew from it, but the person. */
export function forgetCopy(client?: QueryClient) {
    window.clearTimeout(saving)
    for (const key of Object.keys(localStorage))
        if (key.startsWith(prefix) || key === ownerKey) localStorage.removeItem(key)
    for (const key of client ? restored.splice(0) : [])
        if (key[0] !== "me") client?.removeQueries({ queryKey: key, exact: true })
}

function owner(): Me | undefined {
    try {
        return JSON.parse(localStorage.getItem(ownerKey) ?? "null") ?? undefined
    } catch {
        return undefined
    }
}

/** Puts the last person's copy into the cache, as old answers that the pages refresh when they open. */
export function restoreCopy(client: QueryClient) {
    const me = owner()
    const text = me && localStorage.getItem(storageKey(me))
    if (!text) return forgetCopy()
    try {
        for (const entry of read(text) as Entry[]) {
            client.setQueryData(entry.key, entry.data, { updatedAt: entry.at })
            // The copy may have missed the last change before a reload, so every page asks again when it opens.
            client.invalidateQueries({ queryKey: entry.key, exact: true, refetchType: "none" })
            restored.push(entry.key)
        }
    } catch {
        forgetCopy()
    }
}

function save(client: QueryClient) {
    const me = client.getQueryData<Me>(["me"])
    if (!me?.id) return
    const last = owner()
    if (last && (last.id !== me.id || last.instance !== me.instance)) {
        // Someone else signed in: what was drawn from the last person's copy goes.
        forgetCopy(client)
    }
    const answers = client
        .getQueryCache()
        .findAll({
            predicate: (query: Query) => query.state.status === "success" && kept(query.queryKey),
        })
        .toSorted((a, b) => b.state.dataUpdatedAt - a.state.dataUpdatedAt)
    const entries: string[] = []
    let bytes = 0
    let boards = 0
    for (const query of answers) {
        if (query.queryKey[0] === "board" && ++boards > boardsKept) continue
        const one = write({
            key: query.queryKey,
            data: query.state.data,
            at: query.state.dataUpdatedAt,
        })
        // The newest first: what no longer fits is the oldest.
        if (bytes + one.length > maxBytes) continue
        bytes += one.length
        entries.push(one)
    }
    try {
        localStorage.setItem(ownerKey, JSON.stringify({ id: me.id, instance: me.instance }))
        localStorage.setItem(storageKey(me), "[" + entries.join(",") + "]")
    } catch {
        // A full storage keeps no copy; the pages still load from the server.
        forgetCopy()
    }
}

/** Keeps the copy up to date, a second after the answers change. */
export function keepCopy(client: QueryClient) {
    // A change in the last second before the page closes is still kept.
    const flush = () => {
        if (saving === undefined) return
        window.clearTimeout(saving)
        saving = undefined
        save(client)
    }
    window.addEventListener("pagehide", flush)
    const stop = client.getQueryCache().subscribe((event) => {
        if (
            event.type !== "updated" ||
            event.action.type !== "success" ||
            !kept(event.query.queryKey)
        )
            return
        window.clearTimeout(saving)
        saving = window.setTimeout(() => {
            saving = undefined
            save(client)
        }, 1000)
    })
    return () => {
        stop()
        window.removeEventListener("pagehide", flush)
    }
}
