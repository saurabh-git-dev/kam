import { useState, type ReactNode } from "react"
import {
    BookOpen,
    Check,
    CircleDashed,
    FileText,
    Layers,
    ListChecks,
    Plus,
    Search,
    X,
} from "lucide-react"
import type { Meta, StoryObj } from "@storybook/react-vite"
import { LabelChip, Button, Input, ViewTabs, StatusBadge } from "../src"

export default { title: "Lab/kam" } satisfies Meta

function Panel({ title, children }: { title: string; children: ReactNode }) {
    return (
        <section className="rounded-xl border bg-background p-5 shadow-xs">
            <h2 className="mb-4 text-base font-semibold tracking-tight">{title}</h2>
            {children}
        </section>
    )
}

function Collection({ pages = false }: { pages?: boolean }) {
    const [items, setItems] = useState(
        pages
            ? ["Getting started", "Release guide", "Project brief"]
            : ["Design navigation", "Write onboarding", "Audit components"],
    )
    const [query, setQuery] = useState("")
    const [draft, setDraft] = useState<string | null>(null)
    const filtered = items.filter((item) => item.toLowerCase().includes(query.trim().toLowerCase()))
    const Icon = pages ? FileText : CircleDashed
    const noun = pages ? "page" : "item"
    return (
        <>
            <div className="flex gap-3">
                <label className="relative min-w-0 flex-1">
                    <Search className="absolute top-2 left-3 size-4 text-muted-foreground" />
                    <Input
                        type="search"
                        aria-label={"Search " + noun + "s"}
                        className="pl-9"
                        placeholder={"Search " + noun + "s…"}
                        value={query}
                        onChange={(e) => setQuery(e.target.value)}
                    />
                </label>
                <Button onClick={() => setDraft("")} disabled={draft !== null}>
                    <Plus />
                    New {noun}
                </Button>
            </div>
            {draft !== null && (
                <form
                    className="mt-3 flex gap-2"
                    onSubmit={(e) => {
                        e.preventDefault()
                        if (!draft.trim()) return
                        setItems([draft.trim(), ...items])
                        setDraft(null)
                        setQuery("")
                    }}
                >
                    <Input
                        autoFocus
                        aria-label="Title"
                        placeholder="Title"
                        value={draft}
                        onChange={(e) => setDraft(e.target.value)}
                        onKeyDown={(e) => {
                            if (e.key === "Escape") setDraft(null)
                        }}
                    />
                    <Button type="submit" disabled={!draft.trim()}>
                        <Check />
                        Add
                    </Button>
                    <Button
                        type="button"
                        variant="outline"
                        size="icon"
                        aria-label="Cancel"
                        onClick={() => setDraft(null)}
                    >
                        <X />
                    </Button>
                </form>
            )}
            <ul className="mt-4 divide-y rounded-lg border text-sm">
                {filtered.map((item, i) => (
                    <li className="flex items-center gap-3 p-3" key={i}>
                        <Icon className="size-4 shrink-0 text-primary" />
                        <span className="flex-1 font-medium wrap-anywhere">{item}</span>
                        {pages ? (
                            <LabelChip label={{ name: "Handbook", color: "#0ea5e9" }} />
                        ) : (
                            <StatusBadge state={{ kind: "backlog", label: "Backlog" }} />
                        )}
                    </li>
                ))}
                {!filtered.length && (
                    <li className="p-5 text-center text-muted-foreground">
                        No matching {noun}s.{" "}
                        <Button variant="link" onClick={() => setQuery("")}>
                            Clear search
                        </Button>
                    </li>
                )}
            </ul>
        </>
    )
}

function Overview() {
    const [size, setSize] = useState<"sm" | "default">("default")
    return (
        <div className="space-y-5">
            <header className="flex items-center gap-4 py-3">
                <div className="rounded-xl bg-primary p-3 text-primary-foreground">
                    <Layers />
                </div>
                <div>
                    <h1 className="text-2xl font-bold tracking-tight">kam component lab</h1>
                    <p className="text-sm text-muted-foreground">
                        Shared controls for the wiki and workspace
                    </p>
                </div>
            </header>
            <Panel title="Workspace preview">
                <ViewTabs
                    label="Workspace"
                    views={[
                        {
                            id: "pages",
                            label: (
                                <>
                                    <BookOpen size={16} />
                                    Wiki pages
                                </>
                            ),
                            content: <Collection pages />,
                        },
                        {
                            id: "work",
                            label: (
                                <>
                                    <ListChecks size={16} />
                                    Work items
                                </>
                            ),
                            content: <Collection />,
                        },
                    ]}
                />
                <p className="mt-4 text-xs text-muted-foreground">
                    Use the arrow keys on a tab to switch views. Sample changes reset when you leave
                    this story.
                </p>
            </Panel>
            <div className="grid gap-5 md:grid-cols-2">
                <Panel title="Button sizes">
                    <div className="flex flex-wrap items-center gap-2">
                        <Button
                            size={size}
                            aria-pressed={size === "default"}
                            variant={size === "default" ? "default" : "outline"}
                            onClick={() => setSize("default")}
                        >
                            Default
                        </Button>
                        <Button
                            size={size}
                            aria-pressed={size === "sm"}
                            variant={size === "sm" ? "default" : "outline"}
                            onClick={() => setSize("sm")}
                        >
                            Compact
                        </Button>
                        <Button size={size} disabled>
                            Disabled
                        </Button>
                    </div>
                </Panel>
                <Panel title="Labels">
                    <div className="flex min-h-9 flex-wrap items-center gap-2">
                        <LabelChip label={{ name: "Frontend", color: "#3586f5" }} />
                        <LabelChip label={{ name: "Bug", color: "#f43f5e" }} />
                        <LabelChip label={{ name: "Design", color: "#a855f7" }} />
                        <LabelChip label={{ name: "Improvement", color: "#10b981" }} />
                    </div>
                </Panel>
            </div>
        </div>
    )
}

export const Playground: StoryObj = { render: () => <Overview /> }
