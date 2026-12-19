import type { HiddenLink } from "@kam/api"
import { ProviderIcon } from "./Marks"
import { hiddenReason, hiddenRows, kindIcons } from "./words"
import { cn } from "@kam/ui"

export const linkList = cn("rounded-[9px] border border-line bg-card")
export const linkRow = cn(
    "flex items-center gap-2.5 px-3 py-2.5 not-first:border-t not-first:border-line",
)

/** The links at a host whose details this person may not see: faded, with why and what to do. */
export function HiddenLinks({
    hidden,
    host,
    name,
    mergeRequests,
    accountPath,
}: {
    hidden: HiddenLink[]
    host?: string
    name: string
    mergeRequests: boolean
    accountPath: string
}) {
    if (!hidden.length) return null
    return (
        <>
            <ul className={linkList}>
                {hiddenRows(hidden, mergeRequests).map((one, i) => {
                    const Icon = kindIcons[one.kind]
                    return (
                        <li key={"hidden" + i} className={linkRow}>
                            <span
                                className="flex min-w-0 flex-1 cursor-default items-center gap-2.5 opacity-60"
                                aria-disabled="true"
                            >
                                <span className="inline-flex flex-none items-center gap-1.25">
                                    <ProviderIcon host={host} />
                                    <Icon size={16} className="text-muted" />
                                </span>
                                <span className="min-w-0 grow">
                                    <strong className="text-sm font-semibold">{one.label}</strong>
                                    <small className="block text-xs text-muted">
                                        Details hidden
                                    </small>
                                </span>
                            </span>
                        </li>
                    )
                })}
            </ul>
            {[...new Set(hidden.map((one) => one.why))].map((why) => (
                <p key={why} className="mt-1 text-xs text-muted">
                    {why === "unlinked" || why === "reconnect" ? (
                        <a className="underline" href={accountPath}>
                            {hiddenReason(why, name, !host)}
                        </a>
                    ) : (
                        hiddenReason(why, name, !host)
                    )}
                </p>
            ))}
        </>
    )
}
