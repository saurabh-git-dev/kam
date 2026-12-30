import { Reply } from "@kam/ui/icons"
import { Name } from "../../../../shared/components/People"
import { agoText, fullText } from "../../../../shared/lib/dates"
import { safeLink } from "../../../../shared/lib/safeLink"
import { DevelopmentEventRef, MergedBy } from "../../DevelopmentLinks"
import type { ItemPanelHistory } from "../../hooks/useItemPanelHistory"
import { mergeComment } from "../../mergedEntries"
import { conversationSource } from "../../../../providers/registry"
import { usePanel, type Entry } from "./context"

export function Byline({ entry: h }: { entry: Entry }) {
    const { url, current, history } = usePanel()
    const asked = history.answers.get(h.id)
    return (
        <>
            <strong>
                <Name badge id={h.actorId} name={h.name} />
            </strong>
            {h.onBehalfOf && !asked && <span className="text-muted">, for {h.onBehalfOf}</span>}
            {asked && (
                <span className="text-muted">
                    {" "}
                    asked by <Name id={asked.personId} name={asked.person} />
                </span>
            )}
            <ChatSource via={h.via} itemURL={url} commentId={h.field === "comment" ? h.id : 0} />
            {h.via === "pilot" && <span className="text-muted"> with Pilot</span>}
            {h.via === "merge" && h.field === "state" && (
                <span>
                    {" "}
                    · <MergedBy event={history.merges.merged.get(h.id)} actor={h.actorId} />
                </span>
            )}
            {h.via.startsWith("app:") && <span className="text-muted"> with {h.via.slice(4)}</span>}
            {h.replyTo && current === "Activities" && (
                <span className="text-muted"> replied</span>
            )}{" "}
            ·{" "}
            <time dateTime={h.at} title={fullText(h.at)}>
                {agoText(h.at)}
            </time>
            {h.editedAt && (
                <span className="text-muted" title={"Edited " + fullText(h.editedAt)}>
                    {" "}
                    · edited
                </span>
            )}
        </>
    )
}

export function mergedBody(h: Entry, refs: ItemPanelHistory["mergeRefs"]) {
    const event = h.field === "comment" && h.via === "merge" ? refs.get(h.id) : undefined
    if (!event) return undefined
    const { words, label, href } = mergeComment(h.newValue)
    const link = safeLink(href) ? (
        <a href={href} target="_blank" rel="noopener noreferrer nofollow">
            {label}
        </a>
    ) : (
        label
    )
    return (
        <p className="flex flex-wrap items-center gap-1.5">
            <span>
                {words}
                {label && <>: {link}</>}
            </span>
            <DevelopmentEventRef event={event} />
        </p>
    )
}

const plainText = (text: string) =>
    text
        .replace(/!?\[([^\]\n]*)\]\([^)\n]*\)/g, "$1")
        .replace(/[*`#>~]+/g, "")
        .replace(/\s+/g, " ")
        .trim()

/** Whom a reply answers. In a thread that is clear for the first comment, so only answers to other replies say it. */
export function Answers({ one, all, always }: { one: Entry; all: Entry[]; always: boolean }) {
    if (!always && (!one.answers || one.answers === one.replyTo)) return null
    const to = all.find((each) => each.id === (one.answers ?? one.replyTo))
    if (!to) return <p className="text-xs text-muted">Answers a deleted comment</p>
    const words = plainText(to.newValue ?? "")
    return (
        <p className="truncate text-xs text-muted">
            <Reply size={11} aria-hidden className="mr-1 inline" />
            Answers <a href={"#comment-" + to.id}>{to.name}</a>
            {words && ": " + words.slice(0, 90)}
        </p>
    )
}

function ChatSource({ via, ...at }: { via: string; itemURL: string; commentId: number }) {
    const chat = conversationSource(via)
    if (!chat) return null
    if (chat.Source) return <chat.Source {...at} />
    return <span className="text-muted"> via {chat.name ?? chat.kind}</span>
}
