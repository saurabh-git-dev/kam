import { ArrowRight } from "@kam/ui/icons"
import { Chip } from "../../../items/WorkUI"
import { describe, type Notice } from "../../noticeText"

/** One side of a change: a status as its chip, anything else as text. */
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
            className="max-w-full truncate rounded-sm border border-line bg-soft px-1.5 py-0.5 text-xs"
            title={name}
        >
            {name}
        </span>
    )
}

/** Who did what in a notice, with what it was and became, or what they wrote. */
export function Change({ n }: { n: Notice }) {
    const { action, before, after, excerpt } = describe(n)
    return (
        <>
            <span className="flex flex-wrap items-center gap-x-1.5 gap-y-1 text-[13px]">
                <strong>{n.actorName}</strong>
                <span className="text-muted">{action}</span>
                {before && after && (
                    <>
                        <Value n={n} name={before} old />
                        <ArrowRight size={13} className="text-muted" />
                        <Value n={n} name={after} old={false} />
                    </>
                )}
            </span>
            {excerpt && (
                <span className="mt-1.5 line-clamp-2 border-l-2 border-violet-400/60 pl-2 text-[13px] text-muted">
                    {excerpt}
                </span>
            )}
        </>
    )
}
