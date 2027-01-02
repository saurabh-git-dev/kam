import { ArrowRight } from "@kam/ui/icons"
import type { ReactNode } from "react"
import { WorkflowIcon } from "@kam/ui/workflow"
import { describe, type Notice } from "../../noticeText"

// A value in the text's own size, icon and name with no box, as in the item's feed.
const mark = "inline-flex max-w-full min-w-0 items-center gap-1 font-medium text-ink-soft"

function Value({ n, name, old }: { n: Notice; name: string; old: boolean }) {
    return (
        <span className={mark} title={name}>
            {n.field === "state" && (
                <WorkflowIcon
                    icon={old ? n.oldIcon : n.newIcon}
                    color={old ? n.oldColor : n.newColor}
                    size={13}
                />
            )}
            <span className="truncate">{name}</span>
        </span>
    )
}

/** The first line of a row: who did what, to which item, in one line that ends in an ellipsis, or two on a phone. */
export function ChangeLine({ n, subject, title }: { n: Notice; subject: string; title: string }) {
    const { action } = describe(n)
    return (
        <span
            className="block truncate text-sm max-md:line-clamp-2 max-md:whitespace-normal"
            title={title}
        >
            <strong className="font-semibold">{n.actorName}</strong>{" "}
            <span className="text-ink-soft">{action}</span>{" "}
            <strong className="whitespace-nowrap">{subject}</strong> {title}
        </span>
    )
}

/**
 * The second line: the change of value, or the words of a comment, after the place it happened. On a phone it starts
 * with the `time`, and a change of value may go on to a line of its own.
 */
export function ChangeDetail({ n, place, time }: { n: Notice; place: string; time?: ReactNode }) {
    const { before, after, excerpt } = describe(n)
    return (
        <span className="mt-0.5 flex min-w-0 items-center gap-1.5 text-xs text-ink-faint max-md:flex-wrap">
            {time}
            <span className="shrink-0">{place}</span>
            {before && after && (
                <>
                    <span aria-hidden>·</span>
                    <Value n={n} name={before} old />
                    <ArrowRight size={12} className="shrink-0" />
                    <Value n={n} name={after} old={false} />
                </>
            )}
            {excerpt && (
                <>
                    <span aria-hidden className="max-md:hidden">
                        ·
                    </span>
                    <span className="min-w-0 truncate max-md:basis-full">{excerpt}</span>
                </>
            )}
        </span>
    )
}

export function Change({ n }: { n: Notice }) {
    const { action, before, after, excerpt } = describe(n)
    return (
        <>
            <span className="flex flex-wrap items-center gap-x-1.5 gap-y-1 text-[13px]">
                <strong>{n.actorName}</strong>
                <span className="text-ink-faint">{action}</span>
                {before && after && (
                    <>
                        <Value n={n} name={before} old />
                        <ArrowRight size={13} className="text-ink-faint" />
                        <Value n={n} name={after} old={false} />
                    </>
                )}
            </span>
            {excerpt && (
                <span className="mt-1.5 line-clamp-2 border-l-2 border-dot-2/60 pl-2 text-[13px] text-ink-faint">
                    {excerpt}
                </span>
            )}
        </>
    )
}
