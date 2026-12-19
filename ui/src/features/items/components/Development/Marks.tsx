import type { DevelopmentLink } from "@kam/api"
import { CircleAlert, CircleCheck, Check, Clock, Eye, GitBranch, X } from "@kam/ui/icons"
import { appCodeHost, codeHost } from "../../../../providers/registry"
import { useCodeHostAccounts } from "../../../integrations/CodeHosts"
import { progressMarks, type PullProgress } from "../../pullProgress"
import { IconTip } from "../IconTip"
import { kindIcons, kindName, short, stateIcons, stateNames, stateTones } from "./words"
import { cn } from "@kam/ui"

/** Marks on a card overlap a little, each with a ring of the card behind it. */
const cardStack = cn(
    "inline-flex flex-none items-center text-foreground [&>svg+svg]:-ml-px [&>svg+svg]:rounded-full [&>svg+svg]:bg-card [&>svg+svg]:shadow-[0_0_0_1px_var(--card)]",
)

/** How many links there are at each kind of host, for a card. */
export function useHostCounts(links: DevelopmentLink[]) {
    const { data } = useCodeHostAccounts(links.some((link) => link.host))
    const counts = new Map<string | undefined, number>()
    for (const { host } of links) {
        const kind = host ? data?.find((one) => one.id === host)?.kind : appCodeHost.kind
        counts.set(kind, (counts.get(kind) ?? 0) + 1)
    }
    return [...counts].map(([kind, count]) => ({
        kind,
        count,
        name: codeHost(kind)?.name ?? "Other",
    }))
}

export function HostStack({ counts }: { counts: ReturnType<typeof useHostCounts> }) {
    return (
        <span className={cardStack}>
            {counts.map(({ kind }) => {
                const Mark = codeHost(kind)?.Mark ?? GitBranch
                return <Mark key={kind ?? "other"} size={14} />
            })}
        </span>
    )
}

export function HostMark({ host, size = 16 }: { host?: string; size?: number }) {
    const { data } = useCodeHostAccounts(!!host)
    const kind = host ? data?.find((one) => one.id === host)?.kind : appCodeHost.kind
    const Mark = codeHost(kind)?.Mark ?? GitBranch
    return <Mark size={size} />
}

/** The host's mark, set off from the link's own icon by a line. */
export function ProviderIcon({ host }: { host?: string }) {
    return (
        <span className="inline-flex flex-none items-center border-r border-muted-foreground/45 pr-1.25 text-foreground">
            <HostMark host={host} size={13} />
        </span>
    )
}

/** The state of an issue or pull request as a coloured icon, with its name on hover. */
export function StateMark({ state }: { state: DevelopmentLink["state"] }) {
    const Icon = stateIcons[state]
    return (
        <IconTip label={stateNames[state]} className="inline-flex flex-none items-center">
            <Icon size={14} className={stateTones[state]} />
        </IconTip>
    )
}

const reviewIcons = {
    approved: { Icon: CircleCheck, tone: stateTones.open },
    changes_requested: { Icon: CircleAlert, tone: stateTones.closed },
    pending: { Icon: Eye, tone: "text-muted" },
}
const checkIcons = {
    running: { Icon: Clock, tone: "text-muted" },
    passed: { Icon: Check, tone: stateTones.open },
    failed: { Icon: X, tone: stateTones.closed },
}

/** Small marks for the reviews and checks of a pull request. Each says its meaning to a screen reader and on hover. */
function ProgressMarks({ progress }: { progress?: PullProgress | null }) {
    const marks = progressMarks(progress)
    if (!marks.length) return null
    return (
        <span className="ml-1.5 inline-flex shrink-0 items-center gap-0.5">
            {marks.map((mark) => {
                const { Icon, tone } =
                    mark.part === "review" ? reviewIcons[mark.value] : checkIcons[mark.value]
                return (
                    <Icon
                        key={mark.part}
                        size={13}
                        className={tone}
                        role="img"
                        aria-label={mark.word}
                    >
                        <title>{mark.word}</title>
                    </Icon>
                )
            })}
        </span>
    )
}

/** The host, kind, repository and number of a link, on one line. */
export function DevelopmentRef({ link }: { link: DevelopmentLink }) {
    const Icon = kindIcons[link.kind]
    return (
        <span className="inline-flex max-w-full min-w-0 items-center align-bottom whitespace-nowrap">
            <ProviderIcon host={link.host} />
            <Icon
                size={14}
                aria-label={kindName(link)}
                className={`mr-1 ml-1.25 flex-none ${stateTones[link.state]}`}
            />
            <span className="truncate">{link.repository.split("/").at(-1)}</span>
            <span className={link.kind === "branch" ? "truncate" : "shrink-0"}>{short(link)}</span>
            <ProgressMarks progress={link.progress} />
        </span>
    )
}
