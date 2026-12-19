import type { Label, State } from "../../../items/boardDisplay"

export type Kind = "states" | "labels"
export type Entry = { id: string; name: string; color?: string; icon?: string } & Partial<State> &
    Partial<Label>

export const words = {
    states: {
        one: "status",
        title: "Statuses",
        about: "The steps work goes through. They are the board's columns.",
    },
    labels: { one: "label", title: "Labels", about: "Tags that sort and filter work items." },
}

export const colors = [
    "#64748b",
    "#2563eb",
    "#0891b2",
    "#16a34a",
    "#ca8a04",
    "#ea580c",
    "#dc2626",
    "#db2777",
    "#9333ea",
]

export const defaultLabels = [
    "triage",
    "blocked",
    "on_hold",
    "needs_information",
    "review",
    "duplicate",
    "features",
    "bug",
    "improvements",
]
