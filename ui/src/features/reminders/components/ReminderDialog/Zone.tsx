import { useQuery } from "@tanstack/react-query"
import { useState } from "react"
import { Button } from "@kam/ui"
import { timeZonesOptions } from "../../../../shared/api/hooks/auth"
import type { ReminderForm } from "../../hooks/useReminderForm"

const words = (zone: string) => zone.replaceAll("_", " ")

/** The time zone it runs in: the person's own unless they pick another for this reminder. */
export function Zone({ form, shown }: { form: ReminderForm; shown: string }) {
    const { draft, change } = form
    const [open, setOpen] = useState(!!draft.timeZone)
    const zones = useQuery({ ...timeZonesOptions(), staleTime: Infinity, enabled: open })
    if (!open)
        return (
            <p className="flex flex-wrap items-center gap-1 text-sm text-muted">
                In your time zone{shown && `, ${words(shown)}`}.
                <Button
                    variant="link"
                    size="sm"
                    className="h-auto p-0"
                    onClick={() => setOpen(true)}
                >
                    Use another
                </Button>
            </p>
        )
    return (
        <div className="flex flex-wrap items-center gap-2 text-sm">
            <label htmlFor="reminder-zone">Time zone</label>
            <input
                id="reminder-zone"
                list="reminder-zones"
                className="w-56 max-w-full rounded-md border border-line bg-canvas px-2 py-1"
                placeholder="Yours"
                value={words(draft.timeZone)}
                onChange={(e) => change({ timeZone: e.target.value.trim().replaceAll(" ", "_") })}
            />
            <datalist id="reminder-zones">
                {zones.data?.map((one) => (
                    <option key={one} value={words(one)}>
                        {words(one)}
                    </option>
                ))}
            </datalist>
            <Button
                variant="link"
                size="sm"
                className="h-auto p-0"
                onClick={() => {
                    change({ timeZone: "" })
                    setOpen(false)
                }}
            >
                Use my default
            </Button>
        </div>
    )
}
