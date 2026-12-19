import { useState } from "react"
import type { Meta, StoryObj } from "@storybook/react-vite"
import { SnoozeControl, WorkflowIcon, Button } from "../src"

export default { title: "Lab/Workflow" } satisfies Meta
const groups = [
    ["Backlog", ["Backlog", "backlog", "#64748b"]],
    ["Unstarted", ["Todo", "circle", "#2563eb"]],
    ["Started", ["In Progress", "progress", "#d97706"]],
    ["Completed", ["Done", "done", "#16a34a"]],
    ["Cancelled", ["Cancelled", "cancel", "#dc2626"]],
] as const
const labels = [
    ["Triage", "inbox", "#9333ea"],
    ["Blocked", "ban", "#dc2626"],
    ["On Hold", "pause", "#ea580c"],
    ["Needs Information", "question", "#2563eb"],
    ["Review", "review", "#9333ea"],
    ["Duplicate", "copy", "#64748b"],
] as const

function Workflow() {
    const [until, setUntil] = useState<string | null>(null)
    const [selected, setSelected] = useState<string[]>(["Triage"])
    const [state, setState] = useState("Backlog")
    const closed = ["Cancelled", "Done"].includes(state)
    return (
        <div className="grid items-start gap-5 lg:grid-cols-2">
            <section className="rounded-xl border bg-background p-5">
                <h2 className="mb-4 text-base font-semibold">Workflow groups</h2>
                {groups.map(([group, ...states]) => (
                    <div key={group} className="flex flex-wrap items-center gap-2 border-t py-3">
                        <span className="w-24 text-xs font-medium text-muted-foreground">
                            {group}
                        </span>
                        {states.map(([name, icon, color]) => (
                            <Button
                                key={name}
                                size="xs"
                                variant="outline"
                                aria-pressed={state === name}
                                className="aria-pressed:border-primary aria-pressed:bg-primary/5"
                                onClick={() => {
                                    setState(name)
                                    if (name === "Cancelled" || name === "Done") setUntil(null)
                                }}
                            >
                                <WorkflowIcon icon={icon} color={color} />
                                {name}
                            </Button>
                        ))}
                    </div>
                ))}
            </section>
            <section className="space-y-4 rounded-xl border bg-background p-5">
                <div className="flex items-center justify-between text-xs text-muted-foreground">
                    <span>UI-42</span>
                    <span>{state}</span>
                </div>
                <h2 className="font-semibold">Review the release checklist</h2>
                {!closed && <SnoozeControl until={until} change={setUntil} pending={false} />}
                <div className="space-y-2 border-t pt-3">
                    <h3 className="text-xs font-medium text-muted-foreground">Labels</h3>
                    <div className="flex flex-wrap gap-1.5">
                        {labels.map(([name, icon, color]) => (
                            <Button
                                key={name}
                                size="xs"
                                variant="outline"
                                className="aria-pressed:border-primary aria-pressed:bg-primary/5"
                                aria-pressed={selected.includes(name)}
                                onClick={() =>
                                    setSelected(
                                        selected.includes(name)
                                            ? selected.filter((v) => v !== name)
                                            : [...selected, name],
                                    )
                                }
                            >
                                <WorkflowIcon icon={icon} color={color} />
                                {name}
                            </Button>
                        ))}
                    </div>
                </div>
            </section>
        </div>
    )
}
export const Defaults: StoryObj = { render: () => <Workflow /> }
