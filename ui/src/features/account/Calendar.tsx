import { useQuery } from "@tanstack/react-query"
import { Button, Skeleton } from "@kam/ui"
import { CalendarDays } from "@kam/ui/icons"
import {
    authKeys,
    calendarLinkOptions,
    newCalendarLinkOptions,
    removeCalendarLinkOptions,
} from "../../shared/api/hooks/auth"
import { useAction } from "../../shared/api/useAction"
import { confirm } from "../../shared/lib/confirm"
import { ErrorText } from "../../shared/components/ErrorText"
import { dateText } from "../../shared/lib/dates"
import { Advanced, CopyField, day, Steps } from "../settings/SettingsParts"
import { productName } from "../../shared/lib/product"

/** A secret link that shows someone's dates in their own calendar program. */
export function Calendar() {
    const link = useQuery(calendarLinkOptions())
    const keys = [authKeys.calendarLink()]
    const make = useAction(newCalendarLinkOptions(), keys)
    const remove = useAction(removeCalendarLinkOptions(), keys, () => make.reset())
    const data = link.data
    const busy = make.isPending || remove.isPending
    if (data && !data.on && !data.link) return null
    return (
        <section aria-labelledby="calendar-title" className="grid grid-cols-[minmax(0,1fr)] gap-4">
            <div className="flex flex-wrap items-start justify-between gap-x-4 gap-y-2">
                <div className="min-w-60 flex-1">
                    <h2 id="calendar-title" className="text-base font-semibold">
                        Calendar
                    </h2>
                    <p className="mt-1 text-muted">
                        Your open work items with a due date, and the cycles of your projects, in
                        Google Calendar, Outlook or Apple Calendar. They only read. Signing out
                        everywhere ends the link.
                    </p>
                </div>
                {data?.on && !data.link && (
                    <Button variant="outline" disabled={busy} onClick={() => make.mutate()}>
                        <CalendarDays /> Create link
                    </Button>
                )}
            </div>
            {link.isPending && <Skeleton className="h-14 w-full" />}
            {data && !data.on && (
                <p role="status" className="rounded-xl border bg-panel px-4 py-3 text-muted">
                    Calendar links are switched off in this {productName}. Yours does not work now.
                </p>
            )}
            {data?.link && (
                <div className="flex flex-wrap items-center gap-2 rounded-xl border bg-panel px-4 py-3">
                    <span className="min-w-40 flex-1">
                        <strong className="block font-medium">Calendar link</strong>
                        <small className="text-muted">
                            Created {day(data.link.createdAt)} ·{" "}
                            {data.link.usedAt
                                ? "last read " + dateText(data.link.usedAt)
                                : "not read yet"}
                        </small>
                    </span>
                    <Button
                        variant="outline"
                        size="sm"
                        disabled={busy}
                        onClick={() =>
                            confirm(
                                {
                                    title: "Remove your calendar link?",
                                    about: "Calendars that use it no longer get your dates.",
                                    action: "Remove",
                                    danger: true,
                                },
                                () => remove.mutate(),
                            )
                        }
                    >
                        Remove
                    </Button>
                </div>
            )}
            {make.data && (
                <div className="grid gap-3 rounded-xl border bg-panel p-4">
                    <CopyField label="Your calendar link" value={make.data.url} />
                    <p className="text-muted">
                        Copy it now, it is not shown again. Keep it to yourself: whoever has it can
                        read these dates and titles.
                    </p>
                    <Steps
                        className=""
                        label="Add it to your calendar"
                        steps={[
                            { title: "Copy the link above" },
                            {
                                title: "Subscribe to it in your calendar",
                                about: (
                                    <ul className="list-disc space-y-1 pl-5">
                                        <li>Google Calendar: Other calendars → + → From URL</li>
                                        <li>Outlook: Add calendar → Subscribe from web</li>
                                        <li>Apple Calendar: File → New Calendar Subscription</li>
                                    </ul>
                                ),
                            },
                            {
                                title: "Give it time",
                                about: `Google and Outlook on the web fetch it from the internet, so they need an address of ${productName} that can be reached from there. They look for changes by themselves, often only a few times a day.`,
                            },
                        ]}
                    />
                </div>
            )}
            {data?.on && data.link && (
                <Advanced className="" title="A new link">
                    <p className="text-muted">
                        When the link got out, make a new one. The present link stops working, and
                        calendars that use it need the new one.
                    </p>
                    <div>
                        <Button
                            variant="outline"
                            disabled={busy}
                            onClick={() =>
                                confirm(
                                    {
                                        title: "Make a new calendar link?",
                                        about: "The present link stops working. Calendars that use it need the new one.",
                                        action: "New link",
                                    },
                                    () => make.mutate(),
                                )
                            }
                        >
                            New link
                        </Button>
                    </div>
                </Advanced>
            )}
            <ErrorText error={link.error ?? make.error ?? remove.error} />
        </section>
    )
}
