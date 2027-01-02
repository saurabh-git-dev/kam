import type { DevelopmentEvent } from "@kam/api"
import { cn } from "@kam/ui"
import { EventRow } from "../ItemPanel/EventRow"
import { Name, useMarks } from "../../../../shared/components/People"
import { DateText } from "../../../../shared/components/DateText"
import { kindIcons, kindName, mergedWord, mergeRequestsAt, short, stateTones } from "./words"

export function DevelopmentEventRef({ event }: { event: DevelopmentEvent }) {
    const Icon = kindIcons[event.kind]
    let tone = "text-ink-faint"
    if (event.linked) tone = stateTones.open
    if (event.completed) tone = stateTones.merged
    return (
        <a
            href={event.url}
            target="_blank"
            rel="noreferrer"
            className="flex max-w-full items-center gap-1 rounded-[5px] border border-line bg-hover px-1.5 py-0.5 text-[11px] text-ink hover:border-primary"
            title={event.repository + short(event)}
        >
            <Icon size={14} className={`flex-none ${tone}`} />
            <span className="truncate">{event.repository}</span>
            <span>{short(event)}</span>
        </a>
    )
}

export function MergedBy({ event, actor }: { event?: DevelopmentEvent; actor?: string }) {
    const { host } = useMarks()(actor)
    const mergeRequests = mergeRequestsAt(event ? event.hostKind : host)
    return (
        <span className="inline-flex flex-wrap items-center gap-1.5 text-ink-faint">
            {mergedWord(mergeRequests)}
            {event && <DevelopmentEventRef event={event} />}
        </span>
    )
}

/** One line on the timeline, with the kind's icon before the link: "Ana linked pull request acme/web#412 Drop the token cache · 5 h ago". */
export function DevelopmentActivity({ event }: { event: DevelopmentEvent }) {
    const Icon = kindIcons[event.kind]
    const name = kindName(event).toLowerCase()
    const said = event.linked ? "linked " + name : "unlinked " + name
    return (
        <EventRow>
            <strong>
                <Name badge id={event.person || undefined} name={event.name} />
            </strong>{" "}
            {event.completed ? "merged " + name : said}{" "}
            <a
                href={event.url}
                target="_blank"
                rel="noreferrer"
                className="font-medium text-ink-soft hover:underline"
                title={event.repository + short(event)}
            >
                <Icon
                    size={14}
                    aria-hidden
                    className={cn(
                        "mr-1 inline-block align-text-bottom",
                        event.completed && stateTones.merged,
                    )}
                />
                {event.repository}
                {short(event)}
            </a>
            {event.title && <span className="text-ink-soft"> {event.title}</span>}
            {event.automatic && !event.completed && " via mention"} · <DateText at={event.at} />
        </EventRow>
    )
}
