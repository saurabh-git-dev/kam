import {
    Button,
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuTrigger,
} from "@kam/ui"
import { AlarmClock, BellRing, Check, MessageSquare, Sparkles } from "@kam/ui/icons"
import { AppLink } from "../../../../shared/components/AppLink"
import { Markdown } from "../../../../shared/editor/Markdown"
import { fullText, timeText } from "../../../../shared/lib/dates"
import { shownAt, type ReminderEntry, type ReminderInbox } from "../../hooks/useReminderInbox"

const later = [
    ["10m", "In 10 minutes"],
    ["1h", "In 1 hour"],
    ["3h", "In 3 hours"],
    ["tomorrow", "Tomorrow at 09:00"],
] as const

/** One run of the person's reminder: its text or Pilot's answer, to read now or later. */
export function ReminderEntryRow({ entry, inbox }: { entry: ReminderEntry; inbox: ReminderInbox }) {
    const at = shownAt(entry)
    const label = entry.seen ? "Mark as unread" : "Mark as read"
    const Icon = entry.kind === "pilot" ? Sparkles : BellRing
    return (
        <>
            <div
                className={
                    "flex items-start gap-2 px-2 py-1 hover:bg-soft sm:px-4 " +
                    (entry.seen ? "" : "bg-blue-500/4.5")
                }
            >
                <div className="flex min-w-0 flex-1 items-start gap-3 py-3">
                    <span className="mt-0.5 shrink-0 rounded-full bg-soft p-1.5 text-accent">
                        <Icon size={15} aria-hidden />
                    </span>
                    <div className="min-w-0 flex-1 pl-1">
                        <AppLink
                            href="/reminders"
                            className="mb-1 block truncate text-sm font-semibold hover:underline"
                        >
                            {entry.title}
                        </AppLink>
                        <div className="text-sm">
                            <Markdown text={entry.body} />
                        </div>
                        {entry.chatId && (
                            <AppLink
                                className="mt-1 inline-flex items-center gap-1.5 text-xs font-medium text-accent"
                                href={"/pilot?chat=" + entry.chatId}
                            >
                                <MessageSquare size={13} />
                                Open chat
                            </AppLink>
                        )}
                    </div>
                </div>
                <time
                    className="mt-4 shrink-0 text-xs text-muted"
                    title={fullText(at)}
                    dateTime={at}
                >
                    {timeText(at)}
                </time>
                <DropdownMenu>
                    <DropdownMenuTrigger
                        render={
                            <Button
                                variant="ghost"
                                size="icon-sm"
                                className="mt-2.5"
                                aria-label={"Snooze · " + entry.title}
                                title="Snooze"
                                disabled={inbox.snooze.isPending}
                            />
                        }
                    >
                        <AlarmClock size={15} />
                    </DropdownMenuTrigger>
                    <DropdownMenuContent align="end" className="z-50 w-48">
                        {later.map(([until, name]) => (
                            <DropdownMenuItem
                                key={until}
                                onClick={() => inbox.snooze.mutate({ run: entry.id, until })}
                            >
                                {name}
                            </DropdownMenuItem>
                        ))}
                    </DropdownMenuContent>
                </DropdownMenu>
                <Button
                    variant="ghost"
                    size="icon-sm"
                    className="mt-2.5"
                    disabled={inbox.seen.isPending}
                    onClick={() => inbox.seen.mutate({ ids: [entry.id], seen: !entry.seen })}
                    aria-label={label + " · " + entry.title}
                    title={label}
                >
                    {entry.seen ? (
                        <Check size={15} className="text-muted" />
                    ) : (
                        <span className="size-2 rounded-full bg-blue-500" />
                    )}
                </Button>
            </div>
            <div className="border-b border-line" />
        </>
    )
}
