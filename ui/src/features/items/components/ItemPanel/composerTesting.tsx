// The comments and the comment box over a real outbox and real comment state, for the tests of writing comments.
import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { act, fireEvent, screen } from "@testing-library/react"
import type { Editor } from "@tiptap/react"
import { useState, type ReactNode } from "react"
import { vi } from "vitest"
import { memoryOutbox, type OutboxStore } from "../../../../shared/lib/outbox"
import { CommentOutbox } from "../../commentOutbox"
import { useCommentOutbox } from "../../hooks/useCommentOutbox"
import { useItemPanelComments } from "../../hooks/useItemPanelComments"
import { Composer } from "./Composer"
import { FeedList } from "./FeedList"
import { ItemPanelContext, usePanel, type Entry } from "./context"
import { detailOf, renderPanel } from "./testing"

const none = () => ({ top: 0, bottom: 0, left: 0, right: 0, width: 0, height: 0 }) as DOMRect
export const url = "/api/v1/projects/ATL/items/i1"
export const first = {
    id: 4,
    field: "comment",
    actorId: "p2",
    name: "Grace",
    newValue: "Shall we?",
    oldValue: "",
    via: "web",
    at: "2026-12-10T09:00:00Z",
    mine: false,
    replyTo: null,
    answers: null,
} as Entry

/** jsdom lays nothing out and has no Popover API. */
export function laidOut() {
    Range.prototype.getBoundingClientRect = none
    Range.prototype.getClientRects = () => [] as unknown as DOMRectList
    document.elementFromPoint = () => null
    HTMLElement.prototype.showPopover = function () {}
    Element.prototype.scrollIntoView = function () {}
    window.matchMedia = () => Object.assign(new EventTarget(), { matches: false }) as MediaQueryList
}

function Tab() {
    const [added, setAdded] = useState(0)
    return (
        <>
            <ol>
                <FeedList />
            </ol>
            <Composer key={added} added={() => setAdded(added + 1)} />
        </>
    )
}

export function open(store: OutboxStore = memoryOutbox(), history: Entry[] = [first]) {
    const outbox = new CommentOutbox(store)
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
    client.setQueryDefaults(["me"], { staleTime: Infinity })
    client.setQueryData(["me"], { id: "p1", name: "Ada" })
    const onSave = vi.fn()
    function Panel({ children }: { children: ReactNode }) {
        const panel = usePanel()
        const commenting = useItemPanelComments(panel.drafts)
        const waiting = useCommentOutbox(url, onSave, outbox)
        return (
            <ItemPanelContext value={{ ...panel, outbox: waiting, commenting }}>
                {children}
            </ItemPanelContext>
        )
    }
    const view = renderPanel(
        <QueryClientProvider client={client}>
            <Panel>
                <Tab />
            </Panel>
        </QueryClientProvider>,
        { url, detail: detailOf({ history }) },
    )
    return { ...view, store, outbox, onSave }
}

export const box = (label = "Comment") =>
    screen.getByRole("textbox", { name: label }) as HTMLElement & { editor: Editor }

export const write = (text: string, label = "Comment") =>
    act(() => void box(label).editor.chain().focus().insertContent(text).run())

export const press = (name: string) =>
    act(async () => {
        fireEvent.click(screen.getByRole("button", { name }))
        await vi.advanceTimersByTimeAsync(50)
    })

/** Writes in the comment box and presses its button, which says Comment, or Reply while it answers a comment. */
export async function send(text: string, button = "Comment") {
    write(text)
    await press(button)
}

export const pass = (ms: number) => act(() => vi.advanceTimersByTimeAsync(ms))
export const waiting = () => document.querySelectorAll<HTMLElement>("[id^=waiting-]")
