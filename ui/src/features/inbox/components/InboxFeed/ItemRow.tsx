import { CircleDot, UserRoundMinus, UserRoundPlus } from "@kam/ui/icons"
import { AppLink } from "../../../../shared/components/AppLink"
import { Faces } from "../../../../shared/components/People"
import { fullText } from "../../../../shared/lib/dates"
import { events } from "../../../account/Notifications"
import { asRun, groupPath, itemKey, noticeOf, type Notice } from "../../noticeText"
import { Change, ChangeDetail, ChangeLine } from "./Change"
import { entryLook, EntryTime, SeenButton, SpareAction, UnreadDot, type RowProps } from "./PlainRow"

function markOf(n: Notice) {
    if (["assignee", "also assigned"].includes(n.field))
        return n.newValue
            ? { Icon: UserRoundPlus, tone: "text-primary-text" }
            : { Icon: UserRoundMinus, tone: "text-bad" }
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
            <div className={entryLook + (group.length > 1 ? " border-b-0" : "")}>
                <UnreadDot seen={seen} />
                <AppLink
                    // Opening reads nothing by itself: the item marks what it shows.
                    href={groupPath(group)}
                    className="flex min-h-12 min-w-0 flex-1 items-center gap-2.5 py-1.5"
                >
                    <span className="relative shrink-0">
                        <Faces people={[{ id: n.actorId, name: n.actorName }]} />
                        <span
                            className={
                                "absolute -right-1 -bottom-1 grid place-items-center rounded-full bg-panel p-px " +
                                tone
                            }
                        >
                            <Icon size={10} />
                        </span>
                    </span>
                    <span className="min-w-0 flex-1">
                        <ChangeLine n={asRun(n)} subject={itemKey(n)} title={n.title} />
                        <ChangeDetail
                            n={asRun(n)}
                            place={n.projectName}
                            time={<EntryTime at={n.at} className="md:hidden" />}
                        />
                    </span>
                </AppLink>
                <EntryTime at={n.at} className="max-md:hidden" />
                <SpareAction className="max-md:hidden" />
                <SeenButton group={entries} inbox={inbox} name={itemKey(n)} />
            </div>
            {group.length > 1 && (
                <details className="border-b border-line pr-3 pb-2.5 pl-15 sm:pl-16">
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
        </>
    )
}
