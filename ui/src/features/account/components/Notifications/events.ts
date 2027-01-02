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

function PriorityMark({ size }: { size?: number }) {
    return createElement(PriorityIcon, { value: "", plain: true, size, className: "text-current!" })
}

export const events = [
    ["assignment", "Assigned to me", UserRoundPlus, "text-primary-text"],
    ["mention", "Mentions of me", AtSign, "text-primary-text"],
    ["comment", "Comments", MessageSquare, "text-violet-500"],
    ["state", "Status changes", CircleDot, "text-emerald-500"],
    ["unblocked", "No longer blocked", LockOpen, "text-emerald-500"],
    ["reminder", "Due soon and overdue reminders", AlarmClock, "text-rose-500"],
    ["assignee", "Other assignee changes", UserRound, "text-primary-text"],
    ["priority", "Priority", PriorityMark, "text-amber-500"],
    ["start date", "Start date", CalendarDays, "text-primary-text"],
    ["due date", "Due date", CalendarDays, "text-rose-500"],
    ["label", "Labels", Tag, "text-violet-500"],
    ["title", "Title", Pencil, "text-ink-faint"],
    ["description", "Description", FileText, "text-ink-faint"],
    ["cycle", "Cycle", RefreshCw, "text-teal-500"],
    ["module", "Module", Box, "text-violet-500"],
    ["snooze", "Snooze", Clock, "text-primary-text"],
    ["archive", "Archive and restore", Archive, "text-ink-faint"],
    ["other", "Other work item activity", Layers, "text-ink-faint"],
] as const
