import type { DiscussionsChannel as Channel } from "@kam/api"
import { Button } from "@kam/ui"
import { Plus } from "@kam/ui/icons"
import { conversationService } from "../../../../providers/registry"
import { AppLink } from "../../../../shared/components/AppLink"
import { More } from "../../../settings/SettingsParts"
import { channelPath, type DiscussionsPage } from "../../hooks/useDiscussions"

/** The groups under More, each shown only when it has a channel. The last one is for who manages discussions. */
const groups: [string, (one: Channel) => boolean][] = [
    ["Linked threads only", (one) => one.member && !one.archived && one.sync === "thread"],
    ["Not kept", (one) => one.member && !one.archived && one.sync === "off"],
    ["Archived", (one) => one.member && one.archived],
    ["You are not in", (one) => !one.member],
]

function Links({ channels, current }: { channels: Channel[]; current?: string }) {
    return (
        <ul className="grid gap-0.5">
            {channels.map((one) => {
                const service = conversationService(one.source)
                return (
                    <li key={one.id}>
                        <AppLink
                            href={channelPath(one.id)}
                            aria-current={one.id === current ? "page" : undefined}
                            className={
                                "flex min-w-0 items-center gap-2 rounded-md px-2 py-1.5 text-sm " +
                                (one.id === current
                                    ? "bg-soft font-medium text-accent"
                                    : "hover:bg-soft")
                            }
                        >
                            {service && <service.Mark size={14} />}
                            <span className="truncate">
                                {one.name || "A channel without a name"}
                            </span>
                        </AppLink>
                    </li>
                )
            })}
        </ul>
    )
}

/** The channels kept whole that the person reads, and the rest folded under More. */
export function ChannelList({ page, add }: { page: DiscussionsPage; add: () => void }) {
    const { channels, id, manages } = page
    const main = channels.filter((one) => one.member && !one.archived && one.sync === "channel")
    const rest = groups
        .map(([title, belongs]) => ({ title, channels: channels.filter(belongs) }))
        .filter((group) => group.channels.length)
    return (
        <nav aria-label="Channels" className="grid content-start gap-3">
            <div className="flex items-center justify-between gap-2 px-2">
                <h2 className="text-xs font-semibold tracking-wide text-muted uppercase">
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
                <p className="px-2 text-xs text-muted">No channel is kept whole.</p>
            )}
            {rest.length > 0 && (
                <More
                    title="More"
                    className="px-2"
                    // A channel of More that is open stays in sight.
                    defaultOpen={rest.some((group) => group.channels.some((one) => one.id === id))}
                >
                    <div className="-mx-2 mt-2 grid gap-3">
                        {rest.map((group) => (
                            <section key={group.title} aria-label={group.title}>
                                <h3 className="mb-1 px-2 text-xs text-muted">{group.title}</h3>
                                <Links channels={group.channels} current={id} />
                            </section>
                        ))}
                    </div>
                </More>
            )}
        </nav>
    )
}
