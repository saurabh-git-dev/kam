import { useEffect, useRef, useState, type ReactNode } from "react"
import type { Meta } from "@storybook/react-vite"
import { useGlobals } from "storybook/preview-api"
import {
    ArrowDownToLine,
    ArrowUpRight,
    ArrowUp,
    Box,
    CalendarDays,
    Check,
    ChevronDown,
    ChevronLeft,
    ChevronRight,
    CircleCheck,
    CircleDashed,
    CircleDot,
    Clock3,
    Code2,
    Copy,
    Columns2,
    PanelRight,
    Archive,
    Download,
    Eye,
    File,
    FileText,
    Flag,
    GitMerge,
    GitPullRequest,
    History,
    Image as Photo,
    Info,
    Layers,
    LayoutGrid,
    Link2,
    List,
    Maximize2,
    MessageSquare,
    Minus,
    Moon,
    Music,
    Network,
    Paperclip,
    Pencil,
    Play,
    Plus,
    RefreshCw,
    SlidersHorizontal,
    Sun,
    Tag,
    Trash2,
    UserRound,
    Video,
    X,
    Ban,
    ExternalLink,
    type LucideIcon,
} from "lucide-react"
import { SnoozeControl } from "../src/workflow"
import "./resources.css"
import { Pdf } from "../../../src/shared/files/PdfPage"

export default { title: "Lab/Work item", parameters: { layout: "fullscreen" } } satisfies Meta

const pages = [
    new URL("./attachments/page-1.jpg", import.meta.url).href,
    new URL("./attachments/page-2.jpg", import.meta.url).href,
]
const photo = new URL("./attachments/sunset.jpg", import.meta.url).href
const movie = new URL("./attachments/dawn.mp4", import.meta.url).href
const pdf = new URL("./attachments/brief.pdf", import.meta.url).href
type Asset = {
    name: string
    type: string
    src: string
    bytes: number
    by: string
    date: string
    extra?: string
    pages?: string[]
    modified?: string
    text?: string
}
const examples: Asset[] = [
    {
        name: "Creative brief.pdf",
        type: "application/pdf",
        src: pdf,
        bytes: 344379,
        by: "Maya Chen",
        date: "Jun 8, 2026 · 10:18 AM",
        extra: "2 pages",
        pages,
    },
    {
        name: "Summit sunset.jpg",
        type: "image/jpeg",
        src: photo,
        bytes: 279651,
        by: "Ari Patel",
        date: "Jun 9, 2026 · 1:24 PM",
        extra: "1200 × 780",
    },
    {
        name: "Morning loop.mp4",
        type: "video/mp4",
        src: movie,
        bytes: 498309,
        by: "Ari Patel",
        date: "Jun 9, 2026 · 1:28 PM",
        extra: "960 × 624 · 0:06",
    },
]
const bytes = (n: number) =>
    n < 1024
        ? n + " B"
        : n < 1048576
          ? Math.round(n / 1024) + " KB"
          : (n / 1048576).toFixed(1) + " MB"
const time = (n: number) => Math.floor(n / 60) + ":" + String(Math.floor(n % 60)).padStart(2, "0")
function kind(a: Asset) {
    if (a.type === "application/pdf") return "pdf"
    if (a.type.startsWith("image/")) return "image"
    if (a.type.startsWith("video/")) return "video"
    if (a.type.startsWith("audio/")) return "audio"
    return a.text != null ? "text" : "file"
}
const icons = {
    pdf: FileText,
    image: Photo,
    video: Video,
    audio: Music,
    text: FileText,
    file: File,
}
function Tool({
    name,
    icon: I,
    onClick,
    active = false,
    disabled = false,
}: {
    name: string
    icon: LucideIcon
    onClick: () => void
    active?: boolean
    disabled?: boolean
}) {
    return (
        <button
            type="button"
            className={"ra-tool" + (active ? " on" : "")}
            aria-label={name}
            title={name}
            disabled={disabled}
            onClick={onClick}
        >
            <I />
        </button>
    )
}
function Thumb({ a }: { a: Asset }) {
    const type = kind(a),
        Icon = icons[type]
    return (
        <span className={"ra-thumb " + type}>
            {a.pages ? (
                <img src={a.pages[0]} alt="" />
            ) : type === "image" ? (
                <img src={a.src} alt="" />
            ) : type === "video" ? (
                <>
                    <video muted preload="metadata" playsInline src={a.src + "#t=0.1"} />
                    <i>
                        <Play fill="currentColor" />
                    </i>
                </>
            ) : (
                <Icon />
            )}
            {a.pages && <b>PDF</b>}
            {type === "video" && a.extra && <b>{a.extra.split(" · ").pop()}</b>}
        </span>
    )
}
function Viewer({
    files,
    start,
    close,
    details,
}: {
    files: Asset[]
    start: number
    close: () => void
    details: boolean
}) {
    const dialog = useRef<HTMLDialogElement>(null)
    const [index, setIndex] = useState(start),
        [page, setPage] = useState(0),
        [zoom, setZoom] = useState(100)
    const [info, setInfo] = useState(details)
    const [pageCount, setPageCount] = useState(0)
    const a = files[index],
        type = kind(a),
        Icon = icons[type]
    const [failed, setFailed] = useState(false)
    function move(n: number) {
        setIndex((index + n + files.length) % files.length)
        setZoom(100)
        setPage(0)
        setPageCount(0)
        setInfo(false)
        setFailed(false)
    }
    useEffect(() => {
        const d = dialog.current!
        d.showModal()
        return () => d.close()
    }, [])
    return (
        <dialog
            ref={dialog}
            className="ra-view"
            aria-label="File preview"
            onCancel={close}
            onKeyDown={(e) => {
                if (e.target instanceof HTMLMediaElement) return
                if (e.key === "ArrowLeft") move(-1)
                if (e.key === "ArrowRight") move(1)
            }}
        >
            <header>
                <Icon />
                <strong>{a.name}</strong>
                <small>
                    {index + 1} / {files.length}
                </small>
                <span className="ra-grow" />
                <Tool
                    icon={Info}
                    name="File details"
                    active={info}
                    onClick={() => setInfo(!info)}
                />
                <a
                    href={a.src}
                    download={a.name}
                    aria-label="Download"
                    title="Download"
                    className="ra-tool"
                >
                    <Download />
                </a>
                <Tool name="Close preview" icon={X} onClick={close} />
            </header>
            <div className="ra-view-body">
                <div className="ra-stage">
                    <div className="ra-media" key={a.src}>
                        {failed || type === "file" ? (
                            <div className="ra-fallback">
                                <Icon />
                                <b>Preview unavailable</b>
                                <a href={a.src} download={a.name}>
                                    Download {a.name}
                                </a>
                            </div>
                        ) : type === "image" ? (
                            <img
                                style={{
                                    height: zoom + "%",
                                    maxWidth: zoom <= 100 ? "100%" : "none",
                                }}
                                src={a.src}
                                alt={a.name}
                                onError={() => setFailed(true)}
                            />
                        ) : type === "pdf" ? (
                            <Pdf
                                src={a.src}
                                page={page + 1}
                                zoom={zoom}
                                onCount={setPageCount}
                                onError={() => setFailed(true)}
                            />
                        ) : type === "video" ? (
                            // oxlint-disable-next-line jsx-a11y/media-has-caption -- attached files come without captions
                            <video
                                controls
                                playsInline
                                src={a.src}
                                onError={() => setFailed(true)}
                            />
                        ) : type === "audio" ? (
                            // oxlint-disable-next-line jsx-a11y/media-has-caption -- attached files come without captions
                            <audio controls src={a.src} onError={() => setFailed(true)} />
                        ) : (
                            <pre>{a.text}</pre>
                        )}
                    </div>
                    <footer>
                        <Tool
                            name="Previous file"
                            icon={ChevronLeft}
                            onClick={() => move(-1)}
                            disabled={files.length < 2}
                        />
                        {pageCount > 0 && (
                            <>
                                <Tool
                                    name="Previous page"
                                    icon={ChevronLeft}
                                    disabled={!page}
                                    onClick={() => setPage(page - 1)}
                                />
                                Page {page + 1} / {pageCount}
                                <Tool
                                    name="Next page"
                                    icon={ChevronRight}
                                    disabled={page === pageCount - 1}
                                    onClick={() => setPage(page + 1)}
                                />
                            </>
                        )}
                        {(type === "pdf" || type === "image") && (
                            <>
                                <Tool
                                    name="Zoom out"
                                    icon={Minus}
                                    disabled={zoom <= 50}
                                    onClick={() => setZoom(zoom - 25)}
                                />
                                {zoom}%
                                <Tool
                                    name="Zoom in"
                                    icon={Plus}
                                    disabled={zoom >= 300}
                                    onClick={() => setZoom(zoom + 25)}
                                />
                                <Tool name="Fit" icon={Maximize2} onClick={() => setZoom(100)} />
                            </>
                        )}
                        <Tool
                            name="Next file"
                            icon={ChevronRight}
                            onClick={() => move(1)}
                            disabled={files.length < 2}
                        />
                    </footer>
                </div>
                {info && (
                    <aside>
                        <h3>
                            File details{" "}
                            <Tool name="Hide details" icon={X} onClick={() => setInfo(false)} />
                        </h3>
                        {[
                            ["Name", a.name],
                            ["Format", a.type || "Unknown"],
                            ["Size", bytes(a.bytes) + " (" + a.bytes.toLocaleString() + " bytes)"],
                            ["Media", a.extra],
                            ["Added by", a.by],
                            ["Added", a.date],
                            ["Last modified", a.modified],
                        ].map(
                            ([label, value]) =>
                                value && (
                                    <div key={label}>
                                        <small>{label}</small>
                                        <p>{value}</p>
                                    </div>
                                ),
                        )}
                        <a href={a.src} download={a.name}>
                            <ArrowDownToLine />
                            Download file
                        </a>
                    </aside>
                )}
            </div>
        </dialog>
    )
}
function Attachments() {
    const [files, setFiles] = useState(examples),
        [list, setList] = useState(false),
        [drag, setDrag] = useState(false)
    const [viewer, setViewer] = useState<{ start: number; details: boolean } | null>(null)
    const input = useRef<HTMLInputElement>(null)
    const urls = useRef(new Set<string>())
    useEffect(
        () => () => {
            urls.current.forEach((url) => URL.revokeObjectURL(url))
        },
        [],
    )
    function add(incoming: FileList) {
        const added = Array.from(incoming).map((f) => {
            const src = URL.createObjectURL(f)
            urls.current.add(src)
            const asset: Asset = {
                src,
                name: f.name,
                type: f.type,
                bytes: f.size,
                by: "You",
                date: new Date().toLocaleString(),
                modified: new Date(f.lastModified).toLocaleString(),
            }
            const update = (data: Partial<Asset>) =>
                setFiles((old) => old.map((row) => (row.src === src ? { ...row, ...data } : row)))
            if (kind(asset) === "image") {
                const img = new Image()
                img.addEventListener("load", () =>
                    update({ extra: img.naturalWidth + " × " + img.naturalHeight }),
                )
                img.src = src
            } else if (kind(asset) === "video" || kind(asset) === "audio") {
                const media = document.createElement("video")
                media.preload = "metadata"
                media.addEventListener("loadedmetadata", () =>
                    update({
                        extra:
                            (media.videoWidth
                                ? media.videoWidth + " × " + media.videoHeight + " · "
                                : "") + time(media.duration),
                    }),
                )
                media.src = src
            } else if (f.type.startsWith("text/") || /\.(txt|md|csv|json|log)$/i.test(f.name)) {
                f.slice(0, 200000)
                    .text()
                    .then((text) =>
                        update({ text: text + (f.size > 200000 ? "\n… Preview truncated" : "") }),
                    )
            }
            return asset
        })
        setFiles((old) => [...added, ...old])
    }
    return (
        <section
            className={"ra-files" + (drag ? " dragging" : "")}
            onDragOver={(e) => {
                e.preventDefault()
                setDrag(true)
            }}
            onDragLeave={() => setDrag(false)}
            onDrop={(e) => {
                e.preventDefault()
                setDrag(false)
                add(e.dataTransfer.files)
            }}
        >
            <h3>
                <Paperclip />
                Files <small>{files.length}</small>
                <span className="ra-grow" />
                <Tool
                    name="Grid view"
                    active={!list}
                    icon={LayoutGrid}
                    onClick={() => setList(false)}
                />
                <Tool name="List view" active={list} icon={List} onClick={() => setList(true)} />
                <button className="ra-attach" onClick={() => input.current?.click()}>
                    <Plus />
                    Attach
                </button>
                <input
                    ref={input}
                    hidden
                    multiple
                    type="file"
                    onChange={(e) => {
                        if (e.target.files) add(e.target.files)
                        e.target.value = ""
                    }}
                />
            </h3>
            <div className={list ? "ra-list" : "ra-grid"}>
                {files.map((a, i) => {
                    const Icon = icons[kind(a)]
                    return (
                        <div key={a.src} className="ra-file">
                            <button
                                title={a.name}
                                onClick={() => setViewer({ start: i, details: false })}
                            >
                                <Thumb a={a} />
                                <span className="ra-file-caption">
                                    <strong>
                                        <Icon className={kind(a)} />
                                        <span>{a.name}</span>
                                    </strong>
                                    <small>
                                        {bytes(a.bytes)}
                                        {a.extra && " · " + a.extra}
                                    </small>
                                </span>
                            </button>
                            <div className="ra-tools">
                                <Tool
                                    name={"Details for " + a.name}
                                    icon={Info}
                                    onClick={() => setViewer({ start: i, details: true })}
                                />
                                {a.by === "You" && (
                                    <Tool
                                        name={"Remove " + a.name}
                                        icon={Trash2}
                                        onClick={() => {
                                            setFiles(files.filter((f) => f !== a))
                                            URL.revokeObjectURL(a.src)
                                            urls.current.delete(a.src)
                                        }}
                                    />
                                )}
                            </div>
                        </div>
                    )
                })}
            </div>
            {viewer && <Viewer files={files} {...viewer} close={() => setViewer(null)} />}
        </section>
    )
}
const links = [
    {
        id: "TR-12",
        name: "Summer trail collection",
        icon: CircleDot,
        label: "Parent",
        color: "#d68b14",
    },
    {
        id: "TR-46",
        name: "Export mobile crops",
        icon: CircleCheck,
        label: "Sub-item",
        color: "#16a675",
    },
    {
        id: "TR-47",
        name: "Verify video playback",
        icon: CircleDashed,
        label: "Sub-item",
        color: "#8c90a4",
    },
    { id: "TR-39", name: "Approve route copy", icon: Ban, label: "Blocked by", color: "#e06056" },
    {
        id: "#218",
        name: "Responsive hero layout",
        icon: GitPullRequest,
        label: "Open",
        color: "#13a475",
    },
    {
        id: "#204",
        name: "Add reduced motion support",
        icon: GitMerge,
        label: "Merged",
        color: "#a169e4",
    },
]
const tabs = [
    ["Comments", MessageSquare],
    ["Activity", History],
    ["Relations", Network],
    ["Development", Code2],
] as const
type Tab = (typeof tabs)[number][0]
function Face({ name }: { name: string }) {
    return (
        <span
            className="ra-face"
            title={name}
            style={{
                background:
                    name === "Maya Chen" ? "#6d59b9" : name === "Ari Patel" ? "#17796e" : "#426ab8",
            }}
        >
            {name
                .split(" ")
                .map((x) => x[0])
                .join("")}
        </span>
    )
}
function Field({
    icon: I,
    name,
    children,
}: {
    icon: LucideIcon
    name: string
    children: ReactNode
}) {
    return (
        <div className="ra-field" title={name}>
            <span>
                <I />
                <span>{name}</span>
            </span>
            <strong>{children}</strong>
        </div>
    )
}
function Resources({ theme, toggle }: { theme: string; toggle: () => void }) {
    const [watching, watch] = useState(true)
    const [sidebar, setSidebar] = useState(false)
    const [closed, setClosed] = useState(false)
    const [archived, archive] = useState(false)
    const [copyStatus, report] = useState("")
    async function copyLink() {
        try {
            await navigator.clipboard.writeText(location.href)
            report("Preview link copied")
        } catch {
            report("Copy the URL from your address bar")
        }
        setTimeout(() => report(""), 2200)
    }
    const [until, snooze] = useState<string | null>(null)
    const [compact, setCompact] = useState(true),
        [tab, setTab] = useState<Tab>("Comments"),
        [focus, setFocus] = useState(-1)
    const [mobile, setMobile] = useState(false)
    const [show, setShow] = useState<string[]>([])
    const [extraLinks, setExtraLinks] = useState([
        { name: "Accessibility checklist", url: "https://www.w3.org/WAI/WCAG22/quickref/" },
    ])
    const [adding, setAdding] = useState(false)
    const [comment, setComment] = useState("")
    const [messages, setMessages] = useState([
        {
            by: "Maya Chen",
            at: "10:18 AM",
            body: "I added the creative brief. Page two has the crop guidelines for small screens.",
        },
        {
            by: "Ari Patel",
            at: "1:28 PM",
            body: "The sunset still and morning loop are ready. I kept the sun on the right so the headline has room.",
        },
        {
            by: "Maya Chen",
            at: "1:42 PM",
            body: "Let’s use the still for reduced motion. Can we check the loop on mobile before review?",
        },
    ])
    const feed = useRef<HTMLDivElement>(null)
    function open(name: Tab, index = -1) {
        setFocus(index)
        setTab(name)
        setMobile(true)
    }
    const [desc, setDesc] = useState(
        "Update the trail guide with the new summer artwork. Use the sunset image as the poster and play the morning loop on larger screens.",
    )
    const [editing, setEditing] = useState(false)
    const [before, setBefore] = useState(false)
    function row(i: number) {
        const { id, icon: I, label, color, name } = links[i]
        return (
            <button
                key={id}
                className={"ra-connection" + (focus === i ? " selected" : "")}
                onClick={() => open(i < 4 ? "Relations" : "Development", i)}
            >
                <I style={{ color }} />
                <small>{label}</small>
                <span>{id}</span>
                <strong>{name}</strong>
                <ChevronRight />
            </button>
        )
    }
    const description = (
        <section className="ra-desc">
            <h3>
                Description <span className="ra-grow" />
                <Tool
                    icon={editing ? Check : Pencil}
                    name={editing ? "Save description" : "Edit description"}
                    onClick={() => setEditing(!editing)}
                />
            </h3>
            {editing ? (
                <textarea
                    aria-label="Description"
                    autoFocus
                    rows={3}
                    value={desc}
                    onChange={(e) => setDesc(e.target.value)}
                />
            ) : (
                <p>{desc || "Add a description…"}</p>
            )}
        </section>
    )
    return (
        <div
            className={
                "ra-root" +
                (sidebar ? " sidebar" : "") +
                (closed ? " closed" : "") +
                (compact ? " compact" : "") +
                (mobile ? " conversation" : "")
            }
        >
            {closed && (
                <button className="ra-open" onClick={() => setClosed(false)}>
                    <Layers />
                    Open TR-42
                </button>
            )}
            <header className="ra-bar">
                <span className="ra-brand">
                    <Layers /> TR-42
                </span>
                <h2 title="Refresh the trail guide landing page">
                    Refresh the trail guide landing page
                </h2>
                {copyStatus && (
                    <span className="ra-toast" role="status">
                        {copyStatus}
                    </span>
                )}
                <div className="ra-actions">
                    <Tool
                        name={watching ? "Stop watching" : "Watch"}
                        active={watching}
                        icon={Eye}
                        onClick={() => watch(!watching)}
                    />
                    <Tool
                        name={archived ? "Restore preview" : "Archive preview"}
                        active={archived}
                        icon={Archive}
                        onClick={() => archive(!archived)}
                    />
                    <Tool name="Copy preview link" icon={Copy} onClick={copyLink} />
                </div>
                <SnoozeControl until={until} pending={false} change={snooze} />
                <div className="ra-layout">
                    <Tool
                        name={sidebar ? "Split view" : "Sidebar"}
                        icon={sidebar ? Columns2 : PanelRight}
                        onClick={() => {
                            setSidebar(!sidebar)
                            setMobile(false)
                        }}
                    />
                </div>
                <Tool name="Switch theme" icon={theme === "dark" ? Sun : Moon} onClick={toggle} />
                {/* oxlint-disable-next-line jsx-a11y/no-noninteractive-element-interactions -- Escape from a control inside closes the settings */}
                <details
                    className="ra-settings"
                    onKeyDown={(e) => {
                        if (e.key === "Escape") e.currentTarget.open = false
                    }}
                    onBlur={(e) => {
                        if (!e.currentTarget.contains(e.relatedTarget)) e.currentTarget.open = false
                    }}
                >
                    <summary aria-label="Display" title="Display">
                        <SlidersHorizontal />
                    </summary>
                    <div>
                        <strong>Properties</strong>
                        <div className="ra-toggle">
                            {["Compact", "Expanded"].map((name, i) => (
                                <button
                                    key={name}
                                    aria-pressed={compact === (i === 0)}
                                    onClick={() => setCompact(i === 0)}
                                >
                                    {name}
                                </button>
                            ))}
                        </div>
                        <strong>Files and links</strong>
                        <div className="ra-toggle">
                            {["Below description", "Above"].map((name, i) => (
                                <button
                                    key={name}
                                    aria-pressed={before === (i === 1)}
                                    onClick={() => setBefore(i === 1)}
                                >
                                    {name}
                                </button>
                            ))}
                        </div>
                    </div>
                </details>
                <Tool name="Close item" icon={X} onClick={() => setClosed(true)} />
            </header>
            <div className="ra-mobile">
                <button className={!mobile ? "on" : ""} onClick={() => setMobile(false)}>
                    Overview
                </button>
                <button className={mobile ? "on" : ""} onClick={() => setMobile(true)}>
                    {tab}
                </button>
                <button onClick={() => setBefore(!before)}>Move files</button>
            </div>
            <div className="ra-columns">
                <div className="ra-left">
                    <div className="ra-props">
                        <Field name="Status" icon={CircleDot}>
                            <span className="ra-chip amber">
                                <CircleDot />
                                {archived ? "Archived" : "In Progress"}
                            </span>
                        </Field>
                        <Field name="Priority" icon={Flag}>
                            <Flag color="#ef973b" fill="#ef973b" />
                            High
                        </Field>
                        <Field name="Assignees" icon={UserRound}>
                            <span className="ra-stack">
                                <Face name="Maya Chen" />
                                <Face name="Ari Patel" />
                            </span>
                        </Field>
                        <Field name="Labels" icon={Tag}>
                            <span className="ra-chip purple">
                                <Eye />
                                Review
                            </span>
                            <span className="ra-chip blue">Design</span>
                        </Field>
                        {compact ? (
                            <Field name="Start and due dates" icon={CalendarDays}>
                                Jun 8 → 18
                            </Field>
                        ) : (
                            <>
                                <Field name="Start date" icon={CalendarDays}>
                                    Jun 8
                                </Field>
                                <Field name="Due date" icon={CalendarDays}>
                                    Jun 18
                                </Field>
                            </>
                        )}
                        <Field name="Cycle" icon={RefreshCw}>
                            Sprint 12
                        </Field>
                        <Field name="Module" icon={Box}>
                            Discovery
                        </Field>
                    </div>
                    <div className="ra-groups">
                        {(["Relations", "Development"] as const).map((name) => {
                            const dev = name === "Development",
                                expanded = !compact || show.includes(name)
                            const Icon = dev ? Code2 : Network
                            return (
                                <div key={name}>
                                    <div className="ra-summary">
                                        <button
                                            aria-expanded={expanded}
                                            onClick={() => {
                                                if (!compact) {
                                                    open(name)
                                                    return
                                                }
                                                setShow(
                                                    expanded
                                                        ? show.filter((x) => x !== name)
                                                        : [...show, name],
                                                )
                                            }}
                                        >
                                            <Icon />
                                            {name}
                                            {compact &&
                                                (expanded ? <ChevronDown /> : <ChevronRight />)}
                                        </button>
                                        <div className="ra-summary-links" hidden={expanded}>
                                            {(dev ? [4, 5] : [0, 1, 2, 3]).map((i) => {
                                                const link = links[i],
                                                    Mark = link.icon
                                                return (
                                                    <button
                                                        key={link.id}
                                                        title={link.label + " · " + link.name}
                                                        onClick={() => open(name, i)}
                                                    >
                                                        <Mark style={{ color: link.color }} />
                                                        {link.id}
                                                    </button>
                                                )
                                            })}
                                        </div>
                                        <Tool
                                            name={"Open " + name}
                                            icon={ArrowUpRight}
                                            onClick={() => open(name)}
                                        />
                                    </div>
                                    {expanded && (dev ? [4, 5] : [0, 1, 2, 3]).map(row)}
                                </div>
                            )
                        })}
                    </div>
                    {!before && description}
                    <Attachments />
                    <section className="ra-links">
                        <h3>
                            <Link2 />
                            Links <small>{extraLinks.length}</small>
                            <span className="ra-grow" />
                            <Tool name="Add link" icon={Plus} onClick={() => setAdding(!adding)} />
                        </h3>
                        {adding && (
                            <form
                                onSubmit={(e) => {
                                    e.preventDefault()
                                    const data = new FormData(e.currentTarget)
                                    const url = String(data.get("url"))
                                    if (!/^https?:\/\//i.test(url)) return
                                    setExtraLinks([
                                        ...extraLinks,
                                        {
                                            name:
                                                String(data.get("title")) || new URL(url).hostname,
                                            url,
                                        },
                                    ])
                                    setAdding(false)
                                }}
                            >
                                <input
                                    name="title"
                                    placeholder="Link title"
                                    aria-label="Link title"
                                />
                                <input
                                    required
                                    name="url"
                                    type="url"
                                    pattern="https?://.+"
                                    aria-label="Link URL"
                                    placeholder="https://…"
                                />
                                <button>Add</button>
                            </form>
                        )}
                        {extraLinks.map((link, i) => (
                            <div key={i}>
                                <a href={link.url} target="_blank" rel="noreferrer">
                                    <Link2 />
                                    {link.name}
                                    <small>{new URL(link.url).hostname}</small>
                                    <ExternalLink />
                                </a>
                                <Tool
                                    icon={X}
                                    name="Remove link"
                                    onClick={() =>
                                        setExtraLinks(extraLinks.filter((_, j) => j !== i))
                                    }
                                />
                            </div>
                        ))}
                    </section>
                    {before && description}
                    <p className="ra-note">
                        Storybook preview · Files and edits stay in this tab until you reload.
                    </p>
                </div>
                <div className="ra-right">
                    <nav>
                        {tabs.map(([name, I]) => (
                            <button
                                key={name}
                                aria-pressed={tab === name}
                                onClick={() => open(name)}
                            >
                                <I />
                                {name}
                                {name === "Comments" && <small>{messages.length}</small>}
                            </button>
                        ))}
                    </nav>
                    <div className="ra-feed" ref={feed} key={tab}>
                        {tab === "Comments" ? (
                            messages.map((m, i) => (
                                <article key={i}>
                                    <Face name={m.by} />
                                    <div>
                                        <b>{m.by}</b> <small>{m.at}</small>
                                        <p>{m.body}</p>
                                    </div>
                                </article>
                            ))
                        ) : tab === "Activity" ? (
                            [
                                "Created the work item",
                                "Attached Creative brief.pdf",
                                "Opened pull request #218",
                                "Added two media files",
                                "Changed status to In Progress",
                            ].map((x) => (
                                <p key={x}>
                                    <Clock3 />
                                    {x}
                                </p>
                            ))
                        ) : (
                            <>
                                <h3>
                                    {tab} <small>{tab === "Relations" ? 4 : 2}</small>
                                </h3>
                                {(tab === "Relations" ? [0, 1, 2, 3] : [4, 5]).map(row)}
                                {focus >= 0 && (
                                    <section>
                                        <h3>{links[focus].name}</h3>
                                        <p>
                                            {links[focus].label} · {links[focus].id}
                                        </p>
                                        <p>
                                            {focus < 4
                                                ? "Trail guide · Sprint 12"
                                                : "web / trail-guide · Ari Patel"}
                                        </p>
                                    </section>
                                )}
                            </>
                        )}
                    </div>
                    {tab === "Comments" && (
                        <form
                            className="ra-compose"
                            onSubmit={(e) => {
                                e.preventDefault()
                                if (!comment.trim()) return
                                setMessages([
                                    ...messages,
                                    { by: "You", at: "Just now", body: comment },
                                ])
                                setComment("")
                                requestAnimationFrame(() => {
                                    if (feed.current)
                                        feed.current.scrollTop = feed.current.scrollHeight
                                })
                            }}
                        >
                            <textarea
                                placeholder="Write a comment…"
                                aria-label="Comment"
                                value={comment}
                                onChange={(e) => setComment(e.target.value)}
                                onKeyDown={(e) => {
                                    if ((e.metaKey || e.ctrlKey) && e.key === "Enter")
                                        e.currentTarget.form?.requestSubmit()
                                }}
                            />
                            <div>
                                <small>Preview only · Ctrl + Enter</small>
                                <button disabled={!comment.trim()}>
                                    <ArrowUp />
                                    Comment
                                </button>
                            </div>
                        </form>
                    )}
                </div>
            </div>
        </div>
    )
}
export const FilesAndLinks = {
    render: function Preview() {
        const [{ theme }, setGlobal] = useGlobals()
        return (
            <Resources
                theme={theme}
                toggle={() => setGlobal({ theme: theme === "dark" ? "light" : "dark" })}
            />
        )
    },
}
