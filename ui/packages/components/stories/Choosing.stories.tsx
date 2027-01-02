import { useState } from "react"
import type { Meta, StoryObj } from "@storybook/react-vite"
import {
    AtSign,
    Bold,
    Code,
    Hash,
    Heading,
    Italic,
    Link,
    List,
    ListChecks,
    ListOrdered,
    Paperclip,
    Quote,
    Strikethrough,
    Table,
} from "lucide-react"
import {
    Button,
    ContextMenu,
    EditorBar,
    Menu,
    Picker,
    Popover,
    PopoverContent,
    PopoverTrigger,
    Toaster,
    WorkflowIcon,
    toast,
    type EditorTool,
    type ListOption,
    type MenuEntry,
} from "../src"

export default { title: "Overlays/Choosing" } satisfies Meta

const states: ListOption[] = [
    { value: "backlog", label: "Backlog", group: "Not started", shortcut: "1" },
    { value: "todo", label: "Todo", group: "Not started", shortcut: "2" },
    { value: "progress", label: "In progress", group: "Started", shortcut: "3" },
    { value: "review", label: "In review", group: "Started", shortcut: "4" },
    { value: "done", label: "Done", group: "Finished", shortcut: "5" },
].map((state, n) => ({
    ...state,
    icon: <WorkflowIcon icon={["backlog", "circle", "progress", "review", "done"][n]} />,
}))

const labels: ListOption[] = [
    ["bug", "Bug", "Type"],
    ["design", "Design", "Type"],
    ["docs", "Docs", "Type"],
    ["perf", "Perf", "Type"],
    ["auth", "Auth", "Area"],
    ["api", "API", "Area"],
    ["mobile", "Mobile", "Area"],
    ["infra", "Infra", "Area"],
].map(([value, label, group]) => ({ value, label, group }))

export const Anchored: StoryObj = {
    render: () => (
        <Popover>
            <PopoverTrigger render={<Button variant="outline" />}>Details</PopoverTrigger>
            <PopoverContent align="start">
                Opens next to what opened it, and flips when there is no room.
            </PopoverContent>
        </Popover>
    ),
}

export const OneValue: StoryObj = {
    render: function OneValue() {
        const [value, setValue] = useState("progress")
        const chosen = states.find((state) => state.value === value)
        return (
            <Picker
                label="Status"
                options={states}
                value={value}
                onChange={setValue}
                footer="↑ ↓ to move, ↵ to choose"
                trigger={
                    <Button variant="outline">
                        {chosen?.icon}
                        {chosen?.label}
                    </Button>
                }
            />
        )
    },
}

export const SeveralValues: StoryObj = {
    render: function SeveralValues() {
        const [value, setValue] = useState(["bug", "api"])
        const toggle = (one: string) =>
            setValue((now) => (now.includes(one) ? now.filter((v) => v !== one) : [...now, one]))
        return (
            <Picker
                label="Labels"
                multiple
                options={labels}
                value={value}
                onChange={toggle}
                footer="Pick several, Esc when done"
                trigger={<Button variant="outline">{value.length} labels</Button>}
            />
        )
    },
}

const itemMenu = (log: (text: string) => void): MenuEntry[] => [
    {
        value: "state",
        label: "Status",
        shortcut: "S",
        items: states.map((state) => ({ ...state, onSelect: () => log(state.label) })),
    },
    {
        value: "labels",
        label: "Labels",
        shortcut: "L",
        multiple: true,
        items: labels.map((label) => ({ ...label, onSelect: () => log(label.label) })),
    },
    { value: "open", label: "Open", group: "More", shortcut: "↵", onSelect: () => log("Open") },
    { value: "link", label: "Copy link", group: "More", onSelect: () => log("Copy link") },
    {
        value: "archive",
        label: "Archive",
        group: "More",
        danger: true,
        onSelect: () => log("Archive"),
    },
]

export const MenuWithSubmenus: StoryObj = {
    render: function MenuWithSubmenus() {
        const [last, setLast] = useState("nothing yet")
        return (
            <div className="flex items-center gap-3">
                <Menu
                    label="Search every action"
                    items={itemMenu(setLast)}
                    footer="→ open · ← back · ↵ choose"
                    trigger={<Button variant="outline">Actions</Button>}
                />
                <span className="text-sm text-ink-faint">Chose: {last}</span>
            </div>
        )
    },
}

export const RightClick: StoryObj = {
    render: function RightClick() {
        const [last, setLast] = useState("nothing yet")
        return (
            <ContextMenu label="Search every action" items={itemMenu(setLast)}>
                <div className="grid h-40 w-80 place-items-center rounded-lg border border-dashed border-line-strong text-sm text-ink-faint">
                    Right-click here · chose: {last}
                </div>
            </ContextMenu>
        )
    },
}

export const ToastWithUndo: StoryObj = {
    render: () => (
        <Toaster>
            <div className="flex gap-2">
                <Button
                    variant="outline"
                    onClick={() =>
                        toast("Moved to Done", {
                            action: { label: "Undo", onAction: () => toast("Moved back") },
                        })
                    }
                >
                    Move
                </Button>
                <Button variant="outline" onClick={() => toast.success("Saved")}>
                    Save
                </Button>
                <Button variant="outline" onClick={() => toast.error("Could not save")}>
                    Fail
                </Button>
            </div>
        </Toaster>
    ),
}

const tools: EditorTool[] = [
    { id: "bold", label: "Bold", icon: <Bold />, group: "Text", shortcut: "⌘ B" },
    { id: "italic", label: "Italic", icon: <Italic />, group: "Text", shortcut: "⌘ I" },
    { id: "strike", label: "Strikethrough", icon: <Strikethrough />, group: "Text" },
    { id: "code", label: "Inline code", icon: <Code />, group: "Text", shortcut: "⌘ E" },
    { id: "h", label: "Heading", icon: <Heading />, group: "Blocks" },
    { id: "quote", label: "Quote", icon: <Quote />, group: "Blocks" },
    { id: "ul", label: "Bulleted list", icon: <List />, group: "Lists" },
    { id: "ol", label: "Numbered list", icon: <ListOrdered />, group: "Lists" },
    { id: "task", label: "Checklist", icon: <ListChecks />, group: "Lists" },
    { id: "link", label: "Link", icon: <Link />, group: "Insert" },
    { id: "mention", label: "Mention someone", icon: <AtSign />, group: "Insert" },
    { id: "ref", label: "Link an item", icon: <Hash />, group: "Insert" },
    { id: "file", label: "File or image", icon: <Paperclip />, group: "Insert" },
    { id: "table", label: "Table", icon: <Table />, group: "Insert" },
]

export const EditorToolbar: StoryObj = {
    render: function EditorToolbar() {
        const [last, setLast] = useState("nothing yet")
        const bar = (layout: "buttons" | "groups") => (
            <div className="w-140 rounded-lg border border-line bg-panel">
                <EditorBar
                    tools={tools}
                    layout={layout}
                    shown={["bold", "italic", "code", "ul", "task", "link", "mention"]}
                    pressed={["bold"]}
                    onRun={setLast}
                    end="/ for everything"
                />
                <p className="p-3 text-sm text-ink-faint">Ran: {last}</p>
            </div>
        )
        return (
            <div className="grid gap-4">
                {bar("buttons")}
                {bar("groups")}
            </div>
        )
    },
}
