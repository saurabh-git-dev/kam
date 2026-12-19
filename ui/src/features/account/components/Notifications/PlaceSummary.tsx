import type { NotificationPreferencesAnswer } from "@kam/api"
import { placeNames, placeSummary, quietSummary, type Provider } from "../../notificationRules"
import type { Tab } from "../../hooks/useNotifications"
import { cn } from "@kam/ui"

const tones = {
    live: cn("bg-emerald-500"),
    quiet: cn("bg-amber-500"),
    off: cn("bg-muted-foreground/40"),
}

/** Where each place stands now, first on the page; each opens its tab. */
export function PlaceSummary({
    data,
    setup,
    onOpen,
}: {
    data: NotificationPreferencesAnswer
    setup: Record<Provider, string | undefined>
    onOpen: (tab: Tab) => void
}) {
    const quiet = quietSummary(data.quiet)
    return (
        <ul
            aria-label="Where you are told now"
            className="flex flex-wrap gap-px overflow-hidden rounded-xl border bg-line"
        >
            {data.places.map((place) => {
                const summary = placeSummary(place.provider, place)
                const problem = setup[place.provider]
                const shown = problem && summary !== "off" ? "not set up" : summary
                return (
                    <Place
                        key={place.provider}
                        name={placeNames[place.provider]}
                        tone={summary !== "off" && !problem ? "live" : "off"}
                        title={problem}
                        summary={shown}
                        onClick={() => onOpen(place.provider)}
                    />
                )
            })}
            <Place
                name="Quiet hours"
                tone={quiet === "off" ? "off" : "quiet"}
                summary={quiet}
                onClick={() => onOpen("open")}
            />
        </ul>
    )
}

function Place({
    name,
    tone,
    title,
    summary,
    onClick,
}: {
    name: string
    tone: keyof typeof tones
    title?: string
    summary: string
    onClick: () => void
}) {
    return (
        <li className="min-w-0 flex-[1_1_10rem] bg-panel">
            <button
                type="button"
                title={title}
                aria-label={name + ": " + summary}
                onClick={onClick}
                className="grid size-full min-w-0 gap-0.5 px-4 py-3 text-left hover:bg-soft"
            >
                <span className="flex items-center gap-2 text-xs text-muted">
                    <span aria-hidden className={"size-2 shrink-0 rounded-full " + tones[tone]} />
                    {name}
                </span>
                <span className="line-clamp-2 font-medium">{summary}</span>
            </button>
        </li>
    )
}
