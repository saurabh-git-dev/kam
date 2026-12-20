// Helpers for the tests of the item panel's parts: an item, and the panel around it.
import { QueryClient, QueryClientProvider, useMutation } from "@tanstack/react-query"
import { render } from "@testing-library/react"
import type { ReactNode } from "react"
import { vi } from "vitest"
import { historyOf, type ItemPanelHistory } from "../../hooks/useItemPanelHistory"
import { ItemPanelContext, type Detail, type ItemPanelValue, type Write } from "./context"

export function detailOf(change: Partial<Detail> = {}, item: Partial<Detail["item"]> = {}) {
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
        revised: [],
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
    const history =
        value.history ?? (historyOf(value.detail, value.current, []) as unknown as ItemPanelHistory)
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
