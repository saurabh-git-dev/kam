import {
    Button,
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuTrigger,
} from "@kam/ui"
import type { ReminderEntryDetail } from "@kam/api"
import { AlarmClock, BellRing, Sparkles } from "@kam/ui/icons"
import { snoozeRunOptions } from "../../../../shared/api/hooks/reminders"
import { useAction } from "../../../../shared/api/useAction"
import { AppLink } from "../../../../shared/components/AppLink"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { LongText } from "../../../../shared/components/LongText"
import { clockText } from "../../../../shared/lib/dates"
import { EntryMark, entryLook, EntryTime, SeenButton, UnreadDot, type RowProps } from "./PlainRow"

const later = [
    ["10m", "In 10 minutes"],
    ["1h", "In 1 hour"],
    ["3h", "In 3 hours"],
    ["tomorrow", "Tomorrow at " + clockText("09:00")],
] as const

/** One run of the person's reminder: its text or Pilot's answer, to read now or later. */
export function ReminderRow({ group, inbox }: RowProps) {
    const entry = group[0]
    const run = entry.detail as ReminderEntryDetail
    // A snoozed run leaves the list until its new time.
    const snooze = useAction(snoozeRunOptions(), [], inbox.refresh)
    const Icon = run.kind === "pilot" ? Sparkles : BellRing
    return (
        // A reminder's words can run to several lines, so its row grows from the top.
        <div className={entryLook + " items-start"}>
            <span className="mt-4.5 flex">
                <UnreadDot seen={entry.seen} />
            </span>
            <div className="flex min-w-0 flex-1 items-start gap-2.5 py-3">
                <EntryMark>
                    <Icon aria-hidden />
                </EntryMark>
                <div className="min-w-0 flex-1">
                    <AppLink
                        href={entry.link}
                        className="block truncate text-sm font-semibold hover:underline max-md:line-clamp-2 max-md:whitespace-normal"
                    >
                        {entry.title}
                    </AppLink>
                    <EntryTime at={entry.at} className="block md:hidden" />
                    <LongText text={run.body || entry.text} chatId={run.sessionId} />
                    <ErrorText error={snooze.error} className="mt-1 text-xs text-bad" />
                </div>
            </div>
            <EntryTime at={entry.at} className="mt-3.5 max-md:hidden" />
            <DropdownMenu>
                <DropdownMenuTrigger
                    render={
                        <Button
                            variant="ghost"
                            size="icon-sm"
                            className="mt-2.5 text-ink-faint opacity-0 group-hover/entry:opacity-100 focus-visible:opacity-100 aria-expanded:opacity-100 pointer-coarse:opacity-100"
                            aria-label={"Snooze · " + entry.title}
                            title="Snooze"
                            disabled={snooze.isPending}
                        />
                    }
                >
                    <AlarmClock size={15} />
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end" className="z-50 w-48">
                    {later.map(([until, name]) => (
                        <DropdownMenuItem
                            key={until}
                            onClick={() => snooze.mutate({ run: run.runId, until })}
                        >
                            {name}
                        </DropdownMenuItem>
                    ))}
                </DropdownMenuContent>
            </DropdownMenu>
            <SeenButton group={group} inbox={inbox} name={entry.title} className="mt-2.5" />
        </div>
    )
}
