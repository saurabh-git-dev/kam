// Comments that were written but have not reached kam yet, kept in this browser (IndexedDB, which also holds files) so
// that a reload or a lost connection does not lose them.

/** An image pasted into the text, which shows it as file:<id>. kam drops one that no saved text shows after a day. */
export type TextImage = { id: string; file: File }

/** A file attached below a text: the file picked, its id once it reached kam, or only the id after a reload. */
export type AttachedFile = { name: string; file?: File; id?: string }

/** A comment as it was written: its text, the files attached below it and the images inside the text. */
export type Written = { body: string; files: AttachedFile[]; images: TextImage[] }

export type OutboxRecord = {
    localId: string
    /** The person who wrote it: only they see it, also when others sign in to this browser. */
    author: string
    /** The address of the item. */
    item: string
    /** The comment it answers, and the first comment of that thread. */
    replyTo: number | null
    thread: number | null
    body: string
    /** Each file has an id once it is uploaded. */
    attachments: AttachedFile[]
    images: TextImage[]
    /** The newest comment when this was written, so what has a higher id came later. Null while that is not known. */
    after: number | null
    /** Other comments with the same text that went out since. A comment in the list may be one of those. */
    twins: number
    createdAt: number
    state: "sending" | "failed"
    /** Why it was not sent, in words for the person. */
    problem: string
}

export type OutboxStore = {
    list: () => Promise<OutboxRecord[]>
    get: (localId: string) => Promise<OutboxRecord | undefined>
    put: (record: OutboxRecord) => Promise<void>
    remove: (localId: string) => Promise<void>
    clear: () => Promise<void>
}

const name = "kam-outbox"
const comments = "comments"
const keptFor = 2 * 24 * 60 * 60_000

function open() {
    return new Promise<IDBDatabase>((resolve, reject) => {
        const request = indexedDB.open(name, 1)
        request.addEventListener("upgradeneeded", () =>
            request.result.createObjectStore(comments, { keyPath: "localId" }),
        )
        request.addEventListener("success", () => resolve(request.result))
        request.addEventListener("error", () => reject(request.error))
    })
}

async function run<T>(mode: IDBTransactionMode, ask: (store: IDBObjectStore) => IDBRequest<T>) {
    const database = await open()
    try {
        return await new Promise<T>((resolve, reject) => {
            const change = database.transaction(comments, mode)
            const request = ask(change.objectStore(comments))
            // A write is only safe once its transaction is through, not when its request is.
            change.addEventListener("complete", () => resolve(request.result))
            change.addEventListener("abort", () => reject(change.error))
        })
    } finally {
        database.close()
    }
}

export const browserOutbox: OutboxStore = {
    list: () => run<OutboxRecord[]>("readonly", (store) => store.getAll()),
    get: (localId) => run<OutboxRecord | undefined>("readonly", (store) => store.get(localId)),
    put: async (record) => void (await run("readwrite", (store) => store.put(record))),
    remove: (localId) => run("readwrite", (store) => store.delete(localId)),
    clear: () => run("readwrite", (store) => store.clear()),
}

/** The same without a browser store, for tests. */
export function memoryOutbox(records: OutboxRecord[] = []): OutboxStore {
    const kept = new Map(records.map((one) => [one.localId, one]))
    return {
        list: async () => [...kept.values()],
        get: async (localId) => kept.get(localId),
        put: async (record) => void kept.set(record.localId, record),
        remove: async (localId) => void kept.delete(localId),
        clear: async () => kept.clear(),
    }
}

export const isOld = (record: OutboxRecord) => record.createdAt < Date.now() - keptFor

/** Removes comments that were not sent for two days. Without a store there are none. */
export async function dropOldComments(store: OutboxStore = browserOutbox) {
    const records = await store.list().catch(() => [])
    await Promise.all(records.filter(isOld).map((one) => store.remove(one.localId)))
}
