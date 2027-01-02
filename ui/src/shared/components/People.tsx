import { useEffect } from "react"
import { useQuery } from "@tanstack/react-query"
import { Bot, Cpu } from "@kam/ui/icons"
import { AppMark } from "./AppMark"
import { CodeHostMark } from "./CodeHostMark"
import { markedAccountsOptions } from "../api/hooks/settings"
import { cn } from "@kam/ui"

// A face is 20 px; a list around it can set --face, --face-text and --face-ring.
export const faces = cn("inline-flex shrink-0 items-center")
const face = cn(
    "face-initials grid size-(--face,20px) place-items-center rounded-full bg-[#465268] font-semibold text-white [box-shadow:var(--face-ring,0_0_0_1px_var(--k-panel))] not-first:-ml-1",
)
export const programFace = face + " rounded-[28%] [&>svg]:size-[66%] [&>img]:size-[74%]"
/** A bot's face, coloured like a person's: in light mode a mid tint of its violet with a darker sign, in dark mode the violet itself. */
export const botFace = cn(
    "bg-[color-mix(in_srgb,#6d4fd0_38%,white)] text-[color-mix(in_srgb,#6d4fd0_75%,black)] dark:bg-[#6d4fd0] dark:text-white",
)
const kindFaces: Record<string, string> = {
    machine: cn("bg-[#56616f]"),
    bot: botFace,
    system: cn("bg-white ring-1 ring-line dark:bg-[#232733]"),
}

export type Someone = { id?: string; name: string }

type Kind = "machine" | "bot" | "system"

const kinds = {
    machine: { badge: "Machine", removed: "Removed machine account", Icon: Cpu },
    bot: { badge: "Bot", removed: "Removed bot", Icon: Bot },
    system: { badge: "System", removed: "", Icon: AppMark },
}

// Accounts of programs, and accounts that were deleted or deactivated. They look the same wherever their name shows.
export function useMarks() {
    const { data } = useQuery({ ...markedAccountsOptions(), staleTime: 60_000 })
    return (id?: string) => {
        const one = id ? data?.find((mark) => mark.id === id) : undefined
        const state = one?.deleted ? "deleted" : one && !one.active ? "deactivated" : undefined
        const kind = one && one.kind !== "person" ? kinds[one.kind as Kind] : undefined
        return {
            state,
            kind,
            host: one?.host || undefined,
            about:
                state === "deleted" ? (kind?.removed ?? "Deleted account") : state && "Deactivated",
        }
    }
}

/** A small mark beside a name, such as Bot. */
export function Badge({ className, children }: { className?: string; children: React.ReactNode }) {
    return (
        <span
            className={cn(
                "inline-flex h-4.5 shrink-0 items-center rounded-sm border border-line px-1.5 align-middle text-xs leading-none font-medium text-ink-faint",
                className,
            )}
        >
            {children}
        </span>
    )
}

export function Name({ id, name, badge }: Someone & { badge?: boolean }) {
    const { state, kind, about } = useMarks()(id)
    return (
        <>
            <span
                className={state === "deleted" ? "text-ink-faint line-through" : undefined}
                title={about}
            >
                {name}
            </span>
            {badge && kind && <Badge className="ml-1.5">{kind.badge}</Badge>}
        </>
    )
}

const color = (name: string) =>
    ["#3972ba", "#a74774", "#14786c", "#7651ad", "#ad611e"][
        Array.from(name).reduce((v, x) => v + x.charCodeAt(0), 0) % 5
    ]

/** Two initials; a small face hides the second (face-initials in styles.css). */
function Initials({ name }: { name: string }) {
    const [first = "", second = ""] = name
        .split(/\s+/)
        .filter(Boolean)
        .map((word) => Array.from(word)[0].toUpperCase())
    return (
        <span data-initials="">
            {first}
            {second && <span data-second="">{second}</span>}
        </span>
    )
}

export function Faces({ people }: { people: Someone[] }) {
    const marks = useMarks()
    if (!people.length) return null
    const names = people
        .map((one) => {
            const { state, kind } = marks(one.id)
            const words = [kind?.badge.toLowerCase(), state].filter(Boolean).join(", ")
            return one.name + (words && " (" + words + ")")
        })
        .join(", ")
    return (
        <span className={faces} title={names} aria-label={names} role="img">
            {people.slice(0, 2).map((one, i) => {
                const name = one.name
                const { state, kind, host } = marks(one.id)
                return (
                    <span
                        key={i}
                        className={cn(
                            (kind
                                ? programFace + " " + (kindFaces[kind.badge.toLowerCase()] ?? "")
                                : face) +
                                (state === "deleted"
                                    ? " bg-[#8b929d]"
                                    : kind
                                      ? ""
                                      : " bg-[color-mix(in_srgb,var(--face-color)_38%,white)] text-[color-mix(in_srgb,var(--face-color)_75%,black)] dark:bg-(--face-color) dark:text-white") +
                                (state === "deactivated" ? " opacity-50" : ""),
                        )}
                        // In light mode a mid tint of the name's colour with darker initials; in dark mode the colour itself.
                        style={
                            kind || state === "deleted"
                                ? undefined
                                : ({ "--face-color": color(name) } as React.CSSProperties)
                        }
                    >
                        {host ? (
                            <CodeHostMark kind={host} size={14} />
                        ) : kind ? (
                            <kind.Icon aria-hidden />
                        ) : (
                            <Initials name={name} />
                        )}
                    </span>
                )
            })}
            {people.length > 2 && <span>+{people.length - 2}</span>}
        </span>
    )
}

// Mentions are part of a text, which the editor draws. They carry the person's ID.
export function FormerMentions() {
    const marks = useMarks()
    useEffect(() => {
        const mark = ({ target }: Event) => {
            const mention =
                target instanceof Element && target.closest<HTMLElement>(".mention[data-person]")
            const about = mention && marks(mention.dataset.person).about
            if (about) mention.title = about
        }
        document.addEventListener("mouseover", mark)
        return () => document.removeEventListener("mouseover", mark)
    })
    const { data } = useQuery({ ...markedAccountsOptions(), enabled: false })
    const deleted = data
        ?.filter((one) => one.deleted)
        .map((one) => `.mention[data-person="${one.id}"]`)
    return deleted?.length ? (
        <style>
            {deleted.join(",") +
                "{color:var(--k-ink-faint);background:var(--k-hover);text-decoration:line-through}"}
        </style>
    ) : null
}
