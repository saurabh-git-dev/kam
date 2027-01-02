// Every shortcut of the web app, declared once. Pages bind what runs with useShortcuts; the "?" sheet, tooltips and
// the Keyboard settings read this list.

/** Where a shortcut works. Two shortcuts clash when they share keys in the same scope, or one of them is "anywhere". */
export type ShortcutScope = "anywhere" | "list" | "item" | "editor"

export type Shortcut = {
    id: string
    /** The keys out of the box, as in keys.ts: "mod+k", "g i". */
    keys: string
    label: string
    group: string
    scope: ShortcutScope
    /** It works while typing in a field too. Only for keys that type nothing, such as Ctrl+K. */
    inFields?: true
}

export const shortcuts = [
    {
        id: "command-menu",
        keys: "mod+k",
        label: "Open the command menu",
        group: "General",
        scope: "anywhere",
        inFields: true,
    },
    {
        id: "shortcuts",
        keys: "?",
        label: "Show keyboard shortcuts",
        group: "General",
        scope: "anywhere",
    },
    {
        id: "toggle-sidebar",
        keys: "[",
        label: "Show or hide the sidebar",
        group: "General",
        scope: "anywhere",
    },
    { id: "go-inbox", keys: "g i", label: "Go to the inbox", group: "Go to", scope: "anywhere" },
    { id: "go-my-work", keys: "g m", label: "Go to my work", group: "Go to", scope: "anywhere" },
    { id: "go-search", keys: "g s", label: "Go to search", group: "Go to", scope: "anywhere" },
    { id: "board-search", keys: "/", label: "Search the board", group: "Board", scope: "list" },
    { id: "board-create", keys: "c", label: "Create an item", group: "Board", scope: "list" },
    {
        id: "board-layout-board",
        keys: "1",
        label: "Board layout",
        group: "Board",
        scope: "list",
    },
    { id: "board-layout-list", keys: "2", label: "List layout", group: "Board", scope: "list" },
    {
        id: "board-layout-table",
        keys: "3",
        label: "Table layout",
        group: "Board",
        scope: "list",
    },
    {
        id: "board-layout-timeline",
        keys: "4",
        label: "Timeline layout",
        group: "Board",
        scope: "list",
    },
    {
        id: "board-layout-calendar",
        keys: "5",
        label: "Calendar layout",
        group: "Board",
        scope: "list",
    },
    {
        id: "board-select-all",
        keys: "mod+a",
        label: "Select every item",
        group: "Board",
        scope: "list",
    },
    {
        id: "board-select-none",
        keys: "escape",
        label: "Clear the selection",
        group: "Board",
        scope: "list",
    },
    {
        id: "board-item-menu",
        keys: ".",
        label: "Open the menu of the focused item",
        group: "Board",
        scope: "list",
    },
    { id: "item-state", keys: "s", label: "Change the status", group: "Item", scope: "item" },
    { id: "item-priority", keys: "p", label: "Change the priority", group: "Item", scope: "item" },
    {
        id: "item-assignee",
        keys: "a",
        label: "Change who it is assigned to",
        group: "Item",
        scope: "item",
    },
    { id: "item-label", keys: "l", label: "Change the labels", group: "Item", scope: "item" },
    { id: "item-due-date", keys: "d", label: "Change the due date", group: "Item", scope: "item" },
    { id: "editor-bold", keys: "mod+b", label: "Bold", group: "Editor", scope: "editor" },
    { id: "editor-italic", keys: "mod+i", label: "Italic", group: "Editor", scope: "editor" },
    { id: "editor-code", keys: "mod+e", label: "Inline code", group: "Editor", scope: "editor" },
    {
        id: "editor-expand",
        keys: "mod+shift+e",
        label: "Make a comment box large, or small again",
        group: "Editor",
        scope: "editor",
    },
] as const satisfies readonly Shortcut[]

export type ShortcutId = (typeof shortcuts)[number]["id"]

export const shortcutById = (id: string): Shortcut | undefined =>
    (shortcuts as readonly Shortcut[]).find((one) => one.id === id)

export const shortcutGroups = () => [...new Set(shortcuts.map((one) => one.group))]
