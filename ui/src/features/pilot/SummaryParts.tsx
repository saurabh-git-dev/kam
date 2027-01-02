import type { ItemNote, ProjectNote, Point, Topic } from "@kam/api"
import { Fragment, useState, type ReactNode } from "react"
import { Check, ArrowRight, Ban } from "@kam/ui/icons"
import { WorkflowIcon } from "@kam/ui/workflow"
import {
    referenceState,
    type Item,
    type Label,
    type Person,
    type State,
} from "../items/boardDisplay"
import { dayText, isClosed, isOverdue } from "../../shared/lib/dates"
import { ItemPreview, PreviewLink } from "../items/PlanningPreview"
import { Faces, Name } from "../../shared/components/People"
import { cn } from "@kam/ui"

// The work this person already has on screen. Keys outside it stay plain text, so a summary never reveals more.
export type Work = {
    projectKey: string
    items: Item[]
    states: State[]
    labels: Label[]
    people: Pick<Person, "id" | "name">[]
    openItem: (id: string) => void
}

// Where a summary or project card sets its colour; the parts inside read it as --tone.
const tones: Record<string, string> = {
    warn: cn("[--tone:#f19127]"),
    done: cn("[--tone:#22c55e]"),
    next: cn("[--tone:var(--k-primary-text)]"),
}

// Work item keys inside a sentence flow with the text. PreviewLink draws them as a block, so this says otherwise.
const inline = cn(
    "[&>.preview-link]:mx-px [&>.preview-link]:inline-flex! [&>.preview-link]:w-auto! [&>.preview-link]:gap-1! [&>.preview-link]:overflow-visible! [&>.preview-link]:rounded-[5px]! [&>.preview-link]:border [&>.preview-link]:border-line [&>.preview-link]:bg-hover [&>.preview-link]:px-1.5! [&>.preview-link]:py-0! [&>.preview-link]:align-baseline [&>.preview-link]:text-xs! [&>.preview-link]:leading-4.5 [&>.preview-link]:whitespace-nowrap [&>.preview-link_svg]:size-3! [&>.preview-link:hover]:border-primary",
)

const lead = "m-0 text-sm leading-[1.6] " + inline
const column = cn("grid min-w-0 grid-cols-[minmax(0,1fr)]")

const find = (work: Work, key: string) =>
    work.items.find((item) => work.projectKey + "-" + item.number === key.toUpperCase())

function ItemLink({ work, item, full }: { work: Work; item: Item; full?: boolean }) {
    const key = work.projectKey + "-" + item.number
    const state = referenceState(item, work.states)
    return (
        <PreviewLink
            compact
            href={"?item=" + key}
            onOpen={() => work.openItem(item.id)}
            preview={
                <ItemPreview
                    item={item}
                    itemKey={key}
                    state={state}
                    people={work.people}
                    labels={work.labels}
                />
            }
        >
            <WorkflowIcon {...state} />
            <span className={"flex-none text-xs " + (full ? "text-ink-faint" : "text-ink")}>
                {key}
            </span>
            {full && <span className="truncate">{item.title}</span>}
        </PreviewLink>
    )
}

function Linked({ text, work }: { text: string; work: Work }) {
    return text.split(/\b([A-Z][A-Z0-9]*-\d+)\b/).map((part, i) => {
        const item = i % 2 ? find(work, part) : undefined
        return <Fragment key={i}>{item ? <ItemLink work={work} item={item} /> : part}</Fragment>
    })
}

function Part({
    title,
    tone,
    icon,
    children,
}: {
    title: string
    tone: string
    icon: ReactNode
    children: ReactNode
}) {
    return (
        <div className={tones[tone]}>
            <h4 className="m-0 mb-1.5 flex items-center gap-1.5 text-xs font-semibold [&>svg]:text-(--tone)">
                {icon}
                {title}
            </h4>
            <ul className="m-0 ml-1.5 grid list-none gap-1.5 border-l-2 border-[color-mix(in_srgb,var(--tone)_45%,transparent)] py-0 pr-0 pl-3">
                {children}
            </ul>
        </div>
    )
}

function Line({ text, children }: { text: ReactNode; children?: ReactNode }) {
    return (
        <li className="flex flex-wrap items-baseline justify-between gap-x-3 gap-y-0.5 leading-[1.55]">
            <span className={"min-w-0 flex-[1_1_260px] " + inline}>{text}</span>
            {children}
        </li>
    )
}

export function ItemNoteView({ note, work }: { note: ItemNote; work: Work }) {
    // A summary has only names.
    const whoever = (name: string) => work.people.find((p) => p.name === name) ?? { name }
    const points = (rows: Point[]) =>
        rows.map((row, i) => (
            <Line key={i} text={<Linked text={row.text} work={work} />}>
                {row.who && (
                    <span className="inline-flex items-center gap-1.25 text-xs text-ink-faint">
                        <Faces people={[whoever(row.who)]} />
                        <Name {...whoever(row.who)} />
                    </span>
                )}
            </Line>
        ))
    return (
        <div className={column + " gap-4"}>
            <p className={lead}>
                <Linked text={note.now} work={work} />
            </p>
            {note.blocking.length > 0 && (
                <Part title="Blocked by" tone="warn" icon={<Ban size={14} />}>
                    {points(note.blocking)}
                </Part>
            )}
            {note.next.length > 0 && (
                <Part title="Next" tone="next" icon={<ArrowRight size={14} />}>
                    {points(note.next)}
                </Part>
            )}
            {note.decided.length > 0 && (
                <Part title="Decided" tone="done" icon={<Check size={14} />}>
                    {note.decided.map((text, i) => (
                        <Line key={i} text={<Linked text={text} work={work} />} />
                    ))}
                </Part>
            )}
            {note.since && (
                <p className="m-0 text-xs text-ink-faint">
                    There was too much to read, so this leaves out the threads that started before{" "}
                    {dayText(note.since)}.
                </p>
            )}
        </div>
    )
}

function TopicCard({ topic, work, tone }: { topic: Topic; work: Work; tone: string }) {
    const [all, setAll] = useState(false)
    const rows = [...new Set(topic.items)].flatMap((key) => find(work, key) ?? [])
    const shown = all ? rows : rows.slice(0, 3)
    return (
        <li
            className={
                column +
                " gap-1 rounded-lg border border-l-3 border-line border-l-(--tone) bg-panel px-3.5 py-3 " +
                tones[tone]
            }
        >
            <strong>{topic.title}</strong>
            <p className={"m-0 leading-[1.55] text-ink-faint " + inline}>
                <Linked text={topic.text} work={work} />
            </p>
            {rows.length > 0 && (
                <div className={column + " mt-1.5 gap-0.5 border-t border-line pt-2"}>
                    {shown.map((item) => (
                        <div
                            key={item.id}
                            className="flex min-h-7 items-center justify-between gap-2.5"
                        >
                            <ItemLink work={work} item={item} full />
                            <Faces
                                people={work.people.filter((p) => item.assigneeIds.includes(p.id))}
                            />
                        </div>
                    ))}
                    {rows.length > shown.length && (
                        <button
                            type="button"
                            className="justify-self-start py-1 text-xs text-primary-text"
                            onClick={() => setAll(true)}
                        >
                            Show {rows.length - shown.length} more
                        </button>
                    )}
                </div>
            )}
        </li>
    )
}

const factTones = { warn: "text-[#f19127]", danger: "text-[#ef485c]", "": "" }

// The numbers come from the board, not from the model.
export function ProjectFacts({ work, blocked }: { work: Work; blocked: (item: Item) => boolean }) {
    const group = (item: Item) => referenceState(item, work.states)?.stateGroup
    const active = work.items.filter((item) => !item.archivedAt && group(item) !== "cancelled")
    const open = active.filter((item) => !isClosed(group(item)))
    const done = active.length - open.length
    const percent = active.length ? Math.round((100 * done) / active.length) : 0
    const facts = [
        ["In progress", open.filter((item) => group(item) === "started").length, ""],
        ["Blocked", open.filter(blocked).length, "warn"],
        ["Overdue", open.filter((item) => isOverdue(item.dueDate, group(item))).length, "danger"],
        ["No assignee", open.filter((item) => !item.assigneeIds.length).length, ""],
    ] as const
    return (
        <div className="grid gap-2">
            <div className="flex items-baseline justify-between">
                <span>
                    {done} of {active.length} done
                </span>
                <strong>{percent}%</strong>
            </div>
            <div className="h-1.5 overflow-hidden rounded-full bg-line">
                <div
                    className="h-full rounded-full bg-[#22c55e]"
                    style={{ width: percent + "%" }}
                />
            </div>
            <dl className="mt-1.5 mb-0 grid grid-cols-2 gap-2 min-[481px]:grid-cols-4">
                {facts.map(([name, count, tone]) => (
                    <div
                        key={name}
                        className="flex flex-col-reverse rounded-lg border border-line bg-panel px-2.5 py-2"
                    >
                        <dt className="text-[11px] text-ink-faint">{name}</dt>
                        <dd
                            className={
                                "m-0 text-lg font-semibold " + (count ? factTones[tone] : "")
                            }
                        >
                            {count}
                        </dd>
                    </div>
                ))}
            </dl>
        </div>
    )
}

export function ProjectNoteView({ note, work }: { note: ProjectNote; work: Work }) {
    const section = (title: string, rows: Topic[], tone: string) =>
        rows.length > 0 && (
            <section className={column + " gap-2"}>
                <h3 className="m-0 text-[13px] font-semibold">{title}</h3>
                <ul className={column + " gap-2"}>
                    {rows.map((topic, i) => (
                        <TopicCard key={i} topic={topic} work={work} tone={tone} />
                    ))}
                </ul>
            </section>
        )
    return (
        <div className={column + " gap-4"}>
            <p className={lead}>
                <Linked text={note.headline} work={work} />
            </p>
            {section("Needs attention", note.attention, "warn")}
            {section("This week", note.progress, "done")}
        </div>
    )
}
