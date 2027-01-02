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
import { EntryTime, SeenButton, type RowProps } from "./PlainRow"

const later = [
    ["10m", "In 10 minutes"],
    ["1h", "In 1 hour"],
    ["3h", "In 3 hours"],
    ["tomorrow", "Tomorrow at 09:00"],
] as const

/** One run of the person's reminder: its text or Pilot's answer, to read now or later. */
export function ReminderRow({ group, inbox }: RowProps) {
    const entry = group[0]
    const run = entry.detail as ReminderEntryDetail
    // A snoozed run leaves the list until its new time.
    const snooze = useAction(snoozeRunOptions(), [], inbox.refresh)
    const Icon = run.kind === "pilot" ? Sparkles : BellRing
    return (
        <>
            <div
                className={
                    "flex items-start gap-2 px-2 py-1 hover:bg-hover sm:px-4 " +
                    (entry.seen ? "" : "bg-blue-500/4.5")
                }
            >
                <div className="flex min-w-0 flex-1 items-start gap-3 py-3">
                    <span className="mt-0.5 shrink-0 rounded-full bg-hover p-1.5 text-primary-text">
                        <Icon size={15} aria-hidden />
                    </span>
                    <div className="min-w-0 flex-1 pl-1">
                        <AppLink
                            href={entry.link}
                            className="mb-1 block truncate text-sm font-semibold hover:underline"
                        >
                            {entry.title}
                        </AppLink>
                        <LongText text={run.body || entry.text} chatId={run.sessionId} />
                        <ErrorText error={snooze.error} className="mt-1 text-xs text-red-500" />
                    </div>
                </div>
                <EntryTime at={entry.at} className="mt-4" />
                <DropdownMenu>
                    <DropdownMenuTrigger
                        render={
                            <Button
                                variant="ghost"
                                size="icon-sm"
                                className="mt-2.5"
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
            <div className="border-b border-line" />
        </>
    )
}
