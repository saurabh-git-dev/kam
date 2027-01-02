import { itemAt, itemsApi } from "../../shared/api/hooks/items"
import { checkTextFiles } from "../../shared/api/hooks/wiki"
import { filesText } from "../../shared/editor/filesText"
import { uploadDraft, uploadFile } from "../../shared/editor/uploadFile"
import { browserOutbox, isOld, type OutboxRecord, type OutboxStore } from "../../shared/lib/outbox"
import { mayPass } from "../../shared/lib/request"

export type NewComment = Pick<
    OutboxRecord,
    "author" | "item" | "replyTo" | "thread" | "body" | "attachments" | "images" | "after"
>

/** How long after a failed try the next one starts. Then only the person tries again. */
const waits = [3_000, 5_000]

/** What kam stores as the comment's text. */
const savedText = (one: OutboxRecord) => one.body.trim() || filesText(one.attachments.length)

const alike = (a: OutboxRecord, b: OutboxRecord) =>
    a.author === b.author &&
    a.item === b.item &&
    a.thread === b.thread &&
    savedText(a) === savedText(b)

/** One tab at a time sends a comment. Browsers have locks only on https and localhost; elsewhere it goes on without. */
const locked = <T>(localId: string, run: () => Promise<T>): Promise<T> =>
    navigator.locks ? navigator.locks.request("kam-outbox:" + localId, run) : run()

/**
 * Sends comments while the person goes on: one item's in the order written, also when the item is closed. It holds what
 * the panel shows until the comment is read back; the store holds the same for after a reload.
 */
export class CommentOutbox {
    private rows = new Map<string, OutboxRecord>()
    /** Saved by kam, and shown until the item's comments are read again. */
    private sent = new Set<string>()
    private shown: OutboxRecord[] = []
    private listeners = new Set<() => void>()
    /** The last comment on its way to each item. */
    private turns = new Map<string, Promise<void>>()

    constructor(private store: OutboxStore) {}

    subscribe = (listener: () => void) => {
        this.listeners.add(listener)
        return () => void this.listeners.delete(listener)
    }

    list = () => this.shown

    async add(written: NewComment) {
        const record: OutboxRecord = {
            ...written,
            localId: Date.now() + "-" + Math.random().toString(36).slice(2),
            twins: 0,
            createdAt: Date.now(),
            state: "sending",
            problem: "",
        }
        for (const id of this.sent) if (alike(this.rows.get(id)!, record)) record.twins++
        await this.save(record)
        return record.localId
    }

    /** Sends a new comment once the earlier ones of its item are sent or have failed, with the automatic tries. */
    send(localId: string) {
        const item = this.rows.get(localId)!.item
        const earlier = this.turns.get(item)
        const sending = locked(localId, async () => {
            await earlier
            await this.trying(localId, () => this.sendWithTries(localId))
        })
        // The next comment goes ahead either way; a failure shows on the comment itself.
        const turn = sending.catch(() => {})
        this.turns.set(item, turn)
        return sending
    }

    /** Sends a comment that failed, once, when the person asks. */
    async retry(localId: string) {
        await this.change(localId, { state: "sending", problem: "" })
        await locked(localId, () => this.trying(localId, () => this.attempt(localId, true)))
    }

    /**
     * Brings back what a person wrote on an item before a reload. Gives those that were being sent then, which
     * `recover` looks into; none is sent by itself.
     */
    async load(item: string, author: string) {
        // Without a store nothing was kept.
        const stored = await this.store.list().catch(() => [])
        const found = stored.filter(
            (one) =>
                one.item === item &&
                one.author === author &&
                !isOld(one) &&
                !this.rows.has(one.localId),
        )
        for (const one of found) this.rows.set(one.localId, one)
        if (found.length) this.emit()
        return found.filter((one) => one.state === "sending").map((one) => one.localId)
    }

    /** Settles a comment whose sending a reload cut short: it did arrive, or it is not sent. */
    async recover(localId: string) {
        // Another tab that is still sending it holds the lock until it knows.
        await locked(localId, () =>
            this.trying(localId, async () => {
                const stored = await this.store.get(localId)
                if (!stored) return
                if (stored.state === "failed") throw new Error(stored.problem)
                if (!(await this.arrived(localId))) throw new Error("")
                await this.markSent(localId)
            }),
        )
    }

    /** The person takes it back, or puts it in the form again. */
    async remove(localId: string) {
        this.drop(localId)
        await this.unstore(localId)
    }

    /** The item's comments are read again, so the real one shows. */
    drop(localId: string) {
        this.rows.delete(localId)
        this.sent.delete(localId)
        this.emit()
    }

    /** Forgets everything, when the person signs out. */
    async clear() {
        this.rows.clear()
        this.sent.clear()
        this.emit()
        try {
            await this.store.clear()
        } catch {
            // What stays shows only to who wrote it, and goes after two days.
        }
    }

    private async sendWithTries(localId: string) {
        for (let tried = 0; ; tried++)
            try {
                return await this.attempt(localId, tried > 0)
            } catch (problem) {
                if (tried === waits.length || !mayPass(problem)) throw problem
                await new Promise((done) => setTimeout(done, waits[tried]))
            }
    }

    /** Runs what sends a comment, and marks the comment as not sent when that fails. */
    private async trying(localId: string, run: () => Promise<void>) {
        try {
            await run()
        } catch (problem) {
            await this.change(localId, {
                state: "failed",
                problem: problem instanceof Error ? problem.message : String(problem),
            })
            throw problem
        }
    }

    /** `again`: an earlier try may have reached kam although its answer did not come back. */
    private async attempt(localId: string, again: boolean) {
        if (again && (await this.arrived(localId))) return this.markSent(localId)
        await this.findNewest(localId)
        await this.uploadAttachments(localId)
        await this.renewImages(localId)
        const record = this.rows.get(localId)
        // Signed out meanwhile.
        if (!record) return
        await itemsApi.comment({
            ...itemAt(record.item),
            body: {
                body: record.body,
                files: record.attachments.map((one) => one.id!),
                replyTo: record.replyTo,
            },
        })
        await this.markSent(localId)
    }

    /** Whether the item has this comment already. */
    private async arrived(localId: string) {
        const record = this.rows.get(localId)
        // Without `after` it was never posted: that is looked up before.
        if (!record || record.after === null) return false
        const { after, thread } = record
        let same = 0
        let before = thread === null ? undefined : thread + 1
        for (;;) {
            const page = await itemsApi.itemComments({ ...itemAt(record.item), before })
            same += page.comments.filter(
                (one) =>
                    one.id > after &&
                    one.author.id === record.author &&
                    one.replyTo === thread &&
                    one.body?.trim() === savedText(record),
            ).length
            if (thread !== null || !page.next || page.next <= after) return same > record.twins
            before = page.next
        }
    }

    private async findNewest(localId: string) {
        const record = this.rows.get(localId)
        if (!record || record.after !== null) return
        const { comments } = await itemsApi.itemComments({
            ...itemAt(record.item),
            before: record.thread === null ? undefined : record.thread + 1,
        })
        await this.change(localId, { after: Math.max(0, ...comments.map((one) => one.id)) })
    }

    private async uploadAttachments(localId: string) {
        for (const { file, id } of this.rows.get(localId)?.attachments ?? []) {
            if (id || !file) continue
            const { item } = this.rows.get(localId) ?? {}
            if (!item) return
            const uploaded = await uploadFile(item, file, { draft: "true" })
            await this.change(localId, (now) => ({
                attachments: now.attachments.map((one) =>
                    one.file === file ? { ...one, id: uploaded } : one,
                ),
            }))
        }
    }

    /** kam posts a text whose images it no longer has without a word, so those are uploaded again first. */
    private async renewImages(localId: string) {
        const record = this.rows.get(localId)
        if (!record?.images.length) return
        const { files } = await checkTextFiles(record.body, { item: itemAt(record.item).item })
        const gone = new Set(files.filter((one) => one.use === "unavailable").map((one) => one.id))
        for (const { id, file } of record.images) {
            if (!gone.has(id)) continue
            const renewed = await uploadDraft(file)
            await this.change(localId, (now) => ({
                body: now.body.replaceAll("(file:" + id + ")", "(file:" + renewed + ")"),
                images: now.images.map((one) => (one.id === id ? { id: renewed, file } : one)),
            }))
        }
    }

    private async markSent(localId: string) {
        const record = this.rows.get(localId)
        if (!record) return
        this.sent.add(localId)
        await this.unstore(localId)
        for (const one of this.rows.values())
            if (!this.sent.has(one.localId) && alike(one, record))
                await this.change(one.localId, (now) => ({ twins: now.twins + 1 }))
    }

    /** Nothing happens to a comment that is gone. */
    private async change(
        localId: string,
        change: Partial<OutboxRecord> | ((now: OutboxRecord) => Partial<OutboxRecord>),
    ) {
        const now = this.rows.get(localId)
        if (now)
            await this.save({ ...now, ...(typeof change === "function" ? change(now) : change) })
    }

    private async save(record: OutboxRecord) {
        this.rows.set(record.localId, record)
        this.emit()
        try {
            await this.store.put(record)
        } catch {
            // A full or blocked store only means that a reload loses the comment. It is still sent from here.
        }
    }

    private async unstore(localId: string) {
        try {
            await this.store.remove(localId)
        } catch {
            // Without a store there is no copy. One that stays is found in the comments after a reload.
        }
    }

    private emit() {
        this.shown = [...this.rows.values()].toSorted((a, b) => a.createdAt - b.createdAt)
        for (const listener of this.listeners) listener()
    }
}

export const commentOutbox = new CommentOutbox(browserOutbox)
