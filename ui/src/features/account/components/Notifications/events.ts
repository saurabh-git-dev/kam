import { createElement } from "react"
import { PriorityIcon } from "@kam/ui/workflow"
import {
    AlarmClock,
    Archive,
    AtSign,
    Box,
    CalendarDays,
    CircleDot,
    Clock,
    FileText,
    Layers,
    LockOpen,
    MessageSquare,
    Pencil,
    RefreshCw,
    Tag,
    UserRound,
    UserRoundPlus,
} from "@kam/ui/icons"

/** The priority mark, drawn like the icons beside it. */
function PriorityMark({ size }: { size?: number }) {
    return createElement(PriorityIcon, { value: "", plain: true, size, className: "text-current!" })
}

/** The kinds of notification, with their icon and its colour, as the inbox shows them. */
export const events = [
    ["assignment", "Assigned to me", UserRoundPlus, "text-accent"],
    ["mention", "Mentions of me", AtSign, "text-accent"],
    ["comment", "Comments", MessageSquare, "text-violet-500"],
    ["state", "Status changes", CircleDot, "text-emerald-500"],
    ["unblocked", "No longer blocked", LockOpen, "text-emerald-500"],
    ["reminder", "Due soon and overdue reminders", AlarmClock, "text-rose-500"],
    ["assignee", "Other assignee changes", UserRound, "text-accent"],
    ["priority", "Priority", PriorityMark, "text-amber-500"],
    ["start date", "Start date", CalendarDays, "text-accent"],
    ["due date", "Due date", CalendarDays, "text-rose-500"],
    ["label", "Labels", Tag, "text-violet-500"],
    ["title", "Title", Pencil, "text-muted"],
    ["description", "Description", FileText, "text-muted"],
    ["cycle", "Cycle", RefreshCw, "text-teal-500"],
    ["module", "Module", Box, "text-violet-500"],
    ["snooze", "Snooze", Clock, "text-accent"],
    ["archive", "Archive and restore", Archive, "text-muted"],
    ["other", "Other work item activity", Layers, "text-muted"],
] as const
