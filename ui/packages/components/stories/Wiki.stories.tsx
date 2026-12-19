import { useState } from "react"
import type { Meta, StoryObj } from "@storybook/react-vite"
import {
    PageTree,
    Checklist,
    Badge,
    Button,
    SearchField,
    Command,
    CommandInput,
    CommandList,
    CommandEmpty,
    CommandItem,
    ViewTabs,
    Textarea,
    Toaster,
    toast,
} from "../src"

export default { title: "Lab/Wiki" } satisfies Meta
const children = [
    { id: "guide", title: "Release guide" },
    { id: "brief", title: "Project brief" },
]
const pages = [
    { id: "home", title: "Handbook", children },
    { id: "decisions", title: "Decision index" },
]
const all = [...pages, ...children]

function Wiki() {
    const [id, select] = useState("guide")
    const [query, search] = useState("")
    const [notes, edit] = useState<Record<string, string>>({
        guide: "Review the changelog before each release.",
        brief: "Bring workspace documentation together.",
        home: "Welcome to the workspace.",
        decisions: "Links to approved records live here.",
    })
    const [entries, update] = useState([
        { id: "1", label: "Review open work", done: true },
        { id: "2", label: "Update the release notes", done: false },
    ])
    const results = all
        .filter((p) => p.title.toLowerCase().includes(query.trim().toLowerCase()))
        .map((p) => ({ id: p.id, title: p.title }))
    return (
        <div className="grid min-h-96 overflow-hidden rounded-xl border bg-background md:grid-cols-[230px_1fr]">
            <aside className="space-y-3 border-b bg-sidebar p-4 md:border-r md:border-b-0">
                <SearchField label="Search pages" value={query} onChange={search} />
                <PageTree pages={query ? results : pages} current={id} onSelect={select} />
                {!results.length && <p className="text-sm text-muted-foreground">No matches</p>}
            </aside>
            <article className="min-w-0 space-y-5 p-6">
                <Badge variant="secondary">Workspace wiki</Badge>
                <h1 className="text-2xl font-bold tracking-tight">
                    {all.find((p) => p.id === id)?.title}
                </h1>
                <ViewTabs
                    label="Page mode"
                    views={[
                        {
                            id: "read",
                            label: "Read",
                            content: (
                                <p className="text-sm wrap-anywhere whitespace-pre-wrap">
                                    {notes[id]}
                                </p>
                            ),
                        },
                        {
                            id: "edit",
                            label: "Edit",
                            content: (
                                <Textarea
                                    aria-label="Page notes"
                                    value={notes[id]}
                                    onChange={(e) => edit({ ...notes, [id]: e.target.value })}
                                />
                            ),
                        },
                    ]}
                />
                {id === "guide" && (
                    <Checklist
                        entries={entries}
                        onChange={(key, done) =>
                            update(entries.map((e) => (e.id === key ? { ...e, done } : e)))
                        }
                    />
                )}
            </article>
        </div>
    )
}

function Jump() {
    const [current, setCurrent] = useState("")
    return (
        <div className="max-w-lg space-y-3">
            <Command className="border">
                <CommandInput placeholder="Jump to a page…" />
                <CommandList>
                    <CommandEmpty>No pages found</CommandEmpty>
                    {all.map((p) => (
                        <CommandItem
                            key={p.id}
                            value={p.title}
                            onSelect={() => setCurrent(p.title)}
                        >
                            {p.title}
                        </CommandItem>
                    ))}
                </CommandList>
            </Command>
            {current && (
                <p className="text-sm" role="status">
                    Selected {current}
                </p>
            )}
        </div>
    )
}
export const PageBrowser: StoryObj = { render: () => <Wiki /> }
export const CommandMenu: StoryObj = { render: () => <Jump /> }
export const Notification: StoryObj = {
    render: () => (
        <Toaster>
            <Button onClick={() => toast.success("Draft saved")}>Preview save notification</Button>
        </Toaster>
    ),
}
