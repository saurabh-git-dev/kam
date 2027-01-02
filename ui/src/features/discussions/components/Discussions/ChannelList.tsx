import type { DiscussionsChannel as Channel } from "@kam/api"
import { Badge, Button } from "@kam/ui"
import { Plus } from "@kam/ui/icons"
import { AppLink } from "../../../../shared/components/AppLink"
import { ConversationMark } from "../../../../shared/components/ConversationMark"
import { More } from "../../../settings/SettingsParts"
import { channelPath, type DiscussionsPage } from "../../hooks/useDiscussions"

/** What kam keeps of a channel, as the chip beside its name says it. The last one is for who manages discussions. */
function kept(one: Channel) {
    if (!one.member) return "Not a member"
    if (one.archived) return "Archived"
    return { channel: "Sync", thread: "Sync threads", off: "Sync off" }[one.sync]
}

/** The order under More: what is kept comes first, then what is not, then what nobody reads any more. */
const order = ["Sync threads", "Sync off", "Archived", "Not a member"]

function Links({ channels, current }: { channels: Channel[]; current?: string }) {
    return (
        <ul className="grid gap-0.5">
            {channels.map((one) => (
                <li key={one.id}>
                    <AppLink
                        href={channelPath(one.id)}
                        aria-current={one.id === current ? "page" : undefined}
                        className={
                            "flex min-w-0 items-center gap-2 rounded-md px-2 py-1.5 text-sm " +
                            (one.id === current
                                ? "bg-hover font-medium text-primary-text"
                                : "hover:bg-hover")
                        }
                    >
                        <ConversationMark source={one.source} size={14} />
                        <span className="min-w-0 flex-1 truncate">
                            {one.name || "A channel without a name"}
                        </span>
                        <Badge variant={kept(one) === "Sync" ? "secondary" : "outline"}>
                            {kept(one)}
                        </Badge>
                    </AppLink>
                </li>
            ))}
        </ul>
    )
}

/** The channels kept whole that the person reads, and the rest in one list folded under More. */
export function ChannelList({ page, add }: { page: DiscussionsPage; add: () => void }) {
    const { channels, id, manages } = page
    const main = channels.filter((one) => one.member && !one.archived && one.sync === "channel")
    const rest = channels
        .filter((one) => !main.includes(one))
        .toSorted(
            (a, b) =>
                order.indexOf(kept(a)) - order.indexOf(kept(b)) || a.name.localeCompare(b.name),
        )
    return (
        <nav aria-label="Channels" className="grid content-start gap-3">
            <div className="flex items-center justify-between gap-2 px-2">
                <h2 className="text-xs font-semibold tracking-wide text-ink-faint uppercase">
                    Channels
                </h2>
                {manages && page.connected.length > 0 && (
                    <Button variant="ghost" size="xs" onClick={add}>
                        <Plus />
                        Add
                    </Button>
                )}
            </div>
            {main.length > 0 ? (
                <Links channels={main} current={id} />
            ) : (
                <p className="px-2 text-xs text-ink-faint">No channel is kept whole.</p>
            )}
            {rest.length > 0 && (
                <More
                    title="More"
                    className="px-2"
                    // A channel of More that is open stays in sight.
                    defaultOpen={rest.some((one) => one.id === id)}
                >
                    <div className="-mx-2 mt-2">
                        <Links channels={rest} current={id} />
                    </div>
                </More>
            )}
        </nav>
    )
}
