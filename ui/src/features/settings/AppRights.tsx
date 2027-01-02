import { Switch } from "@kam/ui"
import { kamPermissions, projectPermissions } from "./components/Roles/permissions"

// What an app may do is named with the permissions of roles, with the same words as the roles. The server
// offers only those its person has, of the few that an app may ever be given.
const rights = [...projectPermissions, ...kamPermissions]

export const readRights = ["project.read", "wiki.read", "reminders.read", "memories.read"]

const verbs: Record<string, string> = {
    "items.write": "works on items",
    "comments.write": "comments",
    "wiki.write": "writes in the wiki",
    "mcp.use": "uses MCP",
    "reminders.write": "sets reminders",
    "memories.write": "changes Pilot's memories",
}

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
    disabled,
    wide,
    onChange,
}: {
    value: string[]
    can: string[]
    disabled?: boolean
    wide?: boolean
    onChange: (value: string[]) => void
}) {
    return (
        <ul
            className={wide ? "grid gap-2 sm:grid-cols-2" : "divide-y rounded-lg border"}
            aria-label="What it may do"
        >
            {rights
                .filter(({ id }) => can.includes(id))
                .map(({ id, name, about }) => (
                    <li key={id} className={wide ? "rounded-lg border" : undefined}>
                        <label className="flex h-full cursor-pointer items-center justify-between gap-4 px-3 py-2 font-normal">
                            <span className="min-w-0">
                                {name}
                                <small className="block text-xs text-ink-faint">{about}</small>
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
