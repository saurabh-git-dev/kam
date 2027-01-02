import { createContext, useContext, type ReactNode } from "react"
import { Collapsible, CollapsibleContent, CollapsibleTrigger, cn } from "@kam/ui"
import { Check, ChevronRight } from "@kam/ui/icons"
import { EmptyNote } from "./Lists"
import { StatusLine, type Tone } from "./Status"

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
    // A section inside another, such as one tab of a page, heads itself a level down.
    const nested = useContext(InSection)
    const Heading = nested ? "h3" : "h2"
    return (
        <section aria-label={title}>
            <div className="mb-4.5 flex items-start justify-between gap-4">
                <div className="min-w-0">
                    <Heading className={nested ? "font-semibold" : "text-lg font-semibold"}>
                        {title}
                    </Heading>
                    <p className="mt-0.5 text-ink-faint">{about}</p>
                </div>
                {action && <div className="flex flex-none items-center gap-2">{action}</div>}
            </div>
            <InSection value>{children}</InSection>
        </section>
    )
}

const InSection = createContext(false)

export function PageOrCard({
    page,
    title,
    about,
    action,
    empty,
    children,
}: {
    page?: boolean
    title: string
    about: string
    action?: ReactNode
    /** Said in place of the list while it has nothing. */
    empty?: string | false
    children: ReactNode
}) {
    if (page)
        return (
            <div>
                <Section title={title} about={about} action={action}>
                    {empty ? (
                        <EmptyNote>
                            <p>{empty}</p>
                        </EmptyNote>
                    ) : (
                        <div className="overflow-hidden rounded-xl border bg-panel [&>footer]:border-t [&>footer]:px-4 [&>footer]:py-3 [&>footer]:first:border-t-0">
                            {children}
                        </div>
                    )}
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

export type Fact = {
    label: string
    value: ReactNode
    tone?: "good" | "bad" | "warn" | "off"
}

const dots = {
    good: cn("bg-ok"),
    bad: cn("bg-bad"),
    warn: cn("bg-warn"),
    off: cn("bg-ink-faint/40"),
}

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
                    <dt className="text-xs text-ink-faint">{fact.label}</dt>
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
                          <span className="flex size-6 shrink-0 items-center justify-center rounded-full border bg-hover text-xs font-semibold">
                              {step.done ? <Check size={13} aria-label="Done" /> : i + 1}
                          </span>
                          <div className="grid min-w-0 flex-1 gap-0.5 pt-0.5">
                              <strong className="font-medium">{step.title}</strong>
                              {step.about && <div className="text-ink-faint">{step.about}</div>}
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
                    (done ? "bg-ok/15 text-ok" : "bg-hover text-sm font-semibold")
                }
            >
                {done ? <Check size={15} /> : number}
            </span>
            <h3 id={heading} className="self-center text-base font-semibold">
                {title}
                {done && " "}
                {done && <span className="ml-1 text-sm font-normal text-ink-faint">Done</span>}
            </h3>
            {children && <div className="col-start-2 grid gap-3">{children}</div>}
        </li>
    )
}

export function Advanced({
    title = "Advanced",
    defaultOpen,
    children,
    keepMounted,
    className = "mt-6",
}: {
    title?: string
    defaultOpen?: boolean
    children: ReactNode
    /** Keeps the fields in the form while folded, so a save sends them too. */
    keepMounted?: boolean
    className?: string
}) {
    return (
        <Collapsible
            defaultOpen={defaultOpen}
            className={"rounded-xl border bg-panel " + className}
        >
            <CollapsibleTrigger className="group flex w-full items-center gap-2 rounded-xl px-4 py-3 text-left font-medium hover:bg-hover">
                <ChevronRight
                    size={15}
                    aria-hidden
                    className="text-ink-faint transition-transform group-aria-expanded:rotate-90"
                />
                {title}
            </CollapsibleTrigger>
            <CollapsibleContent keepMounted={keepMounted} className="grid gap-4 border-t p-4">
                {children}
            </CollapsibleContent>
        </Collapsible>
    )
}

export function Notes({ rows }: { rows: [string, ReactNode][] }) {
    return (
        <dl className="mb-4.5 grid gap-1.5 rounded-xl bg-hover px-4 py-3">
            {rows.map(([name, text]) => (
                <div key={name} className="grid gap-0 md:grid-cols-[120px_minmax(0,1fr)] md:gap-3">
                    <dt className="font-medium">{name}</dt>
                    <dd className="text-ink-faint">{text}</dd>
                </div>
            ))}
        </dl>
    )
}

export function More({
    title = "Advanced",
    defaultOpen,
    className = "",
    children,
}: {
    title?: string
    defaultOpen?: boolean
    className?: string
    children: ReactNode
}) {
    return (
        <Collapsible defaultOpen={defaultOpen} className={"text-sm " + className}>
            <CollapsibleTrigger className="group flex items-center gap-1 text-ink-faint hover:text-ink">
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
