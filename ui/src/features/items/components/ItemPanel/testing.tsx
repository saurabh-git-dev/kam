import { QueryClient, QueryClientProvider, useMutation } from "@tanstack/react-query"
import { render } from "@testing-library/react"
import type { ReactNode } from "react"
import { vi } from "vitest"
import type { Activity, Comment } from "@kam/api"
import type { Me } from "../../../../shared/lib/me"
import type { DeletedLine } from "../../historyAnswers"
import type { Reply } from "../../../pilot/PilotReply"
import { historyOf, type ItemPanelHistory } from "../../hooks/useItemPanelHistory"
import {
    ItemPanelContext,
    type Detail,
    type Entry,
    type ItemPanelValue,
    type Write,
} from "./context"

type Fixture = Partial<Omit<Detail, "revised">> & {
    history?: Entry[]
    revised?: boolean | number[]
    deletedComments?: DeletedLine[]
    pilot?: Reply[]
    reactions?: {
        commentId: number
        emoji: string
        personId: string
        name: string
        mine: boolean
    }[]
}

function commentsOf(fixture: Fixture, revised: number[]): Comment[] {
    const reactionsOf = (id: number) => {
        const groups: Comment["reactions"] = []
        for (const row of fixture.reactions ?? []) {
            if (row.commentId !== id) continue
            let group = groups.find((one) => one.emoji === row.emoji)
            if (!group) {
                group = { emoji: row.emoji, count: 0, mine: false, people: [] }
                groups.push(group)
            }
            group.count++
            group.mine ||= row.mine
            group.people.push({ id: row.personId, name: row.name })
        }
        return groups
    }
    const live = (fixture.history ?? [])
        .filter((one) => one.field === "comment")
        .map((one): Comment => {
            const asked = fixture.pilot?.find((reply) => reply.questionId === one.id)
            return {
                id: one.id,
                author: { id: one.actorId, name: one.name },
                body: one.newValue,
                replyTo: one.replyTo ?? null,
                answers: one.answers ?? null,
                fromPilot: !!one.answers && one.actorId === "pilot",
                via: one.via ?? "",
                onBehalfOf: null,
                createdAt: one.at,
                editedAt: one.editedAt ?? null,
                versions: revised.includes(one.id) ? 2 : 1,
                deleted: null,
                reactions: reactionsOf(one.id),
                files: [],
                pilot: asked
                    ? {
                          status: asked.status as "done",
                          answerId: asked.answerId,
                          askedBy: { id: asked.personId, name: asked.person },
                          message: asked.message || null,
                          session: asked.chat || null,
                          suggests: asked.suggests,
                          privateAnswer: asked.privateAnswer || null,
                      }
                    : null,
                can: { edit: one.mine, remove: one.mine, restore: false, purge: false },
            }
        })
    const deleted = (fixture.deletedComments ?? []).map((one): Comment => ({
        id: one.id,
        author: { id: "", name: one.author },
        body: null,
        replyTo: one.replyTo,
        answers: null,
        fromPilot: false,
        via: "",
        onBehalfOf: null,
        createdAt: one.createdAt,
        editedAt: null,
        versions: 1,
        deleted: { at: one.deletedAt, by: { id: "", name: one.deletedBy } },
        reactions: [],
        files: [],
        pilot: null,
        can: { edit: false, remove: false, restore: one.mine, purge: false },
    }))
    return [...live, ...deleted].toSorted((a, b) => a.id - b.id)
}

export function detailOf(change: Fixture = {}, item: Partial<Detail> = {}) {
    return {
        id: "i1",
        number: 7,
        title: "Fix the sign-in page",
        description: "",
        stateId: "todo",
        priority: "none",
        startDate: "",
        dueDate: "",
        assigneeIds: [],
        watchers: [],
        watching: false,
        createdAt: "2026-12-01T10:00:00Z",
        createdBy: "Ada",
        createdById: "p1",
        updatedAt: "2026-12-02T10:00:00Z",
        history: [],
        deletedComments: [],
        reactions: [],
        revised: false,
        counts: {
            comments: 0,
            activities: 0,
            changes: 0,
            relations: 0,
            attachments: 0,
            discussions: 0,
        },
        can: { edit: true, comment: true, manage: false },
        attachments: [],
        attachmentsEnabled: true,
        links: [],
        relations: [],
        assigned: [],
        pilot: [],
        ...item,
        ...change,
    } as unknown as Detail
}

type Value = Omit<ItemPanelValue, "write" | "history"> & {
    run?: (write: Write) => Promise<void>
    history?: ItemPanelHistory
}

export const panelDefaults = (): Value => ({
    workspace: "test",
    fields: [],
    fieldValues: {},
    cycles: [],
    modules: [],
    references: [],
    restrictedRefs: [],
    items: [],
    openItem: vi.fn(),
    states: [{ id: "todo", name: "Todo", stateGroup: "unstarted" }],
    people: [{ id: "p1", name: "Ada", assignable: true }],
    labels: [],
    path: "/api/projects/ATL",
    id: "i1",
    projectKey: "ATL",
    canEdit: true,
    canManage: false,
    canComment: true,
    close: vi.fn(),
    onSave: vi.fn(),
    unread: [],
    url: "/api/projects/ATL/items/i1",
    itemLink: "http://localhost/projects/ATL?item=ATL-7",
    at: { key: "ATL", item: "i1" },
    detail: detailOf(),
    busy: false,
    refresh: vi.fn(async () => {}),
    setFilter: vi.fn(),
    tab: "Activity",
    setTab: vi.fn(),
    editDescription: vi.fn(),
    writing: 0,
    relationEditor: {
        editing: null,
        setEditing: vi.fn(),
        kind: "blocks",
        setKind: vi.fn(),
        otherId: "",
        setOtherId: vi.fn(),
        manage: vi.fn(),
    },
    filter: "Activity",
    drafts: "ada@example.com:/api/projects/ATL/items/i1/comments:",
    commenting: {
        editing: null,
        setEditing: vi.fn(),
        reading: null,
        setReading: vi.fn(),
        replying: null,
        setReplying: vi.fn(),
        sent: null,
        glow: vi.fn(),
        openThreads: new Set(),
        toggleThread: vi.fn(),
        openThread: vi.fn(),
    },
    outbox: {
        me: { id: "p1", name: "Ada" } as Me,
        waiting: [],
        write: vi.fn(async () => "w1"),
        retry: vi.fn(),
        remove: vi.fn(),
        editing: null,
        edit: vi.fn(),
        stopEditing: vi.fn(),
    },
    unreadComments: [],
    newFrom: 0,
})

function Panel({ value, children }: { value: Value; children: ReactNode }) {
    const write = useMutation({
        mutationFn: async (one: Write) => {
            await (value.run ?? ((each: Write) => each.run().then(() => {})))(one)
        },
    })
    const history = value.history ?? historyFor(value.detail as Fixture | undefined, value.filter)
    return <ItemPanelContext value={{ ...value, write, history }}>{children}</ItemPanelContext>
}

export function renderPanel(ui: ReactNode, change: Partial<Value> = {}) {
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
    const value = { ...panelDefaults(), ...change }
    return render(
        <QueryClientProvider client={client}>
            <Panel value={value}>{ui}</Panel>
        </QueryClientProvider>,
    )
}

function activityOf(row: Entry): Activity {
    const comment = row.field.startsWith("comment")
    return {
        id: row.id,
        at: row.at,
        actor: { id: row.actorId, name: row.name },
        via: row.via,
        onBehalfOf: null,
        kind: row.field,
        from: row.oldValue || null,
        to: row.newValue || null,
        comment: comment
            ? {
                  id: row.field === "comment" ? row.id : Number(row.newValue),
                  replyTo: row.replyTo,
                  deleted: false,
              }
            : undefined,
    }
}

export function historyFor(fixture: Fixture = {}, filter: Value["filter"]) {
    const all = fixture.history ?? []
    const revised = Array.isArray(fixture.revised) ? fixture.revised : []
    const read = historyOf(
        {
            comments: { comments: commentsOf(fixture, revised), next: null },
            activities: { activities: all.toReversed().map(activityOf), next: null },
        },
        filter,
        [],
    )
    const reading = {
        pending: false,
        error: null,
        more: false,
        loadingMore: false,
        fetching: false,
        loadMore: () => {},
    }
    return { ...read, reading } as ItemPanelHistory
}
