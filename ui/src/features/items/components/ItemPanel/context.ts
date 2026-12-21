import type { Detail } from "../../hooks/itemAnswer"
import type { UseMutationResult } from "@tanstack/react-query"
import { createContext, useContext } from "react"
import type { LiveChange } from "../../../board/liveChanges"
import type { CommentState } from "../../hooks/useItemPanelComments"
import type { ItemPanelHistory } from "../../hooks/useItemPanelHistory"
import type { RelationEditor } from "../../hooks/useItemPanelRelations"
import type { ExternalItem, Item } from "../../boardDisplay"
import type { RestrictedRef } from "../../CardDetails"
import type { Field } from "../../Fields"
import type { Cycle } from "../../PlanningPreview"

export type { Detail }

/** A row of the Comments or the Activities tab: a comment, or a change of the item. */
export type Entry = {
    id: number
    replyTo: number | null
    /** The comment that Pilot's answer answers. */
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
    descriptionVersion: number
    oldValue: string
    textChange: string
    newValue: string
}

/** A change of the item panel: the call, and what it touches. */
export type Write = {
    run: () => Promise<unknown>
    /** It changes other items too, so the board and every open item are read again. */
    wide?: boolean
    /** What to say when kam answers that the change clashes with what is there. */
    conflict?: string
}

export type ItemTab = "Overview" | "Comments" | "Activities" | "Relations" | "Development and Slack"

export type Person = {
    id: string
    name: string
    email: string
    assignable: boolean
    bot?: boolean
    readOnly?: string
}
export type State = { id: string; name: string; stateGroup?: string; icon?: string; color?: string }
export type Label = { id: string; name: string; color: string; icon?: string; defaultKey?: string }

/** What the board hands an open item. */
export type ItemPanelProps = {
    /** The person's unread notifications about this item, and what others changed since it was opened. */
    unread?: LiveChange[]
    /** The person turned notices of changes off. */
    quiet?: boolean
    markRead?: (changes: LiveChange[], place: "item" | "read") => void
    /** Why the last changes could not be marked as read. */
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

/** What every part of an open item reads: the board's props, the item, and how to change it. */
export type ItemPanelValue = ItemPanelProps & {
    url: string
    /** The address of the item in the board, to copy and share. */
    itemLink: string
    at: { key: string; item: string }
    detail?: Detail
    write: UseMutationResult<void, Error, Write>
    /** A change is under way, or the person may not change anything. */
    busy: boolean
    /** Reads the item again and tells the board. */
    refresh: () => Promise<void>
    /** The tab that is shown. In the split view the overview is always there, beside Comments or another tab. */
    current: ItemTab
    setTab: (tab: ItemTab) => void
    /** The relation being added or changed in the Relations tab. */
    relationEditor: RelationEditor
    /** Where comments that were typed but not sent are kept: this plus "new", "reply:<id>" or "edit:<id>". */
    drafts: string
    history: ItemPanelHistory
    commenting: CommentState
    /** New comments by others, and own ones with a new reaction, that the person has not read yet. */
    unreadComments: number[]
    /** The comment the address points to, as "comment-<id>". */
    linked?: string
    /** Shows the newest comment in its place, once a reply is posted and read back. */
    revealNewest: () => void
}

export const ItemPanelContext = createContext<ItemPanelValue | null>(null)

export function usePanel() {
    const value = useContext(ItemPanelContext)
    if (!value) throw new Error("usePanel is used outside an item panel")
    return value
}
