import { Reply } from "@kam/ui/icons"
import { Name } from "../../../../shared/components/People"
import { fullText } from "../../../../shared/lib/dates"
import { DateText } from "../../../../shared/components/DateText"
import { safeLink } from "../../../../shared/lib/safeLink"
import { firstWords, showComment } from "./ComposerModes"
import { DevelopmentEventRef, MergedBy } from "../../DevelopmentLinks"
import type { ItemPanelHistory } from "../../hooks/useItemPanelHistory"
import { mergeComment } from "../../mergedEntries"
import { conversationSource } from "../../../../providers/registry"
import { usePanel, type Entry } from "./context"

export function Byline({ entry: h }: { entry: Entry }) {
    return (
        <>
            <strong>
                <Name badge id={h.actorId} name={h.name} />
            </strong>
            <Via entry={h} /> · <DateText at={h.at} form="recent" />
            {h.editedAt && (
                <span className="text-ink-faint" title={"Edited " + fullText(h.editedAt)}>
                    {" "}
                    · edited
                </span>
            )}
        </>
    )
}

/** For whom, asked by whom, and through what an entry came, between its author and its time. */
export function Via({ entry: h }: { entry: Entry }) {
    const { url, history } = usePanel()
    const asked = history.answers.get(h.id)
    return (
        <>
            {h.onBehalfOf && !asked && <span className="text-ink-faint">, for {h.onBehalfOf}</span>}
            {asked && (
                <span className="text-ink-faint">
                    {" "}
                    asked by <Name id={asked.personId} name={asked.person} />
                </span>
            )}
            <ChatSource via={h.via} itemURL={url} commentId={h.field === "comment" ? h.id : 0} />
            {h.via === "pilot" && <span className="text-ink-faint"> with Pilot</span>}
            {h.via === "merge" && h.field === "state" && (
                <span>
                    {" "}
                    · <MergedBy event={history.merges.merged.get(h.id)} actor={h.actorId} />
                </span>
            )}
            {h.via.startsWith("app:") && (
                <span className="text-ink-faint"> with {h.via.slice(4)}</span>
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

/** The strip across the top of a reply's card, as the comment box has one. */
const answersStrip =
    "flex h-6.5 w-full items-center gap-1.5 rounded-t-lg border-b border-line bg-primary-soft px-2.5 text-left text-xs text-ink-faint [&_svg]:flex-none"

/** Whom a reply answers. In a thread that is clear for the first comment, so only answers to other replies say it. */
export function Answers({ one, all }: { one: Entry; all: Entry[] }) {
    if (!one.answers || one.answers === one.replyTo) return null
    const to = all.find((each) => each.id === one.answers)
    const icon = <Reply size={12} aria-hidden />
    if (!to)
        return (
            <p className={answersStrip}>
                {icon}
                Answers a deleted comment
            </p>
        )
    const words = firstWords(to)
    return (
        <button
            type="button"
            className={answersStrip + " focus-ring hover:text-ink-soft"}
            onClick={() => showComment(to.id)}
        >
            {icon}
            <span className="truncate">
                Answers <b className="font-semibold text-ink-soft">{to.name}</b>
                {words && ": " + words}
            </span>
        </button>
    )
}

function ChatSource({ via, ...at }: { via: string; itemURL: string; commentId: number }) {
    const chat = conversationSource(via)
    if (!chat) return null
    if (chat.Source) return <chat.Source {...at} />
    return <span className="text-ink-faint"> via {chat.name ?? chat.kind}</span>
}
