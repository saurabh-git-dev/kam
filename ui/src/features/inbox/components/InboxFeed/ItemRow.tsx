import { CircleDot, UserRoundMinus, UserRoundPlus } from "@kam/ui/icons"
import { AppLink } from "../../../../shared/components/AppLink"
import { Faces } from "../../../../shared/components/People"
import { fullText } from "../../../../shared/lib/dates"
import { events } from "../../../account/Notifications"
import { asRun, groupPath, itemKey, noticeOf, type Notice } from "../../noticeText"
import { Change } from "./Change"
import { EntryTime, SeenButton, type RowProps } from "./PlainRow"

function markOf(n: Notice) {
    if (["assignee", "also assigned"].includes(n.field))
        return n.newValue
            ? { Icon: UserRoundPlus, tone: "text-primary-text" }
            : { Icon: UserRoundMinus, tone: "text-rose-500" }
    const event = events.find((e) => e[0] === (n.mentioned ? "mention" : n.field))
    return { Icon: event?.[2] ?? CircleDot, tone: event?.[3] ?? "text-primary-text" }
}

/** The changes to one item, newest first: the newest with the run it ends, and the earlier ones folded below. */
export function ItemRow({ group: entries, inbox }: RowProps) {
    const group = entries.map(noticeOf)
    const n = group[0]
    const seen = group.every((row) => row.seen)
    const { Icon, tone } = markOf(n)
    return (
        <>
            <div
                className={
                    "group flex items-center gap-2 px-2 py-1 hover:bg-hover sm:px-4 " +
                    (seen ? "" : "bg-blue-500/4.5")
                }
            >
                <AppLink
                    // Opening reads nothing by itself: the item marks what it shows.
                    href={groupPath(group)}
                    className="flex min-w-0 flex-1 items-start gap-3 py-3"
                >
                    <span className="relative mt-1 shrink-0">
                        <Faces people={[{ id: n.actorId, name: n.actorName }]} />
                        <span
                            className={
                                "absolute -right-1.5 -bottom-1.5 rounded-full bg-bg p-0.5 " + tone
                            }
                        >
                            <Icon size={13} />
                        </span>
                    </span>
                    <span className="min-w-0 flex-1 pl-1">
                        <span className="mb-1.5 flex min-w-0 items-center gap-2 text-xs">
                            <span className="shrink-0 font-semibold text-primary-text">
                                {itemKey(n)}
                            </span>
                            <span className="truncate text-sm font-semibold" title={n.title}>
                                {n.title}
                            </span>
                            <span className="hidden max-w-48 truncate text-ink-faint md:block">
                                · {n.projectName}
                            </span>
                        </span>
                        <Change n={asRun(n)} />
                    </span>
                </AppLink>
                <EntryTime at={n.at} />
                <SeenButton group={entries} inbox={inbox} name={itemKey(n)} />
            </div>
            {group.length > 1 && (
                <details className="pr-3 pb-3 pl-12 sm:pl-14">
                    <summary className="w-fit cursor-pointer text-xs font-medium text-primary-text">
                        {group.length - 1} earlier {group.length === 2 ? "update" : "updates"}
                    </summary>
                    <ol className="mt-2 space-y-3 border-l border-line pl-3">
                        {group.slice(1).map((row) => (
                            <li key={row.entryId}>
                                <time
                                    className="mb-1 block text-xs text-ink-faint"
                                    dateTime={row.at}
                                >
                                    {fullText(row.at)}
                                    {!row.seen && (
                                        <span className="ml-2 text-primary-text">Unread</span>
                                    )}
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
