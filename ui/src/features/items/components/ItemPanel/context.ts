import type { Detail } from "../../itemAnswer"
import type { UseMutationResult } from "@tanstack/react-query"
import { createContext, useContext } from "react"
import type { LiveChange } from "../../../board/liveChanges"
import type { CommentState } from "../../hooks/useItemPanelComments"
import type { ItemOutbox } from "../../hooks/useCommentOutbox"
import type { ItemPanelHistory } from "../../hooks/useItemPanelHistory"
import type { RelationEditor } from "../../hooks/useItemPanelLinks"
import type { ExternalItem, Item } from "../../boardDisplay"
import type { RestrictedRef } from "../../CardDetails"
import type { Field } from "../../Fields"
import type { Cycle } from "../../PlanningPreview"
import type { FeedFilter, PanelTab } from "../../feedFilters"

export type { Detail }

export type Entry = {
    id: number
    replyTo: number | null
    answers: number | null
    field: string
    at: string
    via: string
    editedAt: string | null
    name: string
    actorId: string
    onBehalfOf: string
    oldPerson: string
    newPerson: string
    mine: boolean
    commentId: number | null
    commentGone: boolean
    /** Whose comment a reaction is on. */
    commentAuthor?: string
    descriptionVersion: number
    oldValue: string
    textChange: string
    newValue: string
}

export type Write = {
    run: () => Promise<unknown>
    /** It changes other items too, so the board and every open item are read again. */
    wide?: boolean
    conflict?: string
}

export type Person = {
    id: string
    name: string
    assignable: boolean
    bot?: boolean
    readOnly?: string
}
export type State = { id: string; name: string; stateGroup?: string; icon?: string; color?: string }
export type Label = { id: string; name: string; color: string; icon?: string; defaultKey?: string }

export type ItemPanelProps = {
    unread?: LiveChange[]
    /** What is unread is still being asked for. */
    unreadPending?: boolean
    quiet?: boolean
    markRead?: (changes: LiveChange[]) => void
    readError?: Error | null
    workspace: string
    fields: Field[]
    fieldValues: Record<string, string[]>
    cycles: Cycle[]
    modules: { id: string; name: string }[]
    references: ExternalItem[]
    restrictedRefs: RestrictedRef[]
    items: Item[]
    openItem: (id: string) => void
    states: State[]
    people: Person[]
    labels: Label[]
    path: string
    id: string
    projectKey: string
    canEdit: boolean
    canManage: boolean
    canComment: boolean
    close: () => void
    onSave: () => void
}

export type ItemPanelValue = ItemPanelProps & {
    url: string
    itemLink: string
    at: { key: string; item: string }
    detail?: Detail
    write: UseMutationResult<void, Error, Write>
    /** A change is under way, or the person may not change anything. */
    busy: boolean
    refresh: () => Promise<void>
    /** What the main column shows: the description, or the feed with one of its filters. */
    tab: PanelTab
    setTab: (tab: PanelTab) => void
    /** What the feed shows, also while the description tab is open. */
    filter: FeedFilter
    setFilter: (filter: FeedFilter) => void
    /** Opens the description tab in the editor. */
    editDescription: () => void
    /** How often the description was asked for to be edited, so each time opens the editor afresh. */
    writing: number
    relationEditor: RelationEditor
    /** Where comments that were typed but not sent are kept: this plus "new", "reply:<id>" or "edit:<id>". */
    drafts: string
    history: ItemPanelHistory
    commenting: CommentState
    /** The person's comments that kam does not have yet. */
    outbox: ItemOutbox
    /** New comments by others, and own ones with a new reaction, that the person has not read yet. */
    unreadComments: number[]
    /** The comment the address points to, as "comment-<id>". */
    linked?: string
    /** The first comment that was new when the person came to it, which has a line over it. 0 for none. */
    newFrom: number
}

export const ItemPanelContext = createContext<ItemPanelValue | null>(null)

export function usePanel() {
    const value = useContext(ItemPanelContext)
    if (!value) throw new Error("usePanel is used outside an item panel")
    return value
}
