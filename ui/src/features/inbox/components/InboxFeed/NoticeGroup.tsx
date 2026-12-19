import { Button } from "@kam/ui"
import { Check, CircleDot, UserRoundMinus, UserRoundPlus } from "@kam/ui/icons"
import { AppLink } from "../../../../shared/components/AppLink"
import { Faces } from "../../../../shared/components/People"
import { fullText, timeText } from "../../../../shared/lib/dates"
import { events } from "../../../account/Notifications"
import type { Inbox } from "../../hooks/useInbox"
import { itemKey, itemPath, type Notice } from "../../noticeText"
import { Change } from "./Change"

/** The mark on the face of who did it: what kind of notice it is, in its colour. */
function markOf(n: Notice) {
    if (["assignee", "also assigned"].includes(n.field))
        return n.newValue
            ? { Icon: UserRoundPlus, tone: "text-accent" }
            : { Icon: UserRoundMinus, tone: "text-rose-500" }
    const event = events.find((e) => e[0] === (n.mentioned ? "mention" : n.field))
    return { Icon: event?.[2] ?? CircleDot, tone: event?.[3] ?? "text-accent" }
}

/** The notices of one item: the newest with a way to mark them all, and the earlier ones folded. */
export function NoticeGroup({ group, update }: { group: Notice[]; update: Inbox["update"] }) {
    const n = group[0]
    const seen = group.every((row) => row.seen)
    const stamp = new Date(n.at)
    const { Icon, tone } = markOf(n)
    const label = seen ? "Mark as unread" : "Mark as read"
    const mark = () => update.mutate({ ids: group.map((row) => row.activityId), seen: !seen })
    return (
        <>
            <div
                className={
                    "group flex items-center gap-2 px-2 py-1 hover:bg-soft sm:px-4 " +
                    (seen ? "" : "bg-blue-500/4.5")
                }
            >
                <AppLink
                    href={itemPath(n)}
                    onClick={() => {
                        if (!seen) mark()
                    }}
                    className="flex min-w-0 flex-1 items-start gap-3 py-3"
                >
                    <span className="relative mt-1 shrink-0">
                        <Faces people={[{ id: n.actorId, name: n.actorName }]} />
                        <span
                            className={
                                "absolute -right-1.5 -bottom-1.5 rounded-full bg-canvas p-0.5 " +
                                tone
                            }
                        >
                            <Icon size={13} />
                        </span>
                    </span>
                    <span className="min-w-0 flex-1 pl-1">
                        <span className="mb-1.5 flex min-w-0 items-center gap-2 text-xs">
                            <span className="shrink-0 font-semibold text-accent">{itemKey(n)}</span>
                            <span className="truncate text-sm font-semibold" title={n.title}>
                                {n.title}
                            </span>
                            <span className="hidden max-w-48 truncate text-muted md:block">
                                · {n.projectName}
                            </span>
                        </span>
                        <Change n={n} />
                    </span>
                </AppLink>
                <time
                    className="shrink-0 text-xs text-muted"
                    title={fullText(stamp)}
                    dateTime={n.at}
                >
                    {timeText(stamp)}
                </time>
                <Button
                    variant="ghost"
                    size="icon-sm"
                    disabled={update.isPending}
                    onClick={mark}
                    aria-label={label + " · " + itemKey(n)}
                    title={label}
                >
                    {seen ? (
                        <Check size={15} className="text-muted" />
                    ) : (
                        <span className="size-2 rounded-full bg-blue-500" />
                    )}
                </Button>
            </div>
            {group.length > 1 && (
                <details className="pr-3 pb-3 pl-12 sm:pl-14">
                    <summary className="w-fit cursor-pointer text-xs font-medium text-accent">
                        {group.length - 1} earlier {group.length === 2 ? "update" : "updates"}
                    </summary>
                    <ol className="mt-2 space-y-3 border-l border-line pl-3">
                        {group.slice(1).map((row) => (
                            <li key={row.activityId}>
                                <time className="mb-1 block text-xs text-muted" dateTime={row.at}>
                                    {fullText(row.at)}
                                    {!row.seen && <span className="ml-2 text-accent">Unread</span>}
                                </time>
                                <Change n={row} />
                            </li>
                        ))}
                    </ol>
                </details>
            )}
            <div className="border-b border-line" />
        </>
    )
}
