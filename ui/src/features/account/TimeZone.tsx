import { useState } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { Button } from "@kam/ui"
import { Globe } from "@kam/ui/icons"
import { ErrorText } from "../../shared/components/ErrorText"
import { browserTimeZone, useMe, type Me } from "../../shared/lib/me"
import { authKeys, setTimeZoneOptions, timeZonesOptions } from "../../shared/api/hooks/auth"

const shown = (zone: string) => zone.replaceAll("_", " ")
const named = (text: string) => text.trim().replaceAll(" ", "_")

/** Where the person is, so reminders and "overdue" follow their own day. Type to search, such as Kolkata or Berlin. */
export function TimeZone() {
    const me = useMe().data
    const client = useQueryClient()
    const zones = useQuery({ ...timeZonesOptions(), staleTime: Infinity })
    // What is typed, until it is saved or left; until then the saved zone shows.
    const [typed, setTyped] = useState<string | null>(null)
    const save = useMutation({
        ...setTimeZoneOptions(),
        onSuccess: (saved) => {
            client.setQueryData<Me>(
                authKeys.me(),
                (old) => old && { ...old, timeZone: saved.timeZone },
            )
            setTyped(null)
        },
    })
    if (!me) return null
    const choose = (text: string) => {
        const zone = named(text)
        if (zone === (me.timeZone ?? "")) return
        // Only a whole name from the list, or nothing for the server's zone. The server also takes the browser's names.
        if (zone === "" || zones.data?.includes(zone)) save.mutate(zone)
    }
    const here = browserTimeZone()
    const value = typed ?? shown(me.timeZone ?? "")
    return (
        <div className="flex flex-wrap items-center gap-3 rounded-lg border bg-panel px-4 py-3">
            <Globe className="shrink-0 text-accent" size={18} aria-hidden />
            <label className="min-w-0 flex-1" htmlFor="time-zone">
                <strong>Time zone</strong>
                <p className="text-xs text-muted">
                    Reminders of due dates come on your own day. Pilot uses it for what is overdue.
                    Empty is the server's time zone.
                </p>
            </label>
            <div className="flex flex-wrap items-center gap-2">
                <input
                    id="time-zone"
                    list="time-zone-names"
                    className="w-64"
                    placeholder="Search, such as Kolkata"
                    autoComplete="off"
                    value={value}
                    disabled={save.isPending}
                    onChange={(event) => {
                        setTyped(event.target.value)
                        // Picking from the list saves at once.
                        if (zones.data?.includes(named(event.target.value)))
                            choose(event.target.value)
                    }}
                    onBlur={() => {
                        if (zones.data?.includes(named(value)) || !value.trim()) choose(value)
                        else setTyped(null)
                    }}
                    onKeyDown={(event) => event.key === "Enter" && choose(value)}
                />
                <datalist id="time-zone-names">
                    {zones.data?.map((zone) => (
                        <option key={zone} value={shown(zone)}>
                            {shown(zone)}
                        </option>
                    ))}
                </datalist>
                {here && (
                    <Button
                        variant="outline"
                        disabled={save.isPending}
                        onClick={() => save.mutate(here)}
                    >
                        Use browser time zone
                    </Button>
                )}
            </div>
            <ErrorText error={save.error ?? zones.error} className="basis-full" />
        </div>
    )
}
