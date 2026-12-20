import type { CommentReaction } from "@kam/api"
import { itemKeys, reactOptions } from "../../../shared/api/hooks/items"
import { useAction } from "../../../shared/api/useAction"
import { useMe } from "../../../shared/lib/me"

/** One emoji on a comment: how many put it there, who, and whether the reader is among them. */
export type ReactionGroup = { emoji: string; count: number; mine: boolean; names: string[] }

/** The reactions of one comment, with the reader named You. */
export function groupReactions(reactions: CommentReaction[], me?: string): ReactionGroup[] {
    return reactions.map((one) => ({
        emoji: one.emoji,
        count: one.count,
        mine: one.mine,
        names: one.people.map((person) => (person.id === me ? "You" : person.name)),
    }))
}

/** Who reacted, as a hover shows it: "Ada, You and Grace reacted with 👍". */
export function reactedBy(group: ReactionGroup) {
    const names = group.names
    const who = names.length > 1 ? names.slice(0, -1).join(", ") + " and " + names.at(-1) : names[0]
    return who + " reacted with " + group.emoji
}

/** The reactions of a comment of the item at this address, and toggling the reader's own. */
export function useReactions(url: string, reactions: CommentReaction[], comment: number) {
    const me = useMe()
    const groups = groupReactions(reactions, me.data?.id)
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
