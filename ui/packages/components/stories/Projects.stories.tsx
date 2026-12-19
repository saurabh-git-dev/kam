import { useState } from "react"
import type { Meta, StoryObj } from "@storybook/react-vite"
import {
    LayoutList,
    Columns3,
    SlidersHorizontal,
    Layers,
    Tag,
    Check,
    CircleDashed,
    CircleCheck,
    CircleFadingArrowUp,
    CalendarDays,
    Repeat2,
    FileText,
    GitPullRequest,
    Link2,
    Lock,
    BookOpen,
    Inbox,
    TriangleAlert,
    Settings,
    Timer,
    Gauge,
    Bell,
    Users,
} from "lucide-react"
import {
    Badge,
    Button,
    WorkCard,
    WorkRow,
    PlanningSummary,
    Sheet,
    SheetContent,
    SheetHeader,
    SheetTitle,
    SheetDescription,
    StatusBadge,
    PriorityBadge,
    PersonAvatar,
    SearchField,
    Checklist,
    Label,
    Switch,
    type WorkState,
    type Work,
    type WorkField,
    type WorkLabel,
    WorkProperties,
    LabelStack,
    LabelChip,
    PropertyChip,
    Popover,
    PopoverContent,
    PopoverTrigger,
    fields,
} from "../src"

export default { title: "Lab/Projects" } satisfies Meta

const states: WorkState[] = [
    { label: "Backlog", kind: "backlog" },
    { label: "In progress", kind: "active" },
    { label: "Done", kind: "done" },
]
const labels: WorkLabel[] = [
    { name: "Frontend", color: "#3586f5" },
    { name: "Design", color: "#a855f7" },
    { name: "Bug", color: "#f43f5e" },
    { name: "Accessibility", color: "#14b8a6" },
    { name: "Documentation", color: "#e99b12" },
    { name: "Backend", color: "#f97316" },
    { name: "Improvement", color: "#10b981" },
]
const items: Work[] = [
    {
        id: "UI-42",
        type: "Feature",
        title: "Add a page tree to the handbook",
        priority: "High",
        state: states[0],
        owner: "Alex Morgan",
        due: "Dec 18",
        labels: [labels[0], labels[1], labels[3]],
        subtasks: 3,
    },
    {
        id: "UI-43",
        type: "Task",
        title: "Verify keyboard navigation",
        priority: "Medium",
        state: states[0],
        labels: [labels[3]],
        cycle: "Cycle 04",
    },
    {
        id: "UI-44",
        type: "Feature",
        title: "Review the editor toolbar",
        priority: "High",
        state: states[1],
        owner: "Rae Lee",
        due: "Dec 14",
        labels: [labels[1]],
        attachments: 2,
    },
    {
        id: "UI-45",
        type: "Document",
        title: "Document access rules",
        priority: "Low",
        state: states[2],
        owner: "Alex Morgan",
        labels: [labels[4]],
        cycle: "Cycle 04",
    },
    {
        id: "UI-46",
        type: "Task",
        title: "Define color tokens",
        priority: "Medium",
        state: states[2],
        owner: "Rae Lee",
        labels: [labels[0], labels[1]],
    },
    {
        id: "UI-47",
        type: "Bug",
        title: "Fix search focus after closing the panel",
        priority: "Urgent",
        state: states[1],
        owner: "Sam Davis",
        due: "Dec 10",
        overdue: true,
        labels: [labels[2], labels[0]],
    },
    {
        id: "UI-48",
        type: "Task",
        title: "Reduce loading time for large pages",
        priority: "None",
        state: states[0],
        owner: "Sam Davis",
        labels: [labels[6], labels[5]],
    },
    {
        id: "UI-49",
        type: "Feature",
        title: "Show linked work in the sidebar",
        priority: "Low",
        state: states[2],
        owner: "Kim Nguyen",
        labels: [labels[6]],
        subtasks: 2,
    },
]
function Project({ startList = false }: { startList?: boolean }) {
    const [work, setWork] = useState(items)
    const [query, setQuery] = useState("")
    const [list, setList] = useState(startList)
    const [hideDone, setHideDone] = useState(false)
    const [selected, select] = useState<string>()
    const [visible, setVisible] = useState<WorkField[]>([...fields])
    const [filter, setFilter] = useState<WorkLabel>()
    const current = work.find((w) => w.id === selected)
    const Entry = list ? WorkRow : WorkCard
    return (
        <div className="space-y-4">
            <div className="flex flex-wrap items-center justify-between gap-3 rounded-lg border bg-background px-3 py-2.5">
                <h1 className="flex items-center gap-2 text-sm font-semibold">
                    <Layers size={17} className="text-primary" />
                    Work items<Badge variant="secondary">{work.length}</Badge>
                </h1>
                <div className="flex flex-wrap items-center gap-2">
                    <div className="w-40">
                        <SearchField label="Find work" value={query} onChange={setQuery} />
                    </div>
                    <div className="inline-flex rounded-md bg-muted p-0.5">
                        {[LayoutList, Columns3].map((Icon, i) => (
                            <Button
                                key={i}
                                variant="ghost"
                                size="icon-sm"
                                className="aria-pressed:bg-background aria-pressed:shadow-xs"
                                aria-label={i ? "Board" : "List"}
                                aria-pressed={list === (i === 0)}
                                onClick={() => setList(i === 0)}
                            >
                                <Icon />
                            </Button>
                        ))}
                    </div>
                    <Popover>
                        <PopoverTrigger render={<Button variant="outline" size="sm" />}>
                            <Tag />
                            {filter ? <LabelChip label={filter} /> : "Labels"}
                        </PopoverTrigger>
                        <PopoverContent align="end" className="w-48 gap-1">
                            <Button
                                variant="ghost"
                                size="sm"
                                className="justify-start"
                                onClick={() => setFilter(undefined)}
                            >
                                All labels
                            </Button>
                            {labels.map((label) => (
                                <Button
                                    key={label.name}
                                    variant="ghost"
                                    size="sm"
                                    className="justify-between"
                                    aria-pressed={filter === label}
                                    onClick={() => setFilter(filter === label ? undefined : label)}
                                >
                                    <LabelChip label={label} />
                                    {filter === label && <Check />}
                                </Button>
                            ))}
                        </PopoverContent>
                    </Popover>
                    <Popover>
                        <PopoverTrigger render={<Button variant="outline" size="sm" />}>
                            <SlidersHorizontal />
                            Display
                        </PopoverTrigger>
                        <PopoverContent align="end">
                            <h2 className="text-xs font-medium text-muted-foreground">
                                Display properties
                            </h2>
                            <div className="flex flex-wrap gap-1.5">
                                {fields.map((field) => (
                                    <Button
                                        key={field}
                                        size="xs"
                                        variant="outline"
                                        className="aria-pressed:bg-muted"
                                        aria-pressed={visible.includes(field)}
                                        onClick={() =>
                                            setVisible(
                                                visible.includes(field)
                                                    ? visible.filter((f) => f !== field)
                                                    : [...visible, field],
                                            )
                                        }
                                    >
                                        {visible.includes(field) && (
                                            <Check className="text-primary" />
                                        )}
                                        {field}
                                    </Button>
                                ))}
                            </div>
                            <Label className="border-t pt-3 text-xs">
                                <Switch checked={hideDone} onCheckedChange={setHideDone} />
                                Hide done
                            </Label>
                        </PopoverContent>
                    </Popover>
                </div>
            </div>
            <div
                className={list ? "overflow-hidden rounded-lg border" : "grid gap-4 md:grid-cols-3"}
            >
                {states.map((state, index) => {
                    if (hideDone && state.kind === "done") return null
                    const Icon = [CircleDashed, CircleFadingArrowUp, CircleCheck][index]
                    const matches = work.filter(
                        (w) =>
                            w.state === state &&
                            (!filter || w.labels?.includes(filter)) &&
                            (w.id + " " + w.title)
                                .toLowerCase()
                                .includes(query.trim().toLowerCase()),
                    )
                    return (
                        <section
                            key={state.kind}
                            className={list ? "divide-y" : "min-w-0 space-y-2"}
                        >
                            <h2 className="flex items-center gap-2 p-2 text-[13px] font-semibold">
                                <Icon
                                    size={15}
                                    className={
                                        [
                                            "text-muted-foreground",
                                            "text-amber-500",
                                            "text-emerald-500",
                                        ][index]
                                    }
                                />
                                {state.label}
                                <span className="text-xs font-normal text-muted-foreground">
                                    {matches.length}
                                </span>
                            </h2>
                            {matches.map((item) => (
                                <Entry
                                    key={item.id}
                                    item={item}
                                    states={states}
                                    visible={visible}
                                    onOpen={() => select(item.id)}
                                    onMove={(next) =>
                                        setWork(
                                            work.map((w) =>
                                                w.id === item.id
                                                    ? {
                                                          ...w,
                                                          state: next,
                                                          overdue:
                                                              next.kind === "done"
                                                                  ? false
                                                                  : w.overdue,
                                                      }
                                                    : w,
                                            ),
                                        )
                                    }
                                />
                            ))}
                            {!matches.length && (
                                <div className="rounded-lg border border-dashed p-4 text-xs text-muted-foreground">
                                    No matching items
                                </div>
                            )}
                        </section>
                    )
                })}
            </div>
            <Sheet
                open={!!current}
                onOpenChange={(open) => {
                    if (!open) select(undefined)
                }}
            >
                <SheetContent>
                    {current && (
                        <>
                            <SheetHeader>
                                <SheetTitle>{current.title}</SheetTitle>
                                <SheetDescription>{current.id}</SheetDescription>
                            </SheetHeader>
                            <div className="space-y-4 px-4">
                                <WorkProperties item={current} limit={10} />
                                <h3 className="flex items-center gap-2 text-sm font-medium">
                                    <Tag size={15} />
                                    Edit labels
                                </h3>
                                <div className="flex flex-wrap gap-1.5">
                                    {labels.map((label) => {
                                        const active = current.labels?.includes(label)
                                        return (
                                            <button
                                                key={label.name}
                                                className="inline-flex cursor-pointer items-center gap-1 rounded-md border border-transparent p-1 hover:bg-muted aria-pressed:border-primary"
                                                aria-pressed={!!active}
                                                onClick={() =>
                                                    setWork(
                                                        work.map((w) =>
                                                            w === current
                                                                ? {
                                                                      ...w,
                                                                      labels: active
                                                                          ? w.labels?.filter(
                                                                                (l) => l !== label,
                                                                            )
                                                                          : [
                                                                                ...(w.labels ?? []),
                                                                                label,
                                                                            ],
                                                                  }
                                                                : w,
                                                        ),
                                                    )
                                                }
                                            >
                                                <LabelChip label={label} />
                                                {active && <Check size={12} />}
                                            </button>
                                        )
                                    })}
                                </div>
                            </div>
                        </>
                    )}
                </SheetContent>
            </Sheet>
        </div>
    )
}
export const List: StoryObj = { render: () => <Project startList /> }
export const LabelsAndChips: StoryObj = {
    render: () => (
        <div className="divide-y rounded-xl border bg-background px-5">
            {[
                ["Labels", <LabelStack key="labels" labels={labels} limit={7} />],
                ["Compact labels", <LabelStack key="compact" labels={labels} />],
                [
                    "Priority",
                    (["Urgent", "High", "Medium", "Low", "None"] as const).map((priority) => (
                        <PriorityBadge key={priority} priority={priority} />
                    )),
                ],
                [
                    "State",
                    (
                        [
                            ...states,
                            { kind: "todo", label: "To do" },
                            { kind: "cancelled", label: "Cancelled" },
                        ] as WorkState[]
                    ).map((state) => <StatusBadge key={state.kind} state={state} />),
                ],
                [
                    "Planning",
                    <>
                        <PropertyChip icon={CalendarDays}>Dec 18</PropertyChip>
                        <PropertyChip icon={Repeat2} tone="text-indigo-500">
                            Cycle 04
                        </PropertyChip>
                        <PropertyChip icon={Timer}>3h</PropertyChip>
                        <PropertyChip icon={Gauge} tone="text-amber-500">
                            5 points
                        </PropertyChip>
                    </>,
                ],
                [
                    "Linked work",
                    <>
                        <PropertyChip icon={GitPullRequest} tone="text-emerald-500">
                            #428
                        </PropertyChip>
                        <PropertyChip icon={Link2}>2 links</PropertyChip>
                        <PropertyChip icon={FileText} tone="text-sky-500">
                            Release notes
                        </PropertyChip>
                        <PropertyChip icon={Lock}>Restricted</PropertyChip>
                    </>,
                ],
                [
                    "Workspace",
                    <>
                        <PropertyChip icon={BookOpen} tone="text-sky-500">
                            Wiki
                        </PropertyChip>
                        <PropertyChip icon={Inbox} tone="text-violet-500">
                            Inbox
                        </PropertyChip>
                        <PropertyChip icon={Bell} tone="text-amber-500">
                            Following
                        </PropertyChip>
                        <PropertyChip icon={Users}>Members</PropertyChip>
                        <PropertyChip icon={Settings}>Settings</PropertyChip>
                    </>,
                ],
                [
                    "Attention",
                    <PropertyChip key="attention" icon={TriangleAlert} tone="text-rose-500">
                        Blocked
                    </PropertyChip>,
                ],
            ].map(([title, children]) => (
                <div key={String(title)} className="flex flex-wrap items-center gap-3 py-4">
                    <h2 className="w-32 text-xs font-medium text-muted-foreground">{title}</h2>
                    <div className="flex min-w-48 flex-1 flex-wrap gap-1.5">{children}</div>
                </div>
            ))}
        </div>
    ),
}

function Planning({ module = false }: { module?: boolean }) {
    const [show, setShow] = useState(false)
    const [entries, setEntries] = useState(
        items.map((w) => ({ id: w.id, label: w.title, done: w.state.kind === "done" })),
    )
    return (
        <div className="max-w-xl space-y-3">
            <PlanningSummary
                title={module ? "Module · Wiki" : "Cycle 04"}
                period={module ? "Documentation" : "Dec 7 – Dec 20"}
                completed={entries.filter((e) => e.done).length}
                total={entries.length}
                onOpen={() => setShow(!show)}
            />
            {show && (
                <div className="rounded-xl border bg-background p-4">
                    <Checklist
                        entries={entries}
                        onChange={(id, done) =>
                            setEntries(entries.map((e) => (e.id === id ? { ...e, done } : e)))
                        }
                    />
                </div>
            )}
        </div>
    )
}

export const Board: StoryObj = { render: () => <Project /> }
export const Cycle: StoryObj = { render: () => <Planning /> }
export const Module: StoryObj = { render: () => <Planning module /> }
export const Properties: StoryObj = {
    render: () => (
        <div className="space-y-4 rounded-xl border bg-background p-5">
            {items.slice(2).map((item) => (
                <div className="flex flex-wrap items-center gap-4" key={item.id}>
                    <Badge variant="secondary">{item.id}</Badge>
                    <StatusBadge state={item.state} />
                    <PriorityBadge priority={item.priority} />
                    <PersonAvatar name={item.owner} />
                </div>
            ))}
        </div>
    ),
}
