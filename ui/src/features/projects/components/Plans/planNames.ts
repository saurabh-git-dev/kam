import { Box, RefreshCw } from "@kam/ui/icons"

// The names of cycles and modules, apart from the rest of their words so the loading page needs nothing more.

export type Kind = "cycle" | "module"
export type Tab = "active" | "upcoming" | "completed"

export const planNames = {
    cycle: {
        title: "Cycles",
        Icon: RefreshCw,
        about: "Periods of time with the work planned for them.",
        tabs: ["active", "upcoming", "completed"] as Tab[],
    },
    module: {
        title: "Modules",
        Icon: Box,
        about: "Parts of the project. A module is completed when all its work is done.",
        tabs: ["active", "completed"] as Tab[],
    },
}
export const tabNames = { active: "Active", upcoming: "Upcoming", completed: "Completed" }
