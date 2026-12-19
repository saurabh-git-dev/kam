import type { DraftState, SyncWikiDraftInput } from "@kam/api"
import { wikiApi, wikiPageAt } from "../../api/hooks/wiki"
import { Refused } from "../../lib/request"
import * as Y from "yjs"
import { Awareness } from "y-protocols/awareness"
import type { Schema } from "@tiptap/pm/model"
import { yXmlFragmentToProseMirrorRootNode } from "@tiptap/y-tiptap"

export type LiveUser = { id: string; name: string; color: string }
type Answer = DraftState
export type LiveState = {
    /**
     * `gone`: someone discarded the draft. `closed`: the page was deleted, or is no longer open to this person.
     * `full`: nothing more fits before it is published.
     */
    status: "saved" | "saving" | "offline" | "gone" | "closed" | "full"
    /** The published text that the draft started from, and the one that is published now. */
    revision: number
    pageRevision: number
    changed: boolean
    people: LiveUser[]
}

const colors = [
    "#2563eb",
    "#b45309",
    "#15803d",
    "#be185d",
    "#7c3aed",
    "#0f766e",
    "#b91c1c",
    "#4d7c0f",
]
const colorOf = (id: string) =>
    colors[
        [...id].reduce((sum, letter) => (sum * 31 + letter.charCodeAt(0)) >>> 0, 7) % colors.length
    ]

// kam sends bytes as base64.
function pack(bytes: Uint8Array) {
    let text = ""
    for (let i = 0; i < bytes.length; i += 8192)
        text += String.fromCharCode(...bytes.subarray(i, i + 8192))
    return btoa(text)
}
const unpack = (text: string) => Uint8Array.from(atob(text), (letter) => letter.charCodeAt(0))

/**
 * A page that several people write at the same time. Changes go to kam as small steps that can arrive in any order,
 * or twice, and still give everyone the same text.
 */
export class LiveDraft {
    readonly doc = new Y.Doc()
    readonly awareness = new Awareness(this.doc)
    state: LiveState = { status: "saved", revision: 0, pageRevision: 0, changed: false, people: [] }
    draft = ""
    last = 0
    private waiting: Uint8Array[] = []
    private running?: Promise<void>
    private again = false
    private ended = false
    private timer = 0
    private soon = 0
    private events?: EventSource
    private listeners = new Set<() => void>()

    /** url is the address of the page's draft: /api/v1/wiki/<page>/draft. */
    constructor(private readonly url: string) {}

    /** Opens the draft of the page. `seed` is the published text, for when there is no draft yet. */
    static async open(url: string, seed: () => { doc: Y.Doc; revision: number }) {
        const live = new LiveDraft(url)
        for (let attempt = 0; attempt < 3; attempt++) {
            let response = await live.send({})
            if (response.status === 204) {
                const { doc, revision } = seed()
                response = await live.send({ revision, seed: pack(Y.encodeStateAsUpdate(doc)) })
                doc.destroy()
            }
            // Someone else started or published at the same moment.
            if (response.status === 409) continue
            if (!response.answer) break
            live.take(response.answer)
            live.start()
            return live
        }
        live.doc.destroy()
        throw new Error("Could not open the page for writing.")
    }

    subscribe = (listener: () => void) => {
        this.listeners.add(listener)
        return () => void this.listeners.delete(listener)
    }
    snapshot = () => this.state
    /** The text now, as the editor holds it. */
    json = (schema: Schema) =>
        yXmlFragmentToProseMirrorRootNode(this.doc.getXmlFragment("default"), schema).toJSON()

    /** Waits until kam has everything written so far. */
    async flush() {
        for (let i = 0; i < 20 && (this.waiting.length || this.running) && !this.stopped; i++)
            await this.sync()
        return !this.waiting.length && this.state.status === "saved"
    }

    sync = () => {
        if (this.running) {
            this.again = true
            return this.running
        }
        this.running = this.exchange().finally(() => {
            this.running = undefined
            if (this.again && !this.stopped) {
                this.again = false
                void this.sync()
            }
        })
        return this.running
    }

    close() {
        if (this.ended) return
        this.ended = true
        const body = { draft: this.draft, steps: this.steps(), leave: true }
        // The browser still sends this while the page goes away.
        if (!["gone", "closed"].includes(this.state.status))
            void this.send(body, true).catch(() => {})
        this.events?.close()
        clearInterval(this.timer)
        clearTimeout(this.soon)
        removeEventListener("pagehide", this.leave)
        removeEventListener("online", this.sync)
        this.awareness.destroy()
        this.doc.destroy()
    }

    private get stopped() {
        return this.ended || ["gone", "closed"].includes(this.state.status)
    }
    private leave = () => {
        void this.send({ draft: this.draft, steps: this.steps(), leave: true }, true).catch(
            () => {},
        )
    }
    private steps() {
        return this.waiting.length ? [pack(Y.mergeUpdates(this.waiting))] : []
    }

    private start() {
        this.doc.on("update", (step: Uint8Array, origin: unknown) => {
            if (origin === this) return
            this.waiting.push(step)
            this.set({
                status: this.state.status === "offline" ? "offline" : "saving",
                changed: true,
            })
            this.later(120)
        })
        this.awareness.on("change", (_: unknown, origin: unknown) => {
            if (origin === "local") this.later(250)
        })
        this.timer = window.setInterval(this.sync, 15_000)
        addEventListener("pagehide", this.leave)
        addEventListener("online", this.sync)
        this.events = new EventSource(this.url + "/events")
        this.events.addEventListener("refresh", () => void this.sync())
        void this.sync()
    }
    private later(wait: number) {
        if (this.soon) return
        this.soon = window.setTimeout(() => {
            this.soon = 0
            void this.sync()
        }, wait)
    }

    private async exchange() {
        if (this.stopped) return
        const sending = this.waiting.length
        let compact = {}
        if (this.old > 150 && !sending) {
            compact = { compact: pack(Y.encodeStateAsUpdate(this.doc)), upto: this.last }
            this.old = 0
        }
        const response = await this.send({
            draft: this.draft,
            steps: this.steps(),
            ...compact,
        }).catch(() => null)
        if (this.ended) return
        if (!response || response.status >= 500) {
            this.set({ status: "offline" })
            this.later(3000)
            return
        }
        if (response.status === 409) return this.stop("gone")
        if (response.status === 413) return this.set({ status: "full" })
        if (!response.answer) return this.stop("closed")
        this.waiting.splice(0, sending)
        this.take(response.answer)
        this.set({ status: this.waiting.length ? "saving" : "saved" })
    }
    private stop(status: "gone" | "closed") {
        this.events?.close()
        clearInterval(this.timer)
        this.set({ status, people: [] })
    }

    /** How many steps are kept one by one. */
    private old = 0
    private take(answer: Answer) {
        this.draft = answer.draft
        this.old += answer.steps.length
        if (answer.steps.length)
            Y.applyUpdate(
                this.doc,
                Y.mergeUpdates(answer.steps.map((step) => unpack(step.data))),
                this,
            )
        this.last = Math.max(this.last, answer.last)
        const here = new Set<number>()
        for (const person of answer.people) {
            here.add(person.client)
            let cursor = null
            try {
                cursor = JSON.parse(person.place || "null")
            } catch {}
            this.awareness.states.set(person.client, {
                user: { name: person.name, color: colorOf(person.id) },
                cursor,
            })
            this.awareness.meta.set(person.client, { clock: 0, lastUpdated: Date.now() })
        }
        const removed = [...this.awareness.states.keys()].filter(
            (id) => id !== this.doc.clientID && !here.has(id),
        )
        for (const id of removed) {
            this.awareness.states.delete(id)
            this.awareness.meta.delete(id)
        }
        const change = { added: [], updated: [...here], removed }
        this.awareness.emit("change", [change, "server"])
        this.awareness.emit("update", [change, "server"])
        const people = new Map(
            answer.people.map((one) => [
                one.id,
                { id: one.id, name: one.name, color: colorOf(one.id) },
            ]),
        )
        this.set({
            revision: answer.revision,
            pageRevision: answer.pageRevision,
            changed: answer.changed || this.waiting.length > 0,
            people: [...people.values()],
        })
    }

    private set(next: Partial<LiveState>) {
        const state = { ...this.state, ...next }
        if (JSON.stringify(state) === JSON.stringify(this.state)) return
        this.state = state
        for (const listener of this.listeners) listener()
    }

    /** What kam answered: its status, and the draft unless it has none yet (204) or refused. */
    private async send(
        body: SyncWikiDraftInput,
        keepalive = false,
    ): Promise<{ status: number; answer?: Answer }> {
        const place = this.awareness.getLocalState()?.cursor
        const page = wikiPageAt(this.url.replace(/\/draft$/, ""))
        try {
            const answer = await wikiApi.syncWikiDraft(
                {
                    page,
                    body: {
                        after: this.last,
                        client: this.doc.clientID,
                        place: place ? JSON.stringify(place) : "",
                        ...body,
                    },
                },
                { keepalive },
            )
            return answer ? { status: 200, answer } : { status: 204 }
        } catch (problem) {
            // A refusal is an answer here; only a draft that can't be reached at all is an error.
            if (problem instanceof Refused && problem.status) return { status: problem.status }
            throw problem
        }
    }
}
