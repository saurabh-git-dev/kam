import type { Message } from "@kam/api"
import { WorkflowIcon } from "@kam/ui/workflow"
import { AppLink } from "../../../../shared/components/AppLink"
import { Markdown } from "../../../../shared/editor/Markdown"
import { OwnMark, SentAt } from "./MessageRow"

/** The work item of the card: a link for someone who may open it, else the words kam posted about it. */
function Title({ entry, card }: { entry: Message; card: boolean }) {
    const item = entry.item
    if (!item) {
        const [name, state] = entry.text.split("\n")
        return (
            <p className="flex flex-wrap items-baseline gap-x-2">
                <strong className="min-w-0 font-medium wrap-anywhere">{name}</strong>
                {card && state && <span className="text-xs text-ink-faint">{state}</span>}
            </p>
        )
    }
    const key = item.projectKey + "-" + item.number
    return (
        <p className="flex flex-wrap items-center gap-x-2">
            <AppLink
                href={"/projects/" + encodeURIComponent(item.projectKey) + "?item=" + key}
                className="min-w-0 font-medium wrap-anywhere hover:underline"
            >
                <span className="mr-1.5 font-normal text-ink-faint">{key}</span>
                {item.title}
            </AppLink>
            <span className="flex shrink-0 items-center gap-1 text-xs text-ink-faint">
                <WorkflowIcon icon={item.stateIcon} />
                {item.state}
            </span>
        </p>
    )
}

/**
 * What kam posted about one work item, as one card: the item once, then its changes as short lines with their time.
 * card: the first entry is the item's card in the channel, which only names the item; every other entry is a change,
 * and one posted outside the card's thread starts with a line that names the item again.
 */
export function ItemCard({ entries, card }: { entries: Message[]; card: boolean }) {
    const [first] = entries
    const named = entries.find((entry) => entry.item) ?? first
    const changes = (card ? entries.slice(1) : entries).map((entry) => ({
        entry,
        text: card ? entry.text : entry.text.split("\n").slice(1).join("\n") || entry.text,
    }))
    return (
        <div className="flex min-w-0 gap-2.5 text-sm">
            <OwnMark />
            <div className="grid min-w-0 flex-1 gap-1 border-l-2 border-primary pl-2.5">
                <div className="flex items-start justify-between gap-2">
                    <Title entry={named} card={card} />
                    {card && <SentAt message={first} className="shrink-0" />}
                </div>
                {changes.length > 0 && (
                    <ul className="grid gap-0.5">
                        {changes.map(({ entry, text }) => (
                            <li key={entry.key} className="flex items-start justify-between gap-2">
                                <div className="min-w-0 flex-1 wrap-anywhere">
                                    <Markdown text={text} plain />
                                </div>
                                <SentAt message={entry} className="shrink-0" />
                            </li>
                        ))}
                    </ul>
                )}
            </div>
        </div>
    )
}
