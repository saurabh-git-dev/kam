// Helpers for the tests of the item panel's parts: an item, and the panel around it.
import { QueryClient, QueryClientProvider, useMutation } from "@tanstack/react-query"
import { render } from "@testing-library/react"
import type { ReactNode } from "react"
import { vi } from "vitest"
import type { ActivityEntry, ItemCommentsAnswer } from "@kam/api"
import { historyOf, type ItemPanelHistory } from "../../hooks/useItemPanelHistory"
import {
    ItemPanelContext,
    type Detail,
    type Entry,
    type ItemPanelValue,
    type Write,
} from "./context"

/** What a test gives of an item: its details, and the history its tabs read from their own addresses. */
type Fixture = Partial<Omit<Detail, "revised">> &
    Partial<Omit<ItemCommentsAnswer, "comments" | "revised">> & {
        history?: Entry[]
        revised?: boolean | number[]
    }

export function detailOf(change: Fixture = {}, item: Partial<Detail["item"]> = {}) {
    return {
        item: {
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
            ...item,
        },
        history: [],
        deletedComments: [],
        reactions: [],
        revised: false,
        counts: { comments: 0, activity: 0 },
        attachments: [],
        attachmentsEnabled: true,
        links: [],
        relations: [],
        assigned: [],
        pilot: [],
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
    people: [{ id: "p1", name: "Ada", email: "ada@example.com", assignable: true }],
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
    setTab: vi.fn(),
    relationEditor: {
        editing: null,
        setEditing: vi.fn(),
        kind: "blocks",
        setKind: vi.fn(),
        otherId: "",
        setOtherId: vi.fn(),
        manage: vi.fn(),
    },
    current: "Comments",
    drafts: "ada@example.com:/api/projects/ATL/items/i1/comments:",
    commenting: {
        editing: null,
        setEditing: vi.fn(),
        reading: null,
        setReading: vi.fn(),
        replying: null,
        setReplying: vi.fn(),
        openThreads: new Set(),
        toggleThread: vi.fn(),
        openThread: vi.fn(),
    },
    unreadComments: [],
    readComments: vi.fn(),
})

function Panel({ value, children }: { value: Value; children: ReactNode }) {
    const write = useMutation({
        mutationFn: async (one: Write) => {
            await (value.run ?? ((each: Write) => each.run().then(() => {})))(one)
        },
    })
    const history = value.history ?? historyFor(value.detail as Fixture | undefined, value.current)
    return <ItemPanelContext value={{ ...value, write, history }}>{children}</ItemPanelContext>
}

/** Renders a part of the panel. Changes go to `run`, or to the API call they name. */
export function renderPanel(ui: ReactNode, change: Partial<Value> = {}) {
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
    const value = { ...panelDefaults(), ...change }
    return render(
        <QueryClientProvider client={client}>
            <Panel value={value}>{ui}</Panel>
        </QueryClientProvider>,
    )
}

/** A row of a test's history as the Activity answer has it. */
function activityEntryOf(row: Entry): ActivityEntry {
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

/** The tabs' history of a test's item, as if every page were read. */
function historyFor(fixture: Fixture = {}, current: Value["current"]) {
    const all = fixture.history ?? []
    const revised = Array.isArray(fixture.revised) ? fixture.revised : []
    const comments = all.filter((one) => one.field === "comment")
    const read = historyOf(
        {
            comments: {
                comments,
                deletedComments: fixture.deletedComments ?? [],
                reactions: fixture.reactions ?? [],
                pilot: fixture.pilot ?? [],
                revised,
            },
            activity: { entries: all.toReversed().map(activityEntryOf), next: null },
        },
        current,
        [],
    )
    const reading = {
        pending: false,
        error: null,
        more: false,
        loadingMore: false,
        loadMore: () => {},
    }
    return { ...read, reading } as ItemPanelHistory
}
