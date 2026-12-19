import type { MoveCycleItemsInput, SaveCycleInput, SetModuleItemsInput } from "@kam/api"
import { Box, RefreshCw } from "@kam/ui/icons"
import { today } from "../../../../shared/lib/dates"

export type Module = { id: string; name: string }
export type Cycle = Module & { startsOn: string; endsOn: string }
export type Plan = Module & Partial<Cycle>
export type Kind = "cycle" | "module"
export type Tab = "active" | "upcoming" | "completed"
/** A change of this page: a cycle or module saved (a new one without id) or removed, or items moved into one. */
export type Save =
    | { save: SaveCycleInput; id?: string }
    | { remove: string }
    | { cycleItems: MoveCycleItemsInput }
    | { moduleItems: SetModuleItemsInput; id: string }
export type Open = { form: "edit" | "add" | "move" | "delete"; plan?: Plan }

export const words = {
    cycle: {
        title: "Cycles",
        about: "Periods of time with the work planned for them.",
        Icon: RefreshCw,
        tabs: ["active", "upcoming", "completed"] as Tab[],
        empty: {
            active: "No cycle is running today.",
            upcoming: "No cycles are planned ahead.",
            completed: "No cycles have ended yet.",
        },
    },
    module: {
        title: "Modules",
        about: "Parts of the project. A module is completed when all its work is done.",
        Icon: Box,
        tabs: ["active", "completed"] as Tab[],
        empty: {
            active: "No modules with open work.",
            upcoming: "",
            completed: "No modules are completed yet.",
        },
    },
}
export const tabNames = { active: "Active", upcoming: "Upcoming", completed: "Completed" }

/** At most this many items are added or moved at once. */
export const maxItems = 100

export function count(number: number, word: string) {
    return number + " " + word + (number === 1 ? "" : "s")
}

function daysUntil(day: string) {
    return Math.round((Date.parse(day) - Date.parse(today())) / 86400000)
}

/** When a cycle starts or how long it has left. The last day counts as a full day. */
export function timing(plan: Plan, tab: Tab) {
    if (!plan.startsOn || !plan.endsOn) return ""
    if (tab === "upcoming") {
        const days = daysUntil(plan.startsOn)
        return days === 1 ? "Starts tomorrow" : "Starts in " + days + " days"
    }
    if (tab === "completed") return "Ended"
    const days = daysUntil(plan.endsOn)
    return days === 0 ? "Last day" : count(days, "day") + " left"
}

/** Which tab a plan is in: a cycle by its dates, a module by whether all its work is done. */
export function tabOf(plan: Plan, done: number, total: number): Tab {
    if (plan.startsOn && plan.endsOn) {
        if (today() < plan.startsOn) return "upcoming"
        return today() > plan.endsOn ? "completed" : "active"
    }
    return total > 0 && done === total ? "completed" : "active"
}

/** The title of the dialog that is open. */
export function dialogTitle(open: Open, kind: Kind) {
    if (open.form === "add") return "Add items to " + open.plan!.name
    if (open.form === "move") return "Move unfinished items"
    if (open.form === "delete") return "Delete " + open.plan!.name + "?"
    return (open.plan ? "Edit " : "New ") + kind
}
