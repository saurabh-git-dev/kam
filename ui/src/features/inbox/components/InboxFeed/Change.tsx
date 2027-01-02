import { ArrowRight } from "@kam/ui/icons"
import { Chip } from "../../../items/Chip"
import { describe, type Notice } from "../../noticeText"

function Value({ n, name, old }: { n: Notice; name: string; old: boolean }) {
    if (n.field === "state")
        return (
            <Chip
                entry={{
                    name,
                    icon: old ? n.oldIcon : n.newIcon,
                    color: old ? n.oldColor : n.newColor,
                }}
            />
        )
    return (
        <span
            className="max-w-full truncate rounded-sm border border-line bg-hover px-1.5 py-0.5 text-xs"
            title={name}
        >
            {name}
        </span>
    )
}

/** The first line of a row: who did what, to which item, in one line that ends in an ellipsis. */
export function ChangeLine({ n, subject, title }: { n: Notice; subject: string; title: string }) {
    const { action } = describe(n)
    return (
        <span className="block truncate text-sm" title={title}>
            <strong className="font-semibold">{n.actorName}</strong>{" "}
            <span className="text-ink-soft">{action}</span> <strong>{subject}</strong> {title}
        </span>
    )
}

/** The second line: the change of value, or the words of a comment, after the place it happened. */
export function ChangeDetail({ n, place }: { n: Notice; place: string }) {
    const { before, after, excerpt } = describe(n)
    return (
        <span className="mt-0.5 flex min-w-0 items-center gap-1.5 text-xs text-ink-faint">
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
                    <span aria-hidden>·</span>
                    <span className="min-w-0 truncate">{excerpt}</span>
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
