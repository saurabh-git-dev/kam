import type { ReactNode } from "react"
import { Collapsible, CollapsibleContent, CollapsibleTrigger, cn } from "@kam/ui"
import { Check, ChevronRight } from "@kam/ui/icons"
import { StatusLine, type Tone } from "./Status"

// How a page of the settings is laid out: its title, what is true now, the steps to set something up, and the rarely
// needed parts folded away.

export function Section({
    title,
    about,
    action,
    children,
}: {
    title: string
    about: string
    action?: ReactNode
    children: ReactNode
}) {
    return (
        <section aria-label={title}>
            <div className="mb-4.5 flex items-start justify-between gap-4">
                <div className="min-w-0">
                    <h2 className="text-lg font-semibold">{title}</h2>
                    <p className="mt-0.5 text-muted">{about}</p>
                </div>
                {action && <div className="flex flex-none items-center gap-2">{action}</div>}
            </div>
            {children}
        </section>
    )
}

/** A part that is a page of its own in the settings of a project, and one card of several elsewhere. */
export function PageOrCard({
    page,
    title,
    about,
    action,
    children,
}: {
    page?: boolean
    title: string
    about: string
    action?: ReactNode
    children: ReactNode
}) {
    if (page)
        return (
            <div>
                <Section title={title} about={about} action={action}>
                    <div className="overflow-hidden rounded-xl border bg-panel [&>footer]:border-t [&>footer]:px-4 [&>footer]:py-3 [&>footer]:first:border-t-0">
                        {children}
                    </div>
                </Section>
            </div>
        )
    return (
        <section aria-label={title}>
            <header>
                <div>
                    <h3>{title}</h3>
                    <p>{about}</p>
                </div>
                {action}
            </header>
            {children}
        </section>
    )
}

/** One thing that is true now, for the summary at the top of a page. */
export type Fact = {
    label: string
    value: ReactNode
    /** A dot before the value: working, failing, needing attention, or off. */
    tone?: "good" | "bad" | "warn" | "off"
}

const dots = {
    good: cn("bg-emerald-500"),
    bad: cn("bg-destructive"),
    warn: cn("bg-amber-500"),
    off: cn("bg-muted-foreground/40"),
}

/**
 * What is true now, first on a page: a few facts (what is on, who has access, how the last run went), or one line
 * with its state and a few short words below.
 */
export function Summary(
    props:
        | { facts: Fact[]; label?: string; className?: string }
        | { tone: Tone; title: ReactNode; label?: string; children?: ReactNode },
) {
    if (!("facts" in props)) return <StatusLine {...props} />
    const { facts, label = "Now", className = "mb-6" } = props
    return (
        <dl
            aria-label={label}
            className={
                "grid grid-cols-[repeat(auto-fit,minmax(10rem,1fr))] gap-px overflow-hidden rounded-xl border bg-line " +
                className
            }
        >
            {facts.map((fact) => (
                <div key={fact.label} className="min-w-0 bg-panel px-4 py-3">
                    <dt className="text-xs text-muted">{fact.label}</dt>
                    <dd className="mt-0.5 flex min-w-0 items-center gap-2 font-medium">
                        {fact.tone && (
                            <span
                                aria-hidden
                                className={"size-2 shrink-0 rounded-full " + dots[fact.tone]}
                            />
                        )}
                        <span className="min-w-0 truncate">{fact.value}</span>
                    </dd>
                </div>
            ))}
        </dl>
    )
}

/**
 * What to do to set something up, in order. A step that is done shows a tick. Given steps, each is a title, a line
 * about it and what to fill in; given children, each is a Step card that holds its own forms.
 */
export function Steps({
    label,
    steps,
    className = steps ? "mb-6" : "",
    children,
}: {
    label?: string
    steps?: { title: ReactNode; about?: ReactNode; done?: boolean; children?: ReactNode }[]
    className?: string
    children?: ReactNode
}) {
    return (
        <ol aria-label={label} className={"grid gap-3 " + className}>
            {steps
                ? steps.map((step, i) => (
                      <li key={i} className="flex gap-3">
                          <span className="flex size-6 shrink-0 items-center justify-center rounded-full border bg-soft text-xs font-semibold">
                              {step.done ? <Check size={13} aria-label="Done" /> : i + 1}
                          </span>
                          <div className="grid min-w-0 flex-1 gap-0.5 pt-0.5">
                              <strong className="font-medium">{step.title}</strong>
                              {step.about && <div className="text-muted">{step.about}</div>}
                              {step.children && (
                                  <div className="mt-1.5 grid gap-2">{step.children}</div>
                              )}
                          </div>
                      </li>
                  ))
                : children}
        </ol>
    )
}

/** One step of Steps as a card: its number, or a check once it is done, its title and what to do in it. */
export function Step({
    number,
    title,
    done,
    id = "step",
    children,
}: {
    number: number
    title: string
    done?: boolean
    /** Names the step's heading, where a page has more than one list of steps. */
    id?: string
    children?: ReactNode
}) {
    const heading = id + "-" + number
    return (
        <li
            aria-labelledby={heading}
            className="grid grid-cols-[1.75rem_minmax(0,1fr)] gap-x-3 gap-y-2 rounded-xl border border-line bg-panel p-4"
        >
            <span
                aria-hidden
                className={
                    "flex size-7 items-center justify-center rounded-full " +
                    (done
                        ? "bg-emerald-500/15 text-emerald-700 dark:text-emerald-400"
                        : "bg-soft text-sm font-semibold")
                }
            >
                {done ? <Check size={15} /> : number}
            </span>
            <h3 id={heading} className="self-center text-base font-semibold">
                {title}
                {done && " "}
                {done && <span className="ml-1 text-sm font-normal text-muted">Done</span>}
            </h3>
            {children && <div className="col-start-2 grid gap-3">{children}</div>}
        </li>
    )
}

/** Parts that are rarely needed, folded away in a frame until someone opens them. */
export function Advanced({
    title = "Advanced",
    defaultOpen,
    children,
    keepMounted,
    className = "mt-6",
}: {
    title?: string
    /** Open at first, such as when something in it failed or was used before. */
    defaultOpen?: boolean
    children: ReactNode
    /** Keeps the fields in the form while folded, so a save sends them too. */
    keepMounted?: boolean
    /** Its space above; none inside a grid that already spaces its parts. */
    className?: string
}) {
    return (
        <Collapsible
            defaultOpen={defaultOpen}
            className={"rounded-xl border bg-panel " + className}
        >
            <CollapsibleTrigger className="group flex w-full items-center gap-2 rounded-xl px-4 py-3 text-left font-medium hover:bg-soft">
                <ChevronRight
                    size={15}
                    aria-hidden
                    className="text-muted transition-transform group-aria-expanded:rotate-90"
                />
                {title}
            </CollapsibleTrigger>
            <CollapsibleContent keepMounted={keepMounted} className="grid gap-4 border-t p-4">
                {children}
            </CollapsibleContent>
        </Collapsible>
    )
}

/** What a section is for, where two of them are easy to mix up. */
export function Notes({ rows }: { rows: [string, ReactNode][] }) {
    return (
        <dl className="mb-4.5 grid gap-1.5 rounded-xl bg-soft px-4 py-3">
            {rows.map(([name, text]) => (
                <div key={name} className="grid gap-0 md:grid-cols-[120px_minmax(0,1fr)] md:gap-3">
                    <dt className="font-medium">{name}</dt>
                    <dd className="text-muted">{text}</dd>
                </div>
            ))}
        </dl>
    )
}

/** A few rarely needed fields or words, folded away behind a quiet line. */
export function More({
    title = "Advanced",
    defaultOpen,
    className = "",
    children,
}: {
    title?: string
    /** Open at first, when something in it was used before. */
    defaultOpen?: boolean
    className?: string
    children: ReactNode
}) {
    return (
        <Collapsible defaultOpen={defaultOpen} className={"text-sm " + className}>
            <CollapsibleTrigger className="group flex items-center gap-1 text-muted hover:text-foreground">
                <ChevronRight
                    size={14}
                    aria-hidden
                    className="transition-transform group-aria-expanded:rotate-90"
                />
                {title}
            </CollapsibleTrigger>
            <CollapsibleContent className="mt-2 grid gap-3">{children}</CollapsibleContent>
        </Collapsible>
    )
}
