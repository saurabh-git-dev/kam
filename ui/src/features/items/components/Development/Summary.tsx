import type { DevelopmentLink } from "@kam/api"
import { Button, cn } from "@kam/ui"
import { ArrowUpRight, ChevronDown, ChevronRight, Code } from "@kam/ui/icons"
import { useState } from "react"
import { appCodeHost, codeHost } from "../../../../providers/registry"
import { progressWords } from "../../pullProgress"
import { DevelopmentRef, ProviderIcon, StateMark } from "./Marks"
import { useDevelopment } from "./useDevelopment"
import { hiddenReason, hiddenRows, kindIcons, kindNames, short, stateNames } from "./words"

const chip = cn(
    "flex max-w-full min-w-0 items-center rounded-[5px] border border-line bg-soft px-1.5 py-0.5 text-[11px] text-foreground max-[620px]:px-0.75 max-[620px]:py-px",
)
const row = cn(
    "grid grid-cols-[minmax(0,34%)_minmax(0,1fr)_max-content] items-center gap-2 py-1 text-xs text-(--link) @max-[460px]:grid-cols-[minmax(0,1fr)_max-content] @max-[460px]:gap-y-0.5",
)
const rowTitle = cn("truncate text-foreground @max-[460px]:col-span-full @max-[460px]:row-start-2")

/** What a chip of a link says on hover: kind, repository, title, state and progress. */
function linkTitle(link: DevelopmentLink) {
    const parts = [kindNames[link.kind], link.repository + short(link), link.title]
    if (!link.ref) parts.push(stateNames[link.state])
    return [...parts, ...progressWords(link.progress)].join(" · ")
}

/** The development links of an item in its overview: chips when compact, else one row each. */
export function DevelopmentSummary({
    itemURL,
    open,
    compact,
}: {
    itemURL: string
    open: () => void
    compact: boolean
}) {
    const { data } = useDevelopment(itemURL)
    const [expanded, setExpanded] = useState(false)
    const links = data?.status === "ready" ? data.links : []
    const hostOf = (id?: string) => data?.hosts?.find((host) => host.id === id)
    const all = data?.hidden ?? []
    // Counted per host, so that many hidden commits stay one row.
    const hidden = [...new Set(all.map((one) => one.host))].flatMap((id) =>
        hiddenRows(
            all.filter((one) => one.host === id),
            !!codeHost(hostOf(id)?.kind)?.mergeRequests,
        ).map((one) => ({
            ...one,
            host: id,
            reason: hiddenReason(one.why, hostOf(id)?.name ?? appCodeHost.name, !id),
        })),
    )
    if (!links.length && !hidden.length) return null
    const full = expanded || !compact
    return (
        <div className="@container mt-1.5">
            <div className="flex min-h-6.75 items-start gap-1.25 text-xs text-muted [&_svg]:size-3.5 [&_svg]:flex-none">
                <button
                    className="flex w-29.25 flex-none items-center gap-1.25 rounded-sm py-1 hover:bg-soft max-[620px]:w-24.75 max-[620px]:text-[11px]"
                    onClick={() => (compact ? setExpanded(!expanded) : open())}
                    aria-expanded={full}
                >
                    <Code size={14} />
                    Development
                    {compact && (expanded ? <ChevronDown /> : <ChevronRight />)}
                </button>
                {!full && (
                    <div className="flex min-w-0 flex-wrap items-center gap-1.25 pt-0.5">
                        {hidden.map((one, i) => {
                            const Icon = kindIcons[one.kind]
                            return (
                                <span
                                    className={`${chip} cursor-default opacity-60`}
                                    key={"hidden" + i}
                                    title={one.label + " · " + one.reason}
                                >
                                    <span className="inline-flex min-w-0 items-center whitespace-nowrap">
                                        <ProviderIcon host={one.host} />
                                        <Icon
                                            size={14}
                                            aria-label={one.label}
                                            className="mr-1 ml-1.25 text-muted"
                                        />
                                        <span>Hidden</span>
                                    </span>
                                </span>
                            )
                        })}
                        {links.map((link) => (
                            <a
                                className={`${chip} hover:border-(--link)`}
                                key={link.url}
                                title={linkTitle(link)}
                                target="_blank"
                                rel="noreferrer"
                                href={link.url}
                            >
                                <DevelopmentRef link={link} />
                            </a>
                        ))}
                    </div>
                )}
                <Button
                    variant="ghost"
                    size="icon-sm"
                    aria-label="Manage development links"
                    onClick={open}
                >
                    <ArrowUpRight />
                </Button>
            </div>
            {full &&
                hidden.map((one, i) => {
                    const Icon = kindIcons[one.kind]
                    return (
                        <div
                            className={`${row} cursor-default opacity-60`}
                            key={"hidden" + i}
                            title={one.label + " · " + one.reason}
                        >
                            <span className="inline-flex min-w-0 items-center whitespace-nowrap">
                                <ProviderIcon host={one.host} />
                                <Icon size={14} className="mr-1 ml-1.25 text-muted" />
                                <span className="truncate">{one.label}</span>
                            </span>
                            <span className={`${rowTitle} text-xs text-muted`}>{one.reason}</span>
                        </div>
                    )
                })}
            {full &&
                links.map((link) => (
                    <a
                        className={`group ${row}`}
                        title={link.repository + short(link) + " · " + link.title}
                        key={link.url}
                        href={link.url}
                        target="_blank"
                        rel="noreferrer"
                    >
                        <DevelopmentRef link={link} />
                        {link.kind !== "branch" && (
                            <span className={`${rowTitle} group-hover:text-(--link)`}>
                                {link.title}
                            </span>
                        )}
                        {!link.ref && (
                            <span className="col-start-3 @max-[460px]:col-start-2 @max-[460px]:row-start-1">
                                <StateMark state={link.state} />
                            </span>
                        )}
                    </a>
                ))}
        </div>
    )
}
