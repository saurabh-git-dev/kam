import { Button } from "./ui/button"
import { Popover, PopoverTrigger, PopoverContent } from "./ui/popover"
import { useId, useState, type CSSProperties } from "react"
import { AlarmClock } from "lucide-react"
import { drawings } from "./workflowDrawings"

/** The names of every icon kam draws, in the order of the server's table. */
export const workflowIcons = Object.keys(drawings) as (keyof typeof drawings)[]

/** A mask id is unique per drawing on the page, so a hidden icon never takes another's cut-outs with it. */
const unique = (body: string, id: string) =>
    body.replaceAll("kam-", id.replace(/[^\w-]/g, "") + "-")

/** An icon of a status, label, view or column, in its colour. In dark mode the colour is lightened by 30%, so slate,
 * red and indigo stay readable; an unknown name draws a plain circle. */
export function WorkflowIcon({
    icon,
    color,
    size = 15,
    className,
}: {
    icon?: string
    color?: string
    size?: number
    className?: string
}) {
    const id = useId()
    const body = drawings[icon as keyof typeof drawings] ?? drawings.circle
    return (
        <svg
            xmlns="http://www.w3.org/2000/svg"
            width={size}
            height={size}
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth={2}
            strokeLinecap="round"
            strokeLinejoin="round"
            aria-hidden
            style={color ? ({ "--icon": color } as CSSProperties) : undefined}
            className={
                "inline shrink-0" +
                (color
                    ? " text-(--icon) dark:text-[color-mix(in_srgb,var(--icon)_70%,white)]"
                    : "") +
                (className ? " " + className : "")
            }
            dangerouslySetInnerHTML={{ __html: unique(body, id) }}
        />
    )
}

export function SnoozeControl({
    until,
    pending,
    change,
    icon = false,
}: {
    until: string | null
    pending: boolean
    change: (time: string | null) => void
    // An icon button with a tooltip, like the other buttons in a header. "Resume now" moves into the menu.
    icon?: boolean
}) {
    const [custom, setCustom] = useState("")
    const [expanded, expand] = useState(false)
    // oxlint-disable-next-line react/purity -- whether the snooze is still on is read at each render
    const active = !!until && Date.parse(until) > Date.now()
    function save(value: Date | null) {
        if (value && !(value.getTime() > Date.now())) return
        change(value?.toISOString() ?? null)
        expand(false)
        setCustom("")
    }
    function tomorrow() {
        const day = new Date()
        day.setDate(day.getDate() + 1)
        day.setHours(9, 0, 0, 0)
        save(day)
    }
    const action =
        "inline-flex cursor-pointer items-center gap-1.5 rounded-md border border-current/20 px-2 py-1 text-xs font-medium hover:bg-current/5 disabled:opacity-50"
    const label = active
        ? "Snoozed until " +
          new Date(until).toLocaleString([], {
              month: "short",
              day: "numeric",
              hour: "numeric",
              minute: "2-digit",
          })
        : "Snooze"
    const resume = active && (
        <button type="button" className={action} onClick={() => save(null)}>
            Resume now
        </button>
    )
    return (
        <fieldset
            className="flex flex-wrap items-center gap-2"
            disabled={pending}
            aria-label="Item snooze"
        >
            <Popover open={expanded} onOpenChange={expand}>
                {icon ? (
                    <PopoverTrigger
                        render={<Button variant="ghost" size="icon-sm" />}
                        disabled={pending}
                        title={label}
                        aria-label={label}
                    >
                        <AlarmClock size={16} className={active ? "text-amber-500" : undefined} />
                    </PopoverTrigger>
                ) : (
                    <PopoverTrigger className={action} disabled={pending}>
                        <AlarmClock
                            size={14}
                            className={active ? "text-amber-500" : "text-sky-500"}
                        />
                        {label}
                    </PopoverTrigger>
                )}
                {!icon && resume}
                <PopoverContent aria-label="Snooze options" className="z-60 w-60" align="start">
                    {icon && resume}
                    <button
                        type="button"
                        className={action}
                        onClick={() => save(new Date(Date.now() + 3600000))}
                    >
                        1 hour
                    </button>
                    <button type="button" className={action} onClick={tomorrow}>
                        Tomorrow at 9 AM
                    </button>
                    <input
                        aria-label="Snooze until"
                        type="datetime-local"
                        className="m-0 w-auto max-w-full rounded-sm border border-current/20 p-1 text-xs"
                        value={custom}
                        onChange={(e) => setCustom(e.target.value)}
                    />
                    <button
                        type="button"
                        className={action}
                        // oxlint-disable-next-line react/purity -- only a time still ahead can be set
                        disabled={!(Date.parse(custom) > Date.now())}
                        onClick={() => save(new Date(custom))}
                    >
                        Set time
                    </button>
                </PopoverContent>
            </Popover>
        </fieldset>
    )
}

/** The colour of each priority; no priority is muted. */
export const priorityColors: Record<string, string> = {
    urgent: "#ef485c",
    high: "#f19127",
    medium: "#d49b19",
    low: "#5597ec",
}

/**
 * kam's own priority mark: three bars filled up to the priority, a square with "!" for urgent, and the bars crossed
 * out for no priority. Dark mode lightens the colour as for workflow icons.
 */
export function PriorityIcon({
    value,
    size = 14,
    className = "",
    label,
    plain = false,
}: {
    value: string
    size?: number
    className?: string
    /** Read aloud in place of the mark; without it the mark is decoration. */
    label?: string
    /** Three muted bars that stand for priority itself, as in a heading. */
    plain?: boolean
}) {
    const color = plain ? undefined : priorityColors[value]
    const level = plain ? 3 : ({ low: 1, medium: 2, high: 3 }[value] ?? 0)
    return (
        <svg
            viewBox="0 0 16 16"
            width={size}
            height={size}
            role={label ? "img" : undefined}
            aria-label={label}
            aria-hidden={label ? undefined : true}
            className={
                "shrink-0 " +
                (color
                    ? "text-(--icon) dark:text-[color-mix(in_srgb,var(--icon)_70%,white)] "
                    : "text-muted-foreground ") +
                className
            }
            style={color ? ({ "--icon": color } as CSSProperties) : undefined}
        >
            {value === "urgent" ? (
                <>
                    <rect x="1.5" y="1.5" width="13" height="13" rx="3.5" fill="currentColor" />
                    <path d="M8 4.5v4.25" stroke="white" strokeWidth="1.8" strokeLinecap="round" />
                    <circle cx="8" cy="11.4" r="1.05" fill="white" />
                </>
            ) : (
                <>
                    {[0, 1, 2].map((bar) => (
                        <rect
                            key={bar}
                            x={2 + bar * 4.5}
                            y={10 - bar * 3.5}
                            width="3"
                            height={4 + bar * 3.5}
                            rx="1"
                            fill="currentColor"
                            opacity={bar < level ? 1 : 0.28}
                        />
                    ))}
                    {!level && (
                        <path
                            d="M2 14.5 14.5 2"
                            stroke="currentColor"
                            strokeWidth="1.5"
                            strokeLinecap="round"
                        />
                    )}
                </>
            )}
        </svg>
    )
}
