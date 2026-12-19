import {
    priorities,
    formatDate,
    AssigneeStack,
    states,
    labels,
    Chip,
    type Item,
} from "./preview-work"
import { ItemPreview, notesFor, type Notes } from "./item-preview"
import { useState } from "react"
import "./redesign.css"
import { useGlobals } from "storybook/preview-api"
import type { Meta, StoryObj } from "@storybook/react-vite"
import {
    Aperture,
    ArrowUpRight,
    BookOpen,
    Box,
    CalendarDays,
    Check,
    ChevronRight,
    ChevronsUpDown,
    Columns3,
    FileText,
    Filter,
    Flag,
    FolderKanban,
    Inbox,
    Layers,
    List,
    ListChecks,
    Lock,
    Moon,
    PanelLeft,
    Plus,
    RefreshCw,
    Search,
    Settings2,
    SlidersHorizontal,
    Sun,
    Table2,
    X,
    Map,
    type LucideIcon,
} from "lucide-react"
import {
    Button,
    DropdownMenu,
    DropdownMenuTrigger,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuSeparator,
    DropdownMenuGroup,
    DropdownMenuLabel,
    Input,
    Sheet,
    SheetContent,
    SheetHeader,
    SheetTitle,
    SheetDescription,
    Popover,
    PopoverTrigger,
    PopoverContent,
} from "../src"

export default { title: "Lab/Redesign", parameters: { layout: "fullscreen" } } satisfies Meta
const sections: [string, LucideIcon][] = [
    ["Work items", Layers],
    ["Cycles", RefreshCw],
    ["Modules", Box],
]
const layouts: [string, LucideIcon][] = [
    ["Board", Columns3],
    ["List", List],
    ["Table", Table2],
]
const samples: [string, number, number[], string, boolean][] = [
    ["Capture feedback from the beta group", 0, [0], "Dec 16", true],
    ["Add shortcuts to the page tree", 0, [], "Dec 18", false],
    ["Define offline editing rules", 0, [3], "Dec 19", false],
    ["Restore focus after a search", 1, [1], "Dec 14", true],
    ["Polish the document outline", 1, [], "Dec 16", false],
    ["Write the release checklist", 1, [2], "Dec 20", false],
    ["Support Markdown paste in the editor", 2, [4], "Dec 13", true],
    ["Link work items to wiki pages", 2, [], "Dec 15", false],
    ["Keep private pages out of search", 2, [4], "Dec 17", false],
    ["Add a compact label picker", 3, [], "Dec 10", false],
    ["Remember the selected layout", 3, [], "Dec 11", false],
    ["Create another page index", 4, [5], "Dec 9", false],
]
const seed = samples.map(([title, state, tags, due, high], i) => ({
    id: 48 + i,
    title,
    state,
    tags,
    due: "2026-12-" + due.slice(4).padStart(2, "0"),
    startDate: i === 6 ? "2026-12-10" : "",
    priority: high ? "High" : "No priority",
    assignees: [i % 4],
}))
function sampleProject(project: string, code: string, modules: string[], titles?: string[]) {
    const items = seed.slice(0, titles?.length ?? seed.length).map((item, i) => ({
        ...item,
        code,
        assignees: code === "DOC" && item.id === 54 ? [2, 1, 3] : item.assignees,
        title: titles?.[i] ?? item.title,
    }))
    return {
        project,
        code,
        items,
        modules,
        cycles: [project + " · December", project + " · January"],
    }
}
const spaces = [
    {
        name: "Northstar",
        code: "NS",
        color: "#3768c7",
        docs: ["Release checklist", "Editor shortcuts", "Access rules"],
        projects: [
            sampleProject("Documentation", "DOC", ["Writing tools", "Navigation", "Research"]),
            sampleProject(
                "Platform",
                "PLT",
                ["Infrastructure", "Accounts"],
                [
                    "Rotate staging certificates",
                    "Measure job latency",
                    "Update login help",
                    "Fix retry handling",
                    "Audit project roles",
                    "Test backup restore",
                    "Improve monitoring",
                    "Verify data exports",
                ],
            ),
        ],
    },
    {
        name: "Studio",
        code: "ST",
        color: "#8d54bd",
        docs: ["Design handoff", "Editor shortcuts", "Access rules"],
        projects: [
            sampleProject(
                "Product design",
                "UX",
                ["Foundations", "Components"],
                [
                    "Audit navigation",
                    "Align icon sizes",
                    "Compare button states",
                    "Adjust focus rings",
                    "Prototype empty states",
                    "Review typography",
                    "Publish design guidelines",
                    "Test mobile layouts",
                ],
            ),
        ],
    },
]
const phases = [
    [
        "01",
        "Shell and navigation",
        "Keep the switcher, My work, Inbox, Wiki and projects in the workspace sidebar. Expand each project to find Items, Cycles and Modules. Use the gear for project settings. Keep search and Ctrl K available everywhere.",
        "Open a deep link, switch projects and use Back without losing the selected view.",
    ],
    [
        "02",
        "Work items first",
        "Keep five statuses. Hide Cancelled until enabled in Display. Reuse one query and one selection model across Board, List and Table. Turn creation into a quick form. Keep filters visible when active.",
        "At 1280 × 720 show the first card above the fold. Clear a restrictive filter in one click. Test manual order, keyboard moves and bulk edits.",
    ],
    [
        "03",
        "Item details and planning",
        "Use a side panel with title, rich description, properties, sub-items, relations, development links and activity. Move cycles and modules to project submenus with progress and scoped item lists.",
        "Escape returns focus to the same card. Snooze, reopen, duplicate links and permissions survive a reload.",
    ],
    [
        "04",
        "Workspace and settings",
        "Give Inbox a split reading pane, My work a personal list and Search grouped results. Separate personal connections, workspace integrations and project workflow settings.",
        "Test admin, member and viewer access. Hide management actions from viewers. Keep Slack discussions in Slack.",
    ],
    [
        "05",
        "Wiki and shared editor",
        "Prototype nested pages, slash commands, Markdown paste, HTML sanitization, backlinks and version history. Reuse editing controls in item descriptions. Confirm editor dependencies before installation.",
        "Round-trip headings, lists and code. Enforce page access on direct links, search, previews and exports. Test autosave conflicts.",
    ],
    [
        "06",
        "Pilot rollout",
        "Introduce the new shell behind a workspace flag. Compare it with the current routes using the same data. Check light and dark themes, keyboard, touch, reduced motion and screen readers.",
        "Switch back without data changes. Retire old screens only after project workflows pass on desktop and mobile.",
    ],
]
const row =
    "flex w-full items-center gap-2.5 rounded-md px-2.5 py-2 text-left hover:bg-muted aria-pressed:bg-primary/10 aria-pressed:text-primary dark:aria-pressed:text-sky-300"
const heading = "text-[11px] font-semibold uppercase tracking-wider text-muted-foreground"
function Roadmap() {
    return (
        <article className="mx-auto max-w-4xl p-5 sm:p-10">
            <p className={heading}>kam / Design proposal</p>
            <h1 className="mt-3 text-3xl font-semibold tracking-tight">Put the work in view</h1>
            <p className="mt-3 max-w-2xl text-sm/6 text-muted-foreground">
                The previous board began 749 px down a 720 px screen. The latest fix brought it to
                493 px. Aim for the first card within 200 px on desktop. Give every secondary
                control a predictable home.
            </p>
            <div className="my-6 grid gap-3 sm:grid-cols-3">
                {[
                    ["Always visible", "Project, current view, count and New item"],
                    ["On demand", "Filters, display, quick create and details"],
                    ["Dedicated screens", "Planning, wiki, members and workflow"],
                ].map(([a, b]) => (
                    <div key={a} className="rounded-xl border bg-sidebar p-4">
                        <b>{a}</b>
                        <p className="mt-2 leading-5 text-muted-foreground">{b}</p>
                    </div>
                ))}
            </div>
            <h2 className="mb-2 text-lg font-semibold">Delivery order</h2>
            {phases.map(([n, title, desc, test]) => (
                <section key={n} className="flex gap-4 border-t py-5">
                    <span className="font-mono text-muted-foreground">{n}</span>
                    <div>
                        <h3 className="font-semibold">{title}</h3>
                        <p className="my-1.5 leading-5">{desc}</p>
                        <p className="flex gap-2 leading-5 text-muted-foreground">
                            <Check size={15} className="mt-0.5 shrink-0 text-emerald-500" />
                            {test}
                        </p>
                    </div>
                </section>
            ))}
            <p className={heading}>Plane references</p>
            <div className="mt-3 flex flex-wrap gap-4">
                {[
                    ["Navigation", "workspaces-and-users/customize-navigation"],
                    ["Display", "core-concepts/issues/display-options"],
                    ["Item details", "work-items/work-item-details"],
                    ["Pages", "pages/nested-pages"],
                ].map(([title, path]) => (
                    <a
                        className="inline-flex items-center gap-1 underline"
                        key={title}
                        href={"https://docs.plane.so/" + path}
                        target="_blank"
                        rel="noreferrer"
                    >
                        {title}
                        <ArrowUpRight size={13} />
                    </a>
                ))}
            </div>
        </article>
    )
}
function Preview({ start, dark, toggle }: { start: string; dark: boolean; toggle: () => void }) {
    const [nav, setNav] = useState(window.innerWidth >= 1024)
    const [page, setPage] = useState(start === "Design plan" ? start : "Work items")
    const [layout, setLayout] = useState("Board")
    const [workspaces, setWorkspaces] = useState(spaces)
    const [active, setActive] = useState(0)
    const workspace = workspaces[active]
    const [expanded, setExpanded] = useState([spaces[0].projects[0].code])
    const [projectIndex, setProjectIndex] = useState(0)
    const { projects, docs } = workspace
    const { items, project, code, cycles, modules } = projects[projectIndex]
    const workspaceItems = projects.flatMap((p) => p.items)
    const linked = projects[0].items[6]
    const updateWorkspace = (updates: Partial<typeof workspace>) =>
        setWorkspaces((current) => current.map((w, i) => (i === active ? { ...w, ...updates } : w)))
    const [showCancelled, setShowCancelled] = useState(false)
    const [focus, setFocus] = useState<Item | null>(
        ["Overview", "Comments", "Split", "Responsive", "Activity"].includes(start) ? linked : null,
    )
    const [notes, setNotes] = useState<Record<string, Notes>>({})
    const noteKey = focus ? workspace.code + "-" + focus.code + "-" + focus.id : ""
    const [tag, setTag] = useState(-1)
    const [term, setTerm] = useState("")
    const [details, setDetails] = useState(true)
    const [doc, setDoc] = useState(0)
    const focusProject = projects.find((p) => p.code === focus?.code) ?? projects[projectIndex]
    const jump = (dest: string) => {
        setPage(dest)
        if (window.innerWidth < 1024) setNav(false)
    }
    const create = (state = 0) =>
        setFocus({
            code,
            title: "",
            state,
            id: items.length + 48,
            assignees: [0],
            startDate: "",
            due: "",
            tags: [],
            priority: "No priority",
        })
    const isNew = focus && !focusProject.items.some((i) => i.id === focus.id)
    const matches = (page === "My work" ? workspaceItems : items).filter(
        (i) =>
            (page !== "My work" || i.assignees.includes(0)) &&
            (tag < 0 || i.tags.includes(tag)) &&
            (i.code + "-" + i.id + " " + i.title).toLowerCase().includes(term.trim().toLowerCase()),
    )
    const visible = showCancelled ? matches : matches.filter((i) => i.state !== 4)
    const hiddenCount = matches.length - visible.length
    const clear = () => {
        setTerm("")
        setTag(-1)
    }
    const board = ["Work items", "My work"].includes(page)
    const planning = ["Cycles", "Modules"].includes(page)
    const renderItem = (i: Item) => {
        const grid = layout === "Board" && board
        return (
            <button
                key={i.code + i.id}
                onClick={() => setFocus(i)}
                className={
                    grid
                        ? "block w-full rounded-lg border bg-card p-3 text-left shadow-xs transition-colors hover:border-primary/60"
                        : "flex w-full min-w-152.5 items-center gap-3 border-b px-4 py-2.5 text-left hover:bg-muted/60"
                }
            >
                <span className="flex shrink-0 items-center gap-1.5 text-[11px] font-medium text-muted-foreground">
                    <ListChecks size={14} className="text-sky-500" /> {i.code}-{i.id}
                    {i.priority !== "No priority" && (
                        <Flag
                            size={13}
                            className="ml-auto"
                            style={{ color: priorities[i.priority], fill: priorities[i.priority] }}
                            aria-label={i.priority + " priority"}
                        />
                    )}
                </span>
                <span className={grid ? "mt-2 block leading-5 font-medium" : "flex-1 font-medium"}>
                    {i.title}
                </span>
                {!grid && <Chip mark={states[i.state]} />}
                <span
                    className={
                        grid
                            ? "mt-3 flex flex-wrap items-center gap-1.5"
                            : "flex min-w-48 items-center justify-end gap-2"
                    }
                >
                    {i.tags.map((t) => (
                        <Chip key={t} mark={labels[t]} />
                    ))}
                    {details && (
                        <>
                            <span className="ml-auto inline-flex items-center gap-1 text-[11px] text-muted-foreground">
                                {(i.due || i.startDate) && <CalendarDays size={12} />}
                                {i.due
                                    ? formatDate(i.due)
                                    : i.startDate
                                      ? "Starts " + formatDate(i.startDate)
                                      : ""}
                            </span>
                            {i.assignees.length > 0 && <AssigneeStack ids={i.assignees} compact />}
                        </>
                    )}
                </span>
            </button>
        )
    }
    return (
        <div className="kam-preview">
            <div className="fixed inset-0 flex bg-background font-sans text-[13px] text-foreground [&_button]:cursor-pointer">
                {nav && (
                    <>
                        <button
                            aria-label="Dismiss navigation"
                            className="absolute inset-0 z-10 bg-black/30 lg:hidden"
                            onClick={() => setNav(false)}
                        />
                        <aside className="absolute inset-y-0 z-20 flex w-56 shrink-0 flex-col gap-0.5 overflow-y-auto border-r bg-sidebar p-3 lg:static">
                            <div className="mb-1 flex items-center gap-2 p-1 text-sm font-semibold tracking-tight">
                                <span className="rounded-lg bg-primary p-1.5 text-primary-foreground">
                                    <Aperture size={17} />
                                </span>
                                kam{" "}
                                <span className="ml-auto rounded-sm border px-1.5 py-0.5 text-[10px] font-normal text-muted-foreground">
                                    Preview
                                </span>
                            </div>
                            <DropdownMenu>
                                <DropdownMenuTrigger
                                    className="mb-2 flex w-full items-center gap-2 rounded-lg border bg-background px-2 py-1.5 text-left font-medium hover:bg-muted"
                                    aria-label={"Workspace: " + workspace.name}
                                >
                                    <span
                                        className="grid size-5 shrink-0 place-items-center rounded-sm text-xs font-semibold text-white"
                                        style={{ backgroundColor: workspace.color }}
                                    >
                                        {workspace.name[0]}
                                    </span>
                                    <span className="truncate">{workspace.name}</span>
                                    <ChevronsUpDown
                                        size={14}
                                        className="ml-auto shrink-0 text-muted-foreground"
                                    />
                                </DropdownMenuTrigger>
                                <DropdownMenuContent align="start" className="z-50 w-56">
                                    <DropdownMenuGroup>
                                        <DropdownMenuLabel>Switch workspace</DropdownMenuLabel>
                                        {workspaces.map((w, i) => (
                                            <DropdownMenuItem
                                                key={w.code}
                                                aria-current={i === active ? "true" : undefined}
                                                onClick={() => {
                                                    if (i === active) return
                                                    setActive(i)
                                                    setExpanded([w.projects[0].code])
                                                    setShowCancelled(false)
                                                    setProjectIndex(0)
                                                    setDoc(0)
                                                    setFocus(null)
                                                    clear()
                                                    jump("Work items")
                                                }}
                                            >
                                                <span
                                                    className="grid size-5 shrink-0 place-items-center rounded-sm text-xs font-semibold text-white"
                                                    style={{ backgroundColor: w.color }}
                                                >
                                                    {w.name[0]}
                                                </span>
                                                <span className="truncate">{w.name}</span>
                                                {i === active && (
                                                    <Check className="ml-auto text-primary" />
                                                )}
                                            </DropdownMenuItem>
                                        ))}
                                    </DropdownMenuGroup>
                                    <DropdownMenuSeparator />
                                    <DropdownMenuItem onClick={() => jump("Workspace settings")}>
                                        <Settings2 />
                                        Workspace settings
                                    </DropdownMenuItem>
                                </DropdownMenuContent>
                            </DropdownMenu>
                            <button
                                className={row}
                                aria-pressed={page === "My work"}
                                onClick={() => {
                                    clear()
                                    jump("My work")
                                }}
                            >
                                <ListChecks size={16} />
                                My work
                            </button>
                            <button
                                className={row}
                                aria-pressed={page === "Inbox"}
                                onClick={() => jump("Inbox")}
                            >
                                <Inbox size={16} />
                                Inbox
                                <span className="ml-auto text-xs text-muted-foreground">2</span>
                            </button>
                            <button
                                className={row}
                                aria-pressed={page === "Wiki"}
                                onClick={() => jump("Wiki")}
                            >
                                <BookOpen size={16} />
                                Wiki
                            </button>
                            <p className={heading + " mt-6 mb-1 px-2"}>Projects</p>
                            <nav
                                aria-label="Projects"
                                className="min-h-0 flex-1 overflow-y-auto pb-3"
                            >
                                {projects.map((p, i) => {
                                    const current = projectIndex === i
                                    const open = expanded.includes(p.code)
                                    const select = (dest: string) => {
                                        setProjectIndex(i)
                                        setTag(-1)
                                        setTerm("")
                                        jump(dest)
                                    }
                                    return (
                                        <section key={p.code} aria-label={p.project}>
                                            <div className="flex items-center">
                                                <button
                                                    className="flex min-w-0 flex-1 items-center gap-1.5 rounded-md px-1 py-2 text-left font-medium hover:bg-muted"
                                                    aria-expanded={open}
                                                    onClick={() =>
                                                        setExpanded(
                                                            open
                                                                ? expanded.filter(
                                                                      (c) => c !== p.code,
                                                                  )
                                                                : [...expanded, p.code],
                                                        )
                                                    }
                                                >
                                                    <ChevronRight
                                                        size={14}
                                                        className={open ? "rotate-90" : ""}
                                                    />
                                                    <FolderKanban
                                                        size={15}
                                                        color={i ? "#9b76db" : "#4496df"}
                                                    />
                                                    <span className="truncate">{p.project}</span>
                                                </button>
                                                <button
                                                    className="rounded-sm p-1.5 text-muted-foreground hover:bg-muted hover:text-foreground"
                                                    aria-label={p.project + " settings"}
                                                    onClick={() => select("Settings")}
                                                >
                                                    <Settings2 size={14} />
                                                </button>
                                            </div>
                                            {open && (
                                                <div className="ml-3 border-l pl-2">
                                                    {sections.map(([dest, Icon]) => (
                                                        <button
                                                            key={dest}
                                                            className={row + " py-1.5"}
                                                            aria-pressed={current && page === dest}
                                                            onClick={() => select(dest)}
                                                        >
                                                            <Icon size={15} />
                                                            {dest === "Work items" ? "Items" : dest}
                                                        </button>
                                                    ))}
                                                </div>
                                            )}
                                        </section>
                                    )
                                })}
                            </nav>
                            <div className="mt-auto border-t pt-2">
                                <button
                                    className={row}
                                    aria-pressed={page === "Design plan"}
                                    onClick={() => jump("Design plan")}
                                >
                                    <Map size={16} />
                                    Design plan
                                </button>
                                <button className={row} onClick={toggle}>
                                    {dark ? <Sun size={16} /> : <Moon size={16} />}
                                    {dark ? "Light" : "Dark"} theme
                                </button>
                            </div>
                        </aside>
                    </>
                )}
                <div className="flex min-w-0 flex-1 flex-col">
                    <header className="flex h-13 shrink-0 items-center gap-2 border-b px-3 sm:px-5">
                        <Button
                            variant="ghost"
                            size="icon-sm"
                            aria-label="Toggle navigation"
                            onClick={() => setNav(!nav)}
                        >
                            <PanelLeft />
                        </Button>
                        <span className="hidden items-center gap-2 text-muted-foreground sm:flex">
                            {page === "Settings" || sections.some(([n]) => n === page)
                                ? project
                                : workspace.name}
                            <ChevronRight size={14} />
                        </span>
                        <strong className="font-semibold">{page}</strong>
                        {board && (
                            <span className="rounded-sm bg-muted px-1.5 text-xs tabular-nums">
                                {visible.length}
                            </span>
                        )}
                        {board && hiddenCount > 0 && (
                            <button
                                onClick={() => setShowCancelled(true)}
                                className="hidden text-xs text-muted-foreground hover:underline sm:block"
                            >
                                {hiddenCount} cancelled hidden
                            </button>
                        )}
                        <div className="ml-auto" />
                        {page !== "Design plan" && (
                            <Button
                                variant="ghost"
                                size="sm"
                                aria-label="Design plan"
                                onClick={() => jump("Design plan")}
                            >
                                <Map />
                                <span className="hidden sm:inline">Design plan</span>
                            </Button>
                        )}
                        {board ? (
                            <Button size="sm" onClick={() => create()}>
                                <Plus />
                                New item
                            </Button>
                        ) : (
                            <Button size="sm" variant="outline" onClick={() => jump("Work items")}>
                                <Layers />
                                Work items
                            </Button>
                        )}
                    </header>
                    {board && (
                        <>
                            <div className="flex shrink-0 flex-wrap items-center gap-2 border-b px-3 py-2 sm:px-5">
                                <div className="flex rounded-lg border bg-muted/60 p-0.5">
                                    {layouts.map(([n, Icon]) => (
                                        <button
                                            key={n}
                                            aria-label={n}
                                            title={n}
                                            aria-pressed={layout === n}
                                            onClick={() => setLayout(n)}
                                            className="flex items-center gap-1.5 rounded-md px-2 py-1 text-xs text-muted-foreground aria-pressed:bg-background aria-pressed:text-foreground aria-pressed:shadow-xs"
                                        >
                                            <Icon size={15} />
                                        </button>
                                    ))}
                                </div>
                                <label className="ml-auto flex items-center gap-2 text-muted-foreground">
                                    <Search size={15} />
                                    <input
                                        aria-label="Search items"
                                        className="w-16 text-xs sm:w-28"
                                        placeholder="Search"
                                        value={term}
                                        onChange={(e) => setTerm(e.target.value)}
                                    />
                                </label>
                                <Popover>
                                    <PopoverTrigger
                                        render={
                                            <Button
                                                size="sm"
                                                variant="outline"
                                                aria-label="Filter"
                                            />
                                        }
                                    >
                                        <Filter />
                                        <span className="hidden sm:inline">Filter</span>
                                    </PopoverTrigger>
                                    <PopoverContent align="end" className="w-52">
                                        <b className="px-2">Label</b>
                                        {labels.map(([n, Icon, c], t) => (
                                            <button
                                                className={row}
                                                key={n}
                                                onClick={() => setTag(tag === t ? -1 : t)}
                                            >
                                                <Icon size={15} color={c} />
                                                {n}
                                                {tag === t && (
                                                    <Check className="ml-auto" size={16} />
                                                )}
                                            </button>
                                        ))}
                                    </PopoverContent>
                                </Popover>
                                <Popover>
                                    <PopoverTrigger
                                        render={
                                            <Button
                                                size="sm"
                                                variant="outline"
                                                aria-label="Display"
                                            />
                                        }
                                    >
                                        <SlidersHorizontal />
                                        <span className="hidden sm:inline">Display</span>
                                    </PopoverTrigger>
                                    <PopoverContent align="end" className="w-56">
                                        <label className="flex gap-2">
                                            <input
                                                type="checkbox"
                                                checked={details}
                                                onChange={() => setDetails(!details)}
                                            />
                                            Dates and assignees
                                        </label>
                                        <label className="flex gap-2">
                                            <input
                                                type="checkbox"
                                                checked={showCancelled}
                                                onChange={(e) => setShowCancelled(e.target.checked)}
                                            />
                                            Show cancelled
                                        </label>
                                    </PopoverContent>
                                </Popover>
                                {(tag >= 0 || term) && (
                                    <Button variant="outline" size="sm" onClick={clear}>
                                        {tag >= 0 ? labels[tag][0] : "Clear search"}
                                        <X />
                                    </Button>
                                )}
                            </div>
                            {!visible.length ? (
                                <div className="m-auto space-y-4 text-center">
                                    <p>No items match this view.</p>
                                    <Button
                                        variant="outline"
                                        onClick={() => {
                                            clear()
                                            setShowCancelled(true)
                                        }}
                                    >
                                        Show all items
                                    </Button>
                                </div>
                            ) : layout === "Table" ? (
                                <div className="overflow-auto">
                                    <div className="flex min-w-152.5 gap-3 border-b bg-muted/50 px-4 py-2 text-xs text-muted-foreground">
                                        <span className="w-16">ID</span>
                                        <span className="flex-1">Title</span>
                                        <span className="w-20">Status</span>
                                        <span className="w-48">Properties</span>
                                    </div>
                                    {visible.map(renderItem)}
                                </div>
                            ) : (
                                <div
                                    className={
                                        layout === "Board"
                                            ? "flex flex-1 gap-3 overflow-auto bg-muted/40 px-4 pb-4 dark:bg-[#101318]"
                                            : "flex-1 overflow-auto"
                                    }
                                >
                                    {states.map(([n, Icon, c], index) => {
                                        if (index === 4 && !showCancelled) return null
                                        const group = visible.filter((i) => i.state === index)
                                        return (
                                            <section
                                                key={n}
                                                className={
                                                    layout === "Board"
                                                        ? "min-w-[76vw] flex-1 sm:min-w-48.75"
                                                        : "min-w-152.5"
                                                }
                                            >
                                                <div
                                                    className={
                                                        "flex h-11 items-center gap-2 font-semibold " +
                                                        (layout === "Board"
                                                            ? "px-1"
                                                            : "border-b bg-muted/40 px-4")
                                                    }
                                                >
                                                    <Icon size={16} color={c} />
                                                    {n}
                                                    <span className="text-xs font-normal text-muted-foreground">
                                                        {group.length}
                                                    </span>
                                                    <Button
                                                        aria-label={"Create in " + n}
                                                        size="icon-xs"
                                                        variant="ghost"
                                                        className="ml-auto"
                                                        onClick={() => create(index)}
                                                    >
                                                        <Plus />
                                                    </Button>
                                                </div>
                                                <div
                                                    className={
                                                        layout === "Board" ? "grid gap-2" : ""
                                                    }
                                                >
                                                    {group.map(renderItem)}
                                                </div>
                                            </section>
                                        )
                                    })}
                                </div>
                            )}
                        </>
                    )}
                    {!board && (
                        <div className="flex-1 overflow-auto">
                            {page === "Design plan" && <Roadmap />}
                            {planning && (
                                <div className="mx-auto max-w-4xl p-6">
                                    <h1 className="mb-5 text-xl font-semibold">{page}</h1>
                                    {(page === "Cycles" ? cycles : modules).map((n, i, all) => {
                                        const scoped = items.filter(
                                            (item) => item.id % all.length === i,
                                        )
                                        const done = scoped.filter(
                                            (item) => item.state === 3,
                                        ).length
                                        return (
                                            <details
                                                key={n}
                                                open={i === 0}
                                                className="mb-4 overflow-x-auto rounded-xl border"
                                            >
                                                <summary className="cursor-pointer bg-sidebar p-4 font-semibold">
                                                    {n}
                                                    <span className="float-right text-xs font-normal">
                                                        {done} of {scoped.length} done
                                                    </span>
                                                </summary>
                                                {scoped.map(renderItem)}
                                            </details>
                                        )
                                    })}
                                </div>
                            )}
                            {page === "Inbox" && (
                                <div className="mx-auto max-w-3xl p-6">
                                    <h2 className="mb-4 text-lg font-semibold">Updates</h2>
                                    {workspaceItems
                                        .filter(
                                            (i) =>
                                                i.id === 54 ||
                                                (projects.length === 1 && i.id === 55),
                                        )
                                        .map((i, j) => (
                                            <button
                                                key={i.code + i.id}
                                                className={row + " border-b py-4"}
                                                onClick={() => setFocus(i)}
                                            >
                                                <Inbox size={16} />
                                                <span>
                                                    <b>
                                                        {j ? "Assigned to you" : "Review requested"}
                                                    </b>
                                                    <br />
                                                    {i.code}-{i.id} · {i.title}
                                                </span>
                                            </button>
                                        ))}
                                </div>
                            )}
                            {page === "Wiki" && (
                                <div className="flex min-h-full flex-col md:flex-row">
                                    <div className="w-full shrink-0 border-r bg-sidebar p-4 md:w-56">
                                        <h3 className={heading + " mb-3"}>Workspace pages</h3>
                                        {docs.map((n, i) => (
                                            <button
                                                key={n}
                                                aria-pressed={doc === i}
                                                className={row + (i ? " pl-6" : "")}
                                                onClick={() => setDoc(i)}
                                            >
                                                <FileText size={15} />
                                                {n}
                                            </button>
                                        ))}
                                    </div>
                                    <article className="mx-auto w-full max-w-3xl px-6 py-10 text-[15px]/7 sm:px-12">
                                        <span className="flex items-center gap-2 text-xs text-muted-foreground">
                                            <Lock size={13} />
                                            Workspace members · Reading preview
                                        </span>
                                        <h1 className="my-6 text-3xl font-semibold tracking-tight">
                                            {docs[doc]}
                                        </h1>
                                        {doc === 0 ? (
                                            <>
                                                <p>
                                                    {active === 0
                                                        ? "Before publishing the handbook, verify that everyone can find the right page and only see the content shared with them."
                                                        : "Before handing off a design, confirm that the component library and mobile layouts are ready."}
                                                </p>
                                                <h2 className="mt-7 mb-2 text-xl font-semibold">
                                                    Before launch
                                                </h2>
                                                {(active === 1
                                                    ? [
                                                          "Check the color palette",
                                                          "Verify keyboard focus",
                                                          "Review touch targets",
                                                      ]
                                                    : [
                                                          "Confirm the page hierarchy",
                                                          "Test Markdown paste in the editor",
                                                          "Check search results as a guest",
                                                      ]
                                                ).map((n, i) => (
                                                    <label
                                                        key={n}
                                                        className="flex items-center gap-3 py-1"
                                                    >
                                                        <input
                                                            type="checkbox"
                                                            defaultChecked={!i}
                                                        />
                                                        {n}
                                                    </label>
                                                ))}
                                                <h2 className="mt-7 mb-3 text-xl font-semibold">
                                                    Linked work
                                                </h2>
                                                <button
                                                    className={row + " border"}
                                                    onClick={() => setFocus(linked)}
                                                >
                                                    <Layers size={16} /> {linked.code}-{linked.id} ·{" "}
                                                    {linked.title}
                                                </button>
                                            </>
                                        ) : (
                                            <p>
                                                {doc === 1
                                                    ? "Type / to insert a block. Use Ctrl K to link a page or work item. Paste Markdown to keep list and heading structure."
                                                    : "A page link never grants access. Readers must have access to the source project and the linked content."}
                                            </p>
                                        )}
                                    </article>
                                </div>
                            )}
                            {page === "Workspace settings" && (
                                <article key={workspace.code} className="mx-auto max-w-2xl p-6">
                                    <h1 className="text-xl font-semibold">Workspace settings</h1>
                                    <p className="mt-2 text-sm text-muted-foreground">
                                        Changes to {workspace.name} only apply in this preview.
                                    </p>
                                    <form
                                        className="my-6 grid gap-3 rounded-xl border p-5"
                                        onSubmit={(e) => {
                                            e.preventDefault()
                                            const name = String(
                                                new FormData(e.currentTarget).get("name"),
                                            ).trim()
                                            if (name) updateWorkspace({ name })
                                        }}
                                    >
                                        <label className="grid gap-2 font-medium">
                                            Workspace name
                                            <Input
                                                name="name"
                                                defaultValue={workspace.name}
                                                required
                                                maxLength={32}
                                                pattern=".*\S.*"
                                            />
                                        </label>
                                        <Button className="justify-self-start" type="submit">
                                            Save changes
                                        </Button>
                                    </form>
                                    <p className={heading}>Projects</p>
                                    {projects.map((p, i) => (
                                        <button
                                            key={p.code}
                                            className={row + " mt-2 border"}
                                            onClick={() => {
                                                setProjectIndex(i)
                                                clear()
                                                jump("Work items")
                                            }}
                                        >
                                            <FolderKanban size={16} />
                                            {p.project}
                                            <ChevronRight size={15} className="ml-auto" />
                                        </button>
                                    ))}
                                </article>
                            )}
                            {page === "Settings" && (
                                <article className="mx-auto max-w-2xl p-6">
                                    <h1 className="text-xl font-semibold">Project workflow</h1>
                                    <p className="mt-2 mb-6 text-muted-foreground">
                                        Preview of defaults for new projects
                                    </p>
                                    {[states, labels].map((set, i) => (
                                        <section className="mb-7" key={i}>
                                            <h2 className={heading + " mb-2"}>
                                                {i ? "Labels" : "Statuses"}
                                            </h2>
                                            {set.map((m, j) => (
                                                <div
                                                    className="flex items-center justify-between border-t py-2.5"
                                                    key={m[0]}
                                                >
                                                    <Chip mark={m} />
                                                    <span className="text-xs text-muted-foreground">
                                                        {i
                                                            ? j
                                                                ? "Optional"
                                                                : "Required"
                                                            : [
                                                                  "Backlog",
                                                                  "Unstarted",
                                                                  "Started",
                                                                  "Completed",
                                                                  "Cancelled",
                                                              ][j]}
                                                    </span>
                                                </div>
                                            ))}
                                        </section>
                                    ))}
                                </article>
                            )}
                        </div>
                    )}
                </div>
                <Sheet
                    open={!!focus}
                    onOpenChange={(open) => {
                        if (!open) setFocus(null)
                    }}
                >
                    {focus && !isNew ? (
                        <ItemPreview
                            key={noteKey}
                            item={focus}
                            project={focusProject.project}
                            start={start}
                            notes={notes[noteKey] ?? notesFor(focus)}
                            save={(item, n) => {
                                setNotes((old) => ({ ...old, [noteKey]: n }))
                                if (item !== focus) {
                                    setFocus(item)
                                    updateWorkspace({
                                        projects: projects.map((p) =>
                                            p.code === item.code
                                                ? {
                                                      ...p,
                                                      items: p.items.map((i) =>
                                                          i.id === item.id ? item : i,
                                                      ),
                                                  }
                                                : p,
                                        ),
                                    })
                                }
                            }}
                        />
                    ) : (
                        <SheetContent className="overflow-y-auto">
                            {focus && (
                                <form
                                    onSubmit={(e) => {
                                        e.preventDefault()
                                        if (!focus.title.trim()) return
                                        updateWorkspace({
                                            projects: projects.map((p) =>
                                                p.code !== focus.code
                                                    ? p
                                                    : {
                                                          ...p,
                                                          items: [...p.items, focus],
                                                      },
                                            ),
                                        })
                                        setFocus(null)
                                        clear()
                                    }}
                                >
                                    <SheetHeader>
                                        <SheetTitle>New item</SheetTitle>
                                        <SheetDescription>
                                            {focusProject.project} · Preview only
                                        </SheetDescription>
                                    </SheetHeader>
                                    <div className="grid gap-5 px-5 pb-6">
                                        <label className="grid gap-2 text-sm">
                                            Title
                                            <Input
                                                required
                                                value={focus.title}
                                                onChange={(e) =>
                                                    setFocus({ ...focus, title: e.target.value })
                                                }
                                            />
                                        </label>
                                        <label className="grid gap-2 text-sm">
                                            Status
                                            <select
                                                className="rounded-md border bg-background p-2"
                                                value={focus.state}
                                                onChange={(e) =>
                                                    setFocus({
                                                        ...focus,
                                                        state: Number(e.target.value),
                                                    })
                                                }
                                            >
                                                {states.map(([n], i) => (
                                                    <option key={n} value={i}>
                                                        {n}
                                                    </option>
                                                ))}
                                            </select>
                                        </label>
                                        <fieldset>
                                            <legend className="mb-2 text-sm">Labels</legend>
                                            <div className="flex flex-wrap gap-2">
                                                {labels.map((m, i) => (
                                                    <button
                                                        key={i}
                                                        type="button"
                                                        aria-pressed={focus.tags.includes(i)}
                                                        className="rounded-md aria-pressed:ring-2 aria-pressed:ring-primary"
                                                        onClick={() =>
                                                            setFocus({
                                                                ...focus,
                                                                tags: focus.tags.includes(i)
                                                                    ? focus.tags.filter(
                                                                          (t) => t !== i,
                                                                      )
                                                                    : [...focus.tags, i],
                                                            })
                                                        }
                                                    >
                                                        <Chip mark={m} />
                                                    </button>
                                                ))}
                                            </div>
                                        </fieldset>
                                        <Button disabled={!focus.title.trim()} type="submit">
                                            Create preview item
                                        </Button>
                                    </div>
                                </form>
                            )}
                        </SheetContent>
                    )}
                </Sheet>
            </div>
        </div>
    )
}
function story(start: string): StoryObj {
    return {
        render: function Render() {
            const [globals, updateGlobals] = useGlobals()
            const dark = globals.theme === "dark"
            return (
                <Preview
                    start={start}
                    dark={dark}
                    toggle={() => updateGlobals({ theme: dark ? "light" : "dark" })}
                />
            )
        },
    }
}
export const Workspace = story("Work items")
export const Plan = story("Design plan")

export const WorkItem = story("Responsive")
export const ItemSidebar = story("Overview")
export const ItemComments = story("Comments")
export const ItemActivity = story("Activity")
export const ItemSplit = story("Split")
