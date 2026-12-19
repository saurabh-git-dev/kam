import { Switch } from "@kam/ui"

// What an app may do. The server has the same list, and lets an app do nothing that is not ticked.
const rights = [
    ["items.read", "Read projects and work items", "Boards, items, comments and their files."],
    ["items.create", "Create work items", "In projects where you can add work."],
    [
        "items.change",
        "Change work items",
        "Status, people, labels, dates and text. Also archives them.",
    ],
    [
        "comments.write",
        "Comment on work items",
        "In your name. People who watch the item are notified.",
    ],
    ["wiki.read", "Read the wiki", "Pages that you can open."],
    ["wiki.write", "Write in the wiki", "Adds, changes and deletes pages and their files."],
    ["inbox.read", "Read your inbox and My work", "What you are notified about, and your tasks."],
    ["inbox.write", "Mark your inbox as read", ""],
    [
        "projects.manage",
        "Manage projects",
        "Adds projects, and changes their statuses, labels, cycles and modules.",
    ],
] as const

export const allRights: string[] = rights.map(([id]) => id)
export const readRights = ["items.read", "wiki.read", "inbox.read"]

const verbs: Record<string, string> = {
    "items.create": "creates",
    "items.change": "changes",
    "comments.write": "comments",
    "wiki.write": "writes in the wiki",
    "inbox.write": "marks your inbox",
    "projects.manage": "manages projects",
}

// A short text for a list, such as "Reads, creates and comments".
export function rightsText(chosen: string[]) {
    const all = chosen.some((one) => readRights.includes(one)) ? ["reads"] : []
    all.push(...chosen.flatMap((one) => verbs[one] ?? []))
    if (all.join() === "reads") return "Only reads"
    const text =
        all.length > 1 ? all.slice(0, -1).join(", ") + " and " + all.at(-1) : (all[0] ?? "")
    return text.charAt(0).toUpperCase() + text.slice(1)
}

export function RightsPicker({
    value,
    can,
    blocked = [],
    machine,
    disabled,
    wide,
    onChange,
}: {
    value: string[]
    can: string[]
    // What the role does not allow now. It can be ticked, and counts when the role changes.
    blocked?: string[]
    machine?: boolean
    disabled?: boolean
    // Two columns, where there is room.
    wide?: boolean
    onChange: (value: string[]) => void
}) {
    const own = (text: string) =>
        machine
            ? text.replace("your inbox", "its inbox").replace(" where you can", " where it can")
            : text
    return (
        <ul
            className={wide ? "grid gap-2 sm:grid-cols-2" : "divide-y rounded-lg border"}
            aria-label="What it may do"
        >
            {rights
                .filter(([id]) => can.includes(id))
                .map(([id, name, about]) => (
                    <li key={id} className={wide ? "rounded-lg border" : undefined}>
                        <label className="flex h-full cursor-pointer items-center justify-between gap-4 px-3 py-2 font-normal">
                            <span className="min-w-0">
                                {own(name)}
                                {blocked.includes(id) ? (
                                    <small className="block text-xs text-destructive">
                                        Your role does not allow this now.
                                    </small>
                                ) : (
                                    about && (
                                        <small className="block text-xs text-muted">
                                            {machine
                                                ? own(about)
                                                      .replace("In your name. ", "")
                                                      .replace("that you can", "that it can")
                                                : about}
                                        </small>
                                    )
                                )}
                            </span>
                            <Switch
                                checked={value.includes(id)}
                                disabled={disabled}
                                onCheckedChange={(on) =>
                                    onChange(
                                        can.filter((one) =>
                                            one === id ? on : value.includes(one),
                                        ),
                                    )
                                }
                            />
                        </label>
                    </li>
                ))}
        </ul>
    )
}
