import type { DevelopmentEvent } from "@kam/api"
import { entryLook } from "../ItemPanel/styles"
import { Faces, Name, useMarks } from "../../../../shared/components/People"
import { agoText, fullText } from "../../../../shared/lib/dates"
import { HostMark } from "./Marks"
import { kindIcons, kindName, mergedWord, mergeRequestsAt, short, stateTones } from "./words"

export function DevelopmentEventRef({ event }: { event: DevelopmentEvent }) {
    const Icon = kindIcons[event.kind]
    let tone = "text-muted"
    if (event.linked) tone = stateTones.open
    if (event.completed) tone = stateTones.merged
    return (
        <a
            href={event.url}
            target="_blank"
            rel="noreferrer"
            className="flex max-w-full items-center gap-1 rounded-[5px] border border-line bg-soft px-1.5 py-0.5 text-[11px] text-foreground hover:border-(--link)"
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
        <span className="inline-flex flex-wrap items-center gap-1.5 text-muted">
            {mergedWord(mergeRequests)}
            {event && <DevelopmentEventRef event={event} />}
        </span>
    )
}

export function DevelopmentActivity({ event }: { event: DevelopmentEvent }) {
    const name = kindName(event).toLowerCase()
    const said = event.linked ? "Linked " + name : "Unlinked " + name
    return (
        <li className={entryLook}>
            {event.person ? (
                <span className="relative shrink-0">
                    <Faces people={[{ id: event.person, name: event.name }]} />
                    {!event.automatic && (
                        <span className="absolute -right-1 -bottom-1 flex rounded-full bg-canvas p-px">
                            <HostMark kind={event.hostKind} size={10} />
                        </span>
                    )}
                </span>
            ) : (
                <HostMark kind={event.hostKind} />
            )}
            <div className="min-w-0 flex-1">
                <strong>
                    <Name badge id={event.person || undefined} name={event.name} />
                </strong>{" "}
                ·{" "}
                <time dateTime={event.at} title={fullText(event.at)}>
                    {agoText(event.at)}
                </time>
                <div className="mt-1 flex flex-wrap items-center gap-1.5 text-sm">
                    <span>
                        {event.completed ? mergedWord(mergeRequestsAt(event.hostKind)) : said}
                    </span>
                    <DevelopmentEventRef event={event} />
                    {event.title && (
                        <span className="line-clamp-2 min-w-0 wrap-break-word" title={event.title}>
                            {event.title}
                        </span>
                    )}
                    {event.automatic && !event.completed && (
                        <span className="text-xs text-muted">via mention</span>
                    )}
                </div>
            </div>
        </li>
    )
}
