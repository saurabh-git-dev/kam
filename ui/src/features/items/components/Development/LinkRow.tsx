import type { DevelopmentLink } from "@kam/api"
import { Button } from "@kam/ui"
import { ArrowUpRight, Link2Off } from "@kam/ui/icons"
import { progressWords } from "../../pullProgress"
import { linkRow } from "./HiddenLinks"
import { ProviderIcon, StateMark } from "./Marks"
import { kindIcons, kindName, short, stateTones } from "./words"

/** One issue, pull request, branch or commit of an item, with a button to unlink it. */
export function LinkRow({
    link,
    busy,
    onUnlink,
}: {
    link: DevelopmentLink
    busy: boolean
    onUnlink?: () => void
}) {
    const Icon = kindIcons[link.kind]
    return (
        <li className={linkRow}>
            <a
                className="group flex min-w-0 flex-1 items-center gap-2.5 wrap-anywhere"
                href={link.url}
                target="_blank"
                rel="noopener noreferrer"
            >
                <span className="inline-flex flex-none items-center gap-1.25">
                    <ProviderIcon host={link.host} />
                    <Icon
                        size={16}
                        aria-label={kindName(link)}
                        className={stateTones[link.state]}
                    />
                </span>
                <span className="min-w-0 grow">
                    <strong className="text-sm font-semibold group-hover:text-(--link)">
                        {link.title} <ArrowUpRight size={13} className="inline text-muted" />
                    </strong>
                    <small className="block text-xs text-muted">
                        {kindName(link)} ·{" "}
                        <span
                            className="inline-flex max-w-full min-w-0 items-center align-bottom whitespace-nowrap"
                            title={link.repository + short(link)}
                        >
                            <span className="truncate">{link.repository}</span>
                            {link.kind !== "branch" && short(link)}
                        </span>
                        {progressWords(link.progress)
                            .map((word) => " · " + word)
                            .join("")}
                    </small>
                </span>
                {!link.ref && <StateMark state={link.state} />}
            </a>
            {onUnlink && (
                <Button
                    variant="ghost"
                    size="icon-sm"
                    title="Unlink from work item"
                    aria-label={"Remove " + link.repository + short(link)}
                    disabled={busy}
                    onClick={onUnlink}
                >
                    <Link2Off size={15} />
                </Button>
            )}
        </li>
    )
}
