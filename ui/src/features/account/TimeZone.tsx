import { useState } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { Button } from "@kam/ui"
import { Globe } from "@kam/ui/icons"
import { ErrorText } from "../../shared/components/ErrorText"
import { browserTimeZone, useMe, type Me } from "../../shared/lib/me"
import { authKeys, setTimeZoneOptions, timeZonesOptions } from "../../shared/api/hooks/auth"

const shown = (zone: string) => zone.replaceAll("_", " ")
const named = (text: string) => text.trim().replaceAll(" ", "_")

/** The person's own time zone, as it is typed and saved. */
function useTimeZone() {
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
    const saved = me?.timeZone ?? ""
    const choose = (text: string) => {
        const zone = named(text)
        if (zone === saved) return
        // Only a whole name from the list, or nothing for the server's zone. The server also takes the browser's names.
        if (zone === "" || zones.data?.includes(zone)) save.mutate(zone)
    }
    return { me, zones, save, choose, setTyped, value: typed ?? shown(saved) }
}

function ZoneInput({
    id,
    zone,
    className,
}: {
    id: string
    zone: ReturnType<typeof useTimeZone>
    className?: string
}) {
    const { zones, save, choose, setTyped, value } = zone
    return (
        <>
            <input
                id={id}
                list={id + "-names"}
                className={className}
                placeholder="Search, such as Kolkata"
                autoComplete="off"
                value={value}
                disabled={save.isPending}
                onChange={(event) => {
                    setTyped(event.target.value)
                    if (zones.data?.includes(named(event.target.value))) choose(event.target.value)
                }}
                onBlur={() => {
                    if (zones.data?.includes(named(value)) || !value.trim()) choose(value)
                    else setTyped(null)
                }}
                onKeyDown={(event) => event.key === "Enter" && choose(value)}
            />
            <datalist id={id + "-names"}>
                {zones.data?.map((one) => (
                    <option key={one} value={shown(one)}>
                        {shown(one)}
                    </option>
                ))}
            </datalist>
        </>
    )
}

/** Only the field, for a page that has a few of them. */
export function TimeZoneField() {
    const zone = useTimeZone()
    return (
        <div>
            <label htmlFor="your-time-zone">Your time zone</label>
            <ZoneInput id="your-time-zone" zone={zone} />
            <ErrorText error={zone.save.error ?? zone.zones.error} />
        </div>
    )
}

export function TimeZone() {
    const zone = useTimeZone()
    const { me, save } = zone
    if (!me) return null
    const here = browserTimeZone()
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
                <ZoneInput id="time-zone" zone={zone} className="w-64" />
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
            <ErrorText error={save.error ?? zone.zones.error} className="basis-full" />
        </div>
    )
}
