import type { Reminder } from "@kam/api"
import { Button, Switch } from "@kam/ui"
import {
    Copy,
    MessageSquare,
    Pencil,
    Play,
    RotateCcw,
    Sparkles,
    StickyNote,
    Trash2,
    UserRound,
} from "@kam/ui/icons"
import { useState } from "react"
import { AppLink } from "../../../shared/components/AppLink"
import { agoText, dateText, dayOnly, today, withClock } from "../../../shared/lib/dates"
import { plainText } from "../../../shared/lib/plainText"
import { IconAction, StatusIcon } from "../../settings/SettingsParts"
import type { Reminders } from "../hooks/useReminders"
import { dollars, RunHistory, tones } from "./RunHistory"
import { chatAddress } from "../../../shared/lib/chatAddress"

const kept = 90 * 24 * 60 * 60 * 1000

const ended = (r: Reminder) => !r.nextAt && !!r.endsOn && r.endsOn < today()

function when(r: Reminder) {
    if (ended(r)) return "Ended on " + dayOnly(r.endsOn)
    if (r.paused) return "Paused"
    if (!r.nextAt) return "No more runs"
    return "Next " + dateText(r.nextAt)
}

function Facts({ r }: { r: Reminder }) {
    const facts = [withClock(r.scheduleWords), when(r)]
    if (r.timeZone) facts.push(r.timeZone.replaceAll("_", " "))
    if (r.endsOn && !ended(r)) facts.push("until " + dayOnly(r.endsOn))
    if (r.channels.length) facts.push("to " + r.channels.join(", "))
    if (r.projects.length) facts.push(r.projects.join(", "))
    return <span className="block text-xs text-ink-faint">{facts.join(" · ")}</span>
}

/** Where it is posted, and the item it is about. A place is set only where it was asked for. */
function About({ r, page }: { r: Reminder; page: Reminders }) {
    const places = Object.values(r.places)
    if (!places.length && !r.item) return null
    return (
        <span className="flex items-center gap-1.5 text-xs text-ink-faint">
            {r.item && <span>About {r.item}</span>}
            {r.item && places.length > 0 && " · "}
            {places.length > 0 && (
                <>
                    <span className="truncate">
                        📍{" "}
                        {places
                            .map((one) => one.name + (one.onlyMe ? " · only you" : ""))
                            .join(", ")}
                    </span>
                    <IconAction
                        label="Send it to me directly"
                        disabled={page.busy}
                        onClick={() => page.onlyMe(r)}
                    >
                        <UserRound size={13} />
                    </IconAction>
                </>
            )}
        </span>
    )
}

function LastRun({ r }: { r: Reminder }) {
    if (!r.lastAt || !r.lastStatus) return null
    const [tone, label] = tones[r.lastStatus]
    return (
        <span className="flex items-center gap-1.5 text-xs text-ink-faint">
            <StatusIcon tone={tone} label={label} size={13} />
            Last run {agoText(r.lastAt)}
            {r.kind === "pilot" && r.lastCost > 0 && " · " + dollars(r.lastCost)}
            {r.lastReason && <span className="truncate">· {r.lastReason}</span>}
        </span>
    )
}

/** One reminder, with everything about it on the row; opened, its runs. */
export function ReminderRow({
    r,
    page,
    workspace,
}: {
    r: Reminder
    page: Reminders
    workspace: string
}) {
    const Icon = r.kind === "pilot" ? Sparkles : StickyNote
    const deleted = !!r.deletedAt
    // The runs are read only once the row is opened.
    const [open, setOpen] = useState(false)
    return (
        <li className="border-b border-line">
            <div className="flex items-start gap-3 px-2 py-3 sm:px-4">
                <span className="mt-0.5 shrink-0 rounded-full bg-hover p-1.5 text-primary-text">
                    <Icon size={15} aria-label={r.kind === "pilot" ? "Pilot" : "Note"} />
                </span>
                <div className="grid min-w-0 flex-1 gap-0.5">
                    <span className="truncate text-sm font-semibold">{r.title}</span>
                    <span className="line-clamp-1 text-sm text-ink-faint">{plainText(r.body)}</span>
                    {deleted ? (
                        <span className="text-xs text-ink-faint">
                            Deleted {dayOnly(r.deletedAt ?? "")} · gone for good on{" "}
                            {dayOnly(new Date(Date.parse(r.deletedAt ?? "") + kept).toISOString())}
                        </span>
                    ) : (
                        <>
                            <Facts r={r} />
                            <About r={r} page={page} />
                            <LastRun r={r} />
                        </>
                    )}
                </div>
                {deleted ? (
                    <Button
                        variant="outline"
                        size="sm"
                        disabled={page.busy}
                        onClick={() => page.restore(r)}
                    >
                        <RotateCcw size={14} />
                        Restore
                    </Button>
                ) : (
                    <div className="flex shrink-0 items-center gap-1">
                        <Switch
                            aria-label={(r.paused ? "Turn on " : "Pause ") + r.title}
                            checked={!r.paused}
                            disabled={page.busy}
                            onCheckedChange={(on) => page.pause(r, !on)}
                        />
                        <IconAction label="Edit" onClick={() => page.edit(r)}>
                            <Pencil size={15} />
                        </IconAction>
                        <IconAction label="Duplicate" onClick={() => page.duplicate(r)}>
                            <Copy size={15} />
                        </IconAction>
                        <IconAction
                            label="Delete"
                            disabled={page.busy}
                            onClick={() => page.remove(r)}
                        >
                            <Trash2 size={15} />
                        </IconAction>
                    </div>
                )}
            </div>
            {!deleted && (
                <details
                    className="pr-4 pb-3 pl-13"
                    onToggle={(e) => setOpen(e.currentTarget.open)}
                >
                    <summary className="w-fit cursor-pointer text-xs font-medium text-primary-text">
                        History
                    </summary>
                    <div className="mt-2 flex flex-wrap gap-2">
                        <Button
                            variant="outline"
                            size="sm"
                            disabled={page.busy || r.paused}
                            onClick={() => page.run(r)}
                        >
                            <Play size={14} />
                            Run now
                        </Button>
                        {r.sessionId && (
                            <AppLink
                                className="inline-flex items-center gap-1.5 px-2 text-sm font-medium text-primary-text"
                                href={chatAddress(r.sessionId)}
                            >
                                <MessageSquare size={14} />
                                Open chat
                            </AppLink>
                        )}
                    </div>
                    {open && (
                        <RunHistory workspace={workspace} reminder={r.id} chatId={r.sessionId} />
                    )}
                </details>
            )}
        </li>
    )
}
