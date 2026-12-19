import type { CommentReactionsRow } from "@kam/api"
import { itemKeys, reactOptions } from "../../../shared/api/hooks/items"
import { useAction } from "../../../shared/api/useAction"

/** One emoji on a comment: how many put it there, who, and whether the reader is among them. */
export type ReactionGroup = { emoji: string; count: number; mine: boolean; names: string[] }

/** The reactions of one comment, grouped by emoji in the order they first came. */
export function groupReactions(rows: CommentReactionsRow[], comment: number): ReactionGroup[] {
    const groups = new Map<string, ReactionGroup>()
    for (const row of rows) {
        if (row.commentId !== comment) continue
        const group = groups.get(row.emoji) ?? {
            emoji: row.emoji,
            count: 0,
            mine: false,
            names: [],
        }
        group.count++
        group.mine ||= row.mine
        group.names.push(row.mine ? "You" : row.name)
        groups.set(row.emoji, group)
    }
    return [...groups.values()]
}

/** Who reacted, as a hover shows it: "Ada, You and Grace reacted with 👍". */
export function reactedBy(group: ReactionGroup) {
    const names = group.names
    const who = names.length > 1 ? names.slice(0, -1).join(", ") + " and " + names.at(-1) : names[0]
    return who + " reacted with " + group.emoji
}

/** The reactions of a comment of the item at this address, and toggling the reader's own. */
export function useReactions(url: string, rows: CommentReactionsRow[], comment: number) {
    const groups = groupReactions(rows, comment)
    const react = useAction(reactOptions(url), [itemKeys.detail(url)])
    const toggle = (emoji: string) =>
        react.mutate({
            comment,
            body: { emoji, added: !groups.some((g) => g.emoji === emoji && g.mine) },
        })
    const error = react.error
        ? new Error("Could not save the reaction. Try again.", { cause: react.error })
        : null
    return { groups, toggle, pending: react.isPending, error }
}
