import { useState, useEffect, useLayoutEffect, useRef } from "react"
import {
    ArrowUp,
    CircleDot,
    ArrowRight,
    CirclePlus,
    Check,
    ChevronDown,
    ChevronRight,
    Columns2,
    FileText,
    Flag,
    History,
    ListChecks,
    MessageSquare,
    PanelRight,
    Pencil,
    Plus,
    Tag,
    CalendarDays,
    Layers,
    UserRound,
} from "lucide-react"
import {
    Button,
    Tooltip,
    TooltipTrigger,
    TooltipContent,
    Calendar,
    Popover,
    PopoverContent,
    PopoverTrigger,
    SheetContent,
    SheetDescription,
    SheetTitle,
    Tabs,
    TabsList,
    TabsTrigger,
} from "../src"
import {
    priorities,
    AssigneeStack,
    names,
    formatDate,
    Chip,
    colors,
    people,
    states,
    labels,
    type Item,
    type Mark,
} from "./preview-work"

type Change = { body: string; marks?: Mark[] }
type Entry = Change & { author: number; time: string; comment?: boolean }
const personMark = (id: number): Mark => [names[id], UserRound, colors[id]]
const priorityMark = (name: string): Mark => [name, Flag, priorities[name]]
const dateChange = (body: string, from: string, to: string): Change => ({
    body,
    marks: [from, to].map((date) => [
        formatDate(date, true) || "No date",
        CalendarDays,
        date ? "#479bef" : "#8592a5",
    ]),
})
function timestamp() {
    return new Date().toLocaleTimeString("en-US", { hour: "numeric", minute: "2-digit" })
}
const comments = [
    {
        author: 1,
        time: "9:12 AM",
        body: "Can we keep the original formatting when pasting from a README? Nested lists are especially important for the handbook.",
    },
    {
        author: 2,
        time: "9:36 AM",
        body: "Headings and nested lists are working. I’ll check fenced code blocks next.",
    },
    {
        author: 0,
        time: "10:04 AM",
        body: "Please include a plain text example too. We should leave ordinary notes exactly as they are.",
    },
]
export type Notes = {
    draft: string
    timeline: Entry[]
    done: number[]
    description: string
}
export function notesFor(item: Item): Notes {
    const example = item.code === "DOC" && item.id === 54
    return {
        draft: "",
        timeline: [
            {
                author: 0,
                time: example ? "Dec 9" : "Preview",
                body: "",
                marks: [["Created", CirclePlus, "#12a473"]],
            },
            ...(example
                ? [
                      ...[2, 1, 3].map((person) => ({
                          author: 0,
                          time: "Yesterday",
                          body: "Assigned",
                          marks: [personMark(person)],
                      })),
                      { author: 2, time: "9:03 AM", body: "Status", marks: [states[1], states[2]] },
                      { ...comments[0], comment: true },
                      { ...comments[1], comment: true },
                      { author: 1, time: "9:48 AM", body: "Added", marks: [labels[4]] },
                      { ...comments[2], comment: true },
                  ]
                : []),
        ],
        done: example ? [0, 1] : [],
        description: example
            ? "Paste Markdown directly into a wiki page. Keep headings, nested lists and code blocks intact so writers can bring existing guides into kam without reformatting them."
            : "",
    }
}
function Avatar({ person }: { person: number }) {
    return (
        <span
            className="grid size-7 shrink-0 place-items-center rounded-full text-[10px] font-semibold text-white"
            style={{ background: colors[person] }}
        >
            {people[person]}
        </span>
    )
}
function DateControl({
    label,
    value,
    min,
    max,
    change,
}: {
    label: string
    value: string
    min?: string
    max?: string
    change: (iso: string) => void
}) {
    const [open, setOpen] = useState(false)
    const anchor = value || min || max
    return (
        <>
            <span className="flex items-center gap-2 text-muted-foreground">
                <CalendarDays size={15} />
                {label}
            </span>
            <Popover open={open} onOpenChange={setOpen}>
                <PopoverTrigger
                    render={
                        <button
                            aria-label={"Edit " + label.toLowerCase()}
                            className="flex w-fit items-center gap-2 rounded-md p-1 hover:bg-muted"
                        />
                    }
                >
                    <span className={value ? "" : "text-muted-foreground"}>
                        {formatDate(value, true) || "Set date"}
                    </span>
                    <ChevronDown size={13} className="text-muted-foreground" />
                </PopoverTrigger>
                <PopoverContent
                    align="start"
                    className="z-60 max-h-[75dvh] w-fit overflow-auto p-1"
                >
                    <Calendar
                        value={value || null}
                        defaultMonth={anchor ? anchor.slice(0, 7) : undefined}
                        min={min || undefined}
                        max={max || undefined}
                        onValueChange={(next) => {
                            if (typeof next === "string") {
                                change(next)
                                setOpen(false)
                            }
                        }}
                    />
                    <Button
                        size="sm"
                        variant="ghost"
                        disabled={!value}
                        onClick={() => {
                            change("")
                            setOpen(false)
                        }}
                    >
                        Clear {label.toLowerCase()}
                    </Button>
                </PopoverContent>
            </Popover>
        </>
    )
}
type Props = {
    item: Item
    project: string
    notes: Notes
    save: (item: Item, notes: Notes) => void
    start: string
}
export function ItemPreview({ item, project, notes, save, start }: Props) {
    const [tab, setTab] = useState(
        start === "Activity"
            ? "Activity"
            : start === "Comments" || start === "Split"
              ? "Comments"
              : "Overview",
    )
    const [wide, setWide] = useState<boolean | null>(
        start === "Split" ? true : ["Overview", "Comments"].includes(start) ? false : null,
    )
    const [width, setWidth] = useState(window.innerWidth)
    const large = width >= 1024
    const [priorityOpen, setPriorityOpen] = useState(false)
    const [search, setSearch] = useState("")
    const [editing, setEditing] = useState(false)
    const [descriptionDraft, setDescriptionDraft] = useState(notes.description)
    const [renaming, setRenaming] = useState(false)
    const StatusIcon = states[item.state][1]
    const split = large && (wide ?? width >= 1200)
    useEffect(() => {
        const check = () => setWidth(window.innerWidth)
        window.addEventListener("resize", check)
        return () => window.removeEventListener("resize", check)
    }, [])
    const record = (
        event: string | Change,
        patch: Partial<Item> = {},
        extra: Partial<Notes> = {},
    ) =>
        save(
            { ...item, ...patch },
            {
                ...notes,
                ...extra,
                timeline: [
                    ...notes.timeline,
                    {
                        author: 0,
                        ...(typeof event === "string" ? { body: event } : event),
                        time: timestamp(),
                    },
                ],
            },
        )
    const example = item.code === "DOC" && item.id === 54
    const tasks = example
        ? [
              "Preserve headings and nested lists",
              "Handle fenced code blocks",
              "Verify plain text paste",
          ]
        : []
    const active = split && tab === "Overview" ? "Comments" : tab
    const posts = notes.timeline.filter((e) => e.comment)
    const scrollArea = useRef<HTMLDivElement>(null)
    const composer = useRef<HTMLTextAreaElement>(null)
    useLayoutEffect(() => {
        const el = scrollArea.current
        if (el && active === "Comments") el.scrollTop = el.scrollHeight
    }, [active, posts.length, split])
    const submit = () => {
        if (!notes.draft.trim()) return
        save(item, {
            ...notes,
            draft: "",
            timeline: [
                ...notes.timeline,
                { author: 0, time: timestamp(), body: notes.draft.trim(), comment: true },
            ],
        })
        setTab("Comments")
        composer.current?.focus({ preventScroll: true })
    }
    const overview = (
        <div className="space-y-5 p-5 sm:p-6">
            <div className="grid grid-cols-[104px_1fr] items-center gap-y-2 text-[13px]">
                <span className="flex items-center gap-2 text-muted-foreground">
                    <CircleDot size={15} />
                    Status
                </span>
                <Popover>
                    <PopoverTrigger
                        render={
                            <button
                                className="flex h-8 w-fit items-center gap-1.5 rounded-md border px-2 text-xs font-medium hover:bg-muted"
                                aria-label="Change status"
                            />
                        }
                    >
                        <StatusIcon size={15} color={states[item.state][2]} />
                        {states[item.state][0]}
                        <ChevronDown size={12} />
                    </PopoverTrigger>
                    <PopoverContent align="start" className="z-60 w-48">
                        {states.map((m, i) => (
                            <button
                                key={i}
                                className="flex items-center justify-between rounded-md p-1 hover:bg-muted"
                                onClick={() => {
                                    if (i !== item.state)
                                        record(
                                            { body: "Status", marks: [states[item.state], m] },
                                            { state: i },
                                        )
                                }}
                            >
                                <Chip mark={m} />
                                {item.state === i && <Check size={14} />}
                            </button>
                        ))}
                    </PopoverContent>
                </Popover>
                <span className="flex items-center gap-2 text-muted-foreground">
                    <Flag size={15} />
                    Priority
                </span>
                <Popover open={priorityOpen} onOpenChange={setPriorityOpen}>
                    <PopoverTrigger
                        render={
                            <button
                                aria-label="Change priority"
                                className="flex h-8 w-fit items-center gap-1.5 rounded-md border px-2 text-xs hover:bg-muted"
                            />
                        }
                    >
                        <Flag
                            size={13}
                            color={priorities[item.priority]}
                            fill={priorities[item.priority]}
                        />
                        {item.priority}
                        <ChevronDown size={12} />
                    </PopoverTrigger>
                    <PopoverContent className="z-60 w-48 gap-1 p-1.5" align="start">
                        {Object.entries(priorities).map(([name, color]) => (
                            <button
                                key={name}
                                className="flex items-center gap-2 rounded-md px-2 py-1.5 hover:bg-muted"
                                aria-pressed={item.priority === name}
                                onClick={() => {
                                    if (item.priority !== name)
                                        record(
                                            {
                                                body: "Priority",
                                                marks: [
                                                    priorityMark(item.priority),
                                                    priorityMark(name),
                                                ],
                                            },
                                            {
                                                priority: name,
                                            },
                                        )
                                    setPriorityOpen(false)
                                }}
                            >
                                <Flag size={14} color={color} fill={color} />
                                {name}
                                {item.priority === name && <Check size={14} className="ml-auto" />}
                            </button>
                        ))}
                    </PopoverContent>
                </Popover>
                <span className="flex items-center gap-2 text-muted-foreground">
                    <UserRound size={15} />
                    Assignees
                </span>
                <Popover
                    onOpenChange={(open) => {
                        if (!open) setSearch("")
                    }}
                >
                    <Tooltip>
                        <TooltipTrigger
                            render={
                                <PopoverTrigger
                                    aria-label="Edit assignees"
                                    className="flex w-fit items-center gap-2 rounded-md py-0.5 text-left hover:bg-muted"
                                />
                            }
                        >
                            {item.assignees.length === 0 ? (
                                <span className="text-muted-foreground">Unassigned</span>
                            ) : (
                                <AssigneeStack ids={item.assignees} />
                            )}
                            <span className="grid size-6 place-items-center rounded-full border border-dashed border-muted-foreground/60 text-muted-foreground">
                                <Plus size={14} />
                            </span>
                        </TooltipTrigger>
                        <TooltipContent side="right" sideOffset={10} className="z-70">
                            <span className="grid gap-1.5 py-1">
                                {item.assignees.length === 0
                                    ? "Assign people"
                                    : item.assignees.map((id) => (
                                          <span key={id} className="flex items-center gap-2">
                                              <Avatar person={id} />
                                              {names[id]}
                                          </span>
                                      ))}
                            </span>
                        </TooltipContent>
                    </Tooltip>
                    <PopoverContent align="start" className="z-60 w-64">
                        <input
                            aria-label="Find people"
                            className="rounded-md border px-2 py-1.5"
                            placeholder="Find people…"
                            value={search}
                            onChange={(e) => setSearch(e.target.value)}
                        />
                        {!names.some((name) =>
                            name.toLowerCase().includes(search.toLowerCase()),
                        ) && <p className="text-muted-foreground">No people found</p>}
                        {names.map((name, id) => {
                            if (!name.toLowerCase().includes(search.toLowerCase())) return null
                            const selected = item.assignees.includes(id)
                            return (
                                <button
                                    key={id}
                                    aria-pressed={selected}
                                    aria-label={name}
                                    className="flex items-center gap-2 rounded-md p-1 hover:bg-muted"
                                    onClick={() =>
                                        record(
                                            {
                                                body: selected ? "Unassigned" : "Assigned",
                                                marks: [personMark(id)],
                                            },
                                            {
                                                assignees: selected
                                                    ? item.assignees.filter(
                                                          (person) => person !== id,
                                                      )
                                                    : [...item.assignees, id],
                                            },
                                        )
                                    }
                                >
                                    <Avatar person={id} />
                                    {name}
                                    {selected && (
                                        <Check size={16} className="ml-auto text-primary" />
                                    )}
                                </button>
                            )
                        })}
                    </PopoverContent>
                </Popover>
                <DateControl
                    label="Start date"
                    value={item.startDate}
                    max={item.due}
                    change={(date) => {
                        if (date !== item.startDate)
                            record(dateChange("Start date", item.startDate, date), {
                                startDate: date,
                            })
                    }}
                />
                <DateControl
                    label="Due date"
                    value={item.due}
                    min={item.startDate}
                    change={(date) => {
                        if (date !== item.due)
                            record(dateChange("Due date", item.due, date), {
                                due: date,
                            })
                    }}
                />
                <span className="flex items-center gap-2 text-muted-foreground">
                    <Tag size={15} />
                    Labels
                </span>
                <div className="flex flex-wrap items-center gap-1.5">
                    {item.tags.map((t) => (
                        <Chip key={t} mark={labels[t]} />
                    ))}
                    <Popover>
                        <PopoverTrigger
                            render={
                                <Button aria-label="Edit labels" size="icon-xs" variant="outline" />
                            }
                        >
                            <Plus />
                        </PopoverTrigger>
                        <PopoverContent align="start" className="z-60 w-56">
                            {labels.map((m, i) => {
                                const chosen = item.tags.includes(i)
                                return (
                                    <button
                                        key={i}
                                        className="flex items-center justify-between rounded-md p-1 hover:bg-muted"
                                        aria-pressed={chosen}
                                        onClick={() =>
                                            record(
                                                { body: chosen ? "Removed" : "Added", marks: [m] },
                                                {
                                                    tags: chosen
                                                        ? item.tags.filter((x) => x !== i)
                                                        : [...item.tags, i],
                                                },
                                            )
                                        }
                                    >
                                        <Chip mark={m} />
                                        {chosen && <Check size={14} />}
                                    </button>
                                )
                            })}
                        </PopoverContent>
                    </Popover>
                </div>
            </div>
            <section className="border-t pt-4">
                <div className="mb-2 flex items-center justify-between">
                    <h3 className="font-semibold">Description</h3>
                    {!editing && (
                        <Button
                            size="icon-xs"
                            aria-label="Edit description"
                            variant="ghost"
                            onClick={() => setEditing(true)}
                        >
                            <Pencil />
                        </Button>
                    )}
                </div>
                {editing ? (
                    <form
                        onSubmit={(e) => {
                            e.preventDefault()
                            const description = String(
                                new FormData(e.currentTarget).get("description"),
                            ).trim()
                            if (description !== notes.description)
                                record("Updated the description", {}, { description })
                            setEditing(false)
                        }}
                    >
                        <textarea
                            autoFocus
                            className="w-full rounded-lg border p-3"
                            rows={5}
                            name="description"
                            aria-label="Description"
                            value={descriptionDraft}
                            onChange={(e) => setDescriptionDraft(e.target.value)}
                        />
                        <div className="mt-2 flex justify-end gap-2">
                            <Button
                                type="button"
                                size="sm"
                                variant="ghost"
                                onClick={() => {
                                    setDescriptionDraft(notes.description)
                                    setEditing(false)
                                }}
                            >
                                Cancel
                            </Button>
                            <Button size="sm" type="submit">
                                Save
                            </Button>
                        </div>
                    </form>
                ) : notes.description ? (
                    <p className="text-[13px] leading-[1.65] whitespace-pre-wrap text-foreground/85">
                        {notes.description}
                    </p>
                ) : (
                    <button className="text-muted-foreground" onClick={() => setEditing(true)}>
                        Add a description…
                    </button>
                )}
            </section>
            {example && (
                <section className="border-t pt-4">
                    <div className="mb-3 flex items-center gap-2">
                        <ListChecks size={16} className="text-muted-foreground" />
                        <h3 className="font-semibold">Checklist</h3>
                        <span className="text-xs text-muted-foreground">
                            {notes.done.length} / {tasks.length}
                        </span>
                        <progress
                            max={tasks.length}
                            value={notes.done.length}
                            className="ml-auto h-1.5 w-20 accent-emerald-500"
                        />
                    </div>
                    {tasks.map((title, i) => {
                        const done = notes.done.includes(i)
                        return (
                            <label
                                key={title}
                                className="flex items-center gap-2 py-1.5 text-[13px]"
                            >
                                <input
                                    type="checkbox"
                                    className="accent-emerald-600"
                                    checked={done}
                                    onChange={() =>
                                        record(
                                            (done ? "Reopened " : "Completed ") + title,
                                            {},
                                            {
                                                done: done
                                                    ? notes.done.filter((j) => j !== i)
                                                    : [...notes.done, i],
                                            },
                                        )
                                    }
                                />
                                <span className={done ? "text-muted-foreground line-through" : ""}>
                                    {title}
                                </span>
                            </label>
                        )
                    })}
                </section>
            )}
            <details className="group border-t pt-4 text-[13px]">
                <summary className="flex cursor-pointer list-none items-center gap-2 font-medium">
                    <ChevronRight size={15} className="group-open:rotate-90" />
                    More properties
                </summary>
                <div className="mt-3 grid grid-cols-2 gap-3 rounded-lg bg-muted/50 p-3">
                    <span>Project</span>
                    <span>{project}</span>
                    <span>Type</span>
                    <span>Task</span>
                    <span>Creator</span>
                    <span>Alex Rivera</span>
                    {example && (
                        <>
                            <span>Cycle</span>
                            <span>Documentation · December</span>
                            <span>Module</span>
                            <span>Writing tools</span>
                        </>
                    )}
                </div>
            </details>
        </div>
    )
    const feed = (
        <div className="p-5 sm:p-6">
            {active === "Comments" ? (
                <>
                    <div className="mb-5 flex items-center justify-between text-xs text-muted-foreground">
                        <span>Item comments</span>
                        <span>
                            {posts.length} {posts.length === 1 ? "comment" : "comments"}
                        </span>
                    </div>
                    {posts.length === 0 && (
                        <p className="py-8 text-center text-muted-foreground">
                            No comments yet. Add the first one below.
                        </p>
                    )}
                    <ol className="space-y-6">
                        {posts.map((post, index) => (
                            <li key={index} className="flex gap-3">
                                <Avatar person={post.author} />
                                <div className="min-w-0 flex-1">
                                    <div className="flex items-center gap-2 text-[13px]">
                                        <b className="font-semibold">{names[post.author]}</b>
                                        <span className="text-xs text-muted-foreground">
                                            {post.time}
                                        </span>
                                    </div>
                                    <p className="mt-1.5 text-[13px] leading-relaxed whitespace-pre-wrap text-foreground/90">
                                        {post.body}
                                    </p>
                                </div>
                            </li>
                        ))}
                    </ol>
                </>
            ) : (
                <>
                    <p className="mb-5 text-xs text-muted-foreground">Timeline · Newest first</p>
                    <ol>
                        {notes.timeline
                            .toReversed()
                            .map(({ author, body, time, comment, marks }, i) => (
                                <li
                                    key={i}
                                    className="relative ml-3 border-l pb-6 pl-6 last:border-transparent"
                                >
                                    <span className="absolute -left-3 grid size-6 place-items-center rounded-full border bg-card text-muted-foreground">
                                        {comment ? (
                                            <MessageSquare size={12} className="text-primary" />
                                        ) : (
                                            <History size={12} />
                                        )}
                                    </span>
                                    <div className="flex flex-wrap items-center justify-between gap-1 text-[13px]">
                                        <strong className="font-semibold">
                                            {names[author]}
                                            {comment && (
                                                <span className="ml-1 font-normal text-muted-foreground">
                                                    commented
                                                </span>
                                            )}
                                        </strong>
                                        <span className="text-xs text-muted-foreground">
                                            {time}
                                        </span>
                                    </div>
                                    <p
                                        className={
                                            "mt-1 text-[13px] whitespace-pre-wrap text-foreground/85 " +
                                            (comment
                                                ? "rounded-lg border bg-card p-3"
                                                : "flex flex-wrap items-center gap-2 text-muted-foreground")
                                        }
                                    >
                                        {body}
                                        {marks?.map((mark, index) => (
                                            <span
                                                className="inline-flex items-center gap-2 text-foreground"
                                                key={index}
                                            >
                                                {index > 0 && (
                                                    <>
                                                        <ArrowRight
                                                            size={13}
                                                            className="text-muted-foreground"
                                                        />
                                                        <span className="sr-only">to</span>
                                                    </>
                                                )}
                                                <Chip mark={mark} />
                                            </span>
                                        ))}
                                    </p>
                                </li>
                            ))}
                    </ol>
                </>
            )}
        </div>
    )
    return (
        <SheetContent
            className={
                "item-preview gap-0 overflow-hidden bg-background text-foreground " +
                (split ? "item-split" : "")
            }
        >
            <div className="flex h-13 shrink-0 items-center gap-2 border-b px-5 pr-12 text-xs text-muted-foreground">
                <Layers size={15} className="text-primary" />
                <span className="truncate">{project}</span>
                <ChevronRight size={13} />
                <span className="shrink-0 font-medium text-foreground">
                    {item.code}-{item.id}
                </span>
                {large && (
                    <Button
                        className="ml-auto"
                        size="sm"
                        variant="ghost"
                        onClick={() => {
                            setWide(!split)
                            if (split) setTab(active)
                        }}
                    >
                        {split ? <PanelRight /> : <Columns2 />}
                        {split ? "Sidebar" : "Split view"}
                    </Button>
                )}
            </div>
            <div className="shrink-0 px-5 pt-4 pb-3 sm:px-6">
                <SheetTitle className="sr-only">{item.title}</SheetTitle>
                <div className="flex items-start gap-2 text-lg font-semibold tracking-tight sm:text-xl">
                    {renaming ? (
                        <form
                            className="flex w-full gap-1"
                            onSubmit={(e) => {
                                e.preventDefault()
                                const title = String(
                                    new FormData(e.currentTarget).get("title"),
                                ).trim()
                                if (!title) return
                                if (title !== item.title) record("Renamed the work item", { title })
                                setRenaming(false)
                            }}
                        >
                            <input
                                className="min-w-0 flex-1 rounded-sm border px-2"
                                name="title"
                                aria-label="Title"
                                required
                                autoFocus
                                defaultValue={item.title}
                            />
                            <Button aria-label="Save title" size="icon-sm" type="submit">
                                <Check />
                            </Button>
                            <Button
                                size="sm"
                                variant="ghost"
                                type="button"
                                onClick={() => setRenaming(false)}
                            >
                                Cancel
                            </Button>
                        </form>
                    ) : (
                        <>
                            <span className="line-clamp-2 wrap-anywhere" title={item.title}>
                                {item.title}
                            </span>
                            <Button
                                variant="ghost"
                                size="icon-xs"
                                className="text-muted-foreground"
                                aria-label="Rename item"
                                onClick={() => setRenaming(true)}
                            >
                                <Pencil />
                            </Button>
                        </>
                    )}
                </div>
                <SheetDescription className="sr-only">
                    Work item preview for {project}
                </SheetDescription>
            </div>
            <div
                className={
                    split
                        ? "grid min-h-0 flex-1 grid-cols-[1.1fr_1fr] border-t"
                        : "flex min-h-0 flex-1 flex-col"
                }
            >
                {split && <div className="min-h-0 overflow-y-auto border-r">{overview}</div>}
                <div className="flex min-h-0 flex-1 flex-col">
                    <Tabs
                        value={active}
                        onValueChange={(value) => setTab(String(value))}
                        className="shrink-0 border-b px-3 sm:px-5"
                    >
                        <TabsList variant="line" className="mb-1 max-w-full">
                            {!split && (
                                <TabsTrigger value="Overview" className="text-[13px]">
                                    <FileText />
                                    Overview
                                </TabsTrigger>
                            )}
                            <TabsTrigger value="Comments" className="text-[13px]">
                                <MessageSquare />
                                Comments{" "}
                                <span className="rounded-sm bg-muted px-1.5 text-[11px]">
                                    {posts.length}
                                </span>
                            </TabsTrigger>
                            <TabsTrigger value="Activity" className="text-[13px]">
                                <History />
                                Activity
                            </TabsTrigger>
                        </TabsList>
                    </Tabs>
                    <div
                        className="min-h-0 flex-1 overflow-y-auto overscroll-contain wrap-anywhere"
                        key={active}
                        ref={scrollArea}
                        role="region"
                        aria-label={active}
                    >
                        {active === "Overview" ? overview : feed}
                    </div>
                    <footer className="shrink-0 border-t bg-background p-3 sm:p-4">
                        <form
                            className="rounded-xl border bg-card p-2.5 shadow-xs focus-within:border-primary"
                            onSubmit={(e) => {
                                e.preventDefault()
                                submit()
                            }}
                        >
                            <textarea
                                ref={composer}
                                aria-label="Add a comment"
                                placeholder="Add a comment…"
                                value={notes.draft}
                                rows={2}
                                onChange={(e) => save(item, { ...notes, draft: e.target.value })}
                                onKeyDown={(e) => {
                                    if ((e.ctrlKey || e.metaKey) && e.key === "Enter") {
                                        e.preventDefault()
                                        submit()
                                    }
                                }}
                                className="block max-h-28 min-h-10 w-full resize-none px-1 text-[13px] outline-none"
                            />
                            <div className="flex items-center justify-between gap-2">
                                <span className="px-1 text-[11px] text-muted-foreground">
                                    Preview only · Ctrl + Enter
                                </span>
                                <Button type="submit" size="sm" disabled={!notes.draft.trim()}>
                                    <ArrowUp />
                                    Comment
                                </Button>
                            </div>
                        </form>
                    </footer>
                </div>
            </div>
        </SheetContent>
    )
}
