import type { HiddenLink } from "@kam/api"
import { ProviderIcon } from "./Marks"
import { hiddenReason, hiddenRows, kindIcons, mergeRequestsAt } from "./words"
import { cn } from "@kam/ui"

export const linkList = cn("rounded-[9px] border border-line bg-panel")
export const linkRow = cn(
    "flex items-center gap-2.5 px-3 py-2.5 not-first:border-t not-first:border-line",
)

export function HiddenLinks({
    hidden,
    kind,
    name,
    accountPath,
}: {
    hidden: HiddenLink[]
    kind: string
    name: string
    accountPath: string
}) {
    if (!hidden.length) return null
    return (
        <>
            <ul className={linkList}>
                {hiddenRows(hidden, mergeRequestsAt(kind)).map((one, i) => {
                    const Icon = kindIcons[one.kind]
                    return (
                        <li key={"hidden" + i} className={linkRow}>
                            <span
                                className="flex min-w-0 flex-1 cursor-default items-center gap-2.5 opacity-60"
                                aria-disabled="true"
                            >
                                <span className="inline-flex flex-none items-center gap-1.25">
                                    <ProviderIcon kind={kind} />
                                    <Icon size={16} className="text-ink-faint" />
                                </span>
                                <span className="min-w-0 grow">
                                    <strong className="text-sm font-semibold">{one.label}</strong>
                                    <small className="block text-xs text-ink-faint">
                                        Details hidden
                                    </small>
                                </span>
                            </span>
                        </li>
                    )
                })}
            </ul>
            {[...new Set(hidden.map((one) => one.why))].map((why) => (
                <p key={why} className="mt-1 text-xs text-ink-faint">
                    {why === "unlinked" || why === "reconnect" ? (
                        <a className="underline" href={accountPath}>
                            {hiddenReason(why, name)}
                        </a>
                    ) : (
                        hiddenReason(why, name)
                    )}
                </p>
            ))}
        </>
    )
}
