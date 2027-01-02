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
    ["comment", "Comments", MessageSquare, "text-dot-2"],
    ["state", "Status changes", CircleDot, "text-ok"],
    ["unblocked", "No longer blocked", LockOpen, "text-ok"],
    ["reminder", "Due soon and overdue reminders", AlarmClock, "text-bad"],
    ["assignee", "Other assignee changes", UserRound, "text-primary-text"],
    ["priority", "Priority", PriorityMark, "text-warn"],
    ["start date", "Start date", CalendarDays, "text-primary-text"],
    ["due date", "Due date", CalendarDays, "text-bad"],
    ["label", "Labels", Tag, "text-dot-2"],
    ["title", "Title", Pencil, "text-ink-faint"],
    ["description", "Description", FileText, "text-ink-faint"],
    ["cycle", "Cycle", RefreshCw, "text-dot-3"],
    ["module", "Module", Box, "text-dot-2"],
    ["snooze", "Snooze", Clock, "text-primary-text"],
    ["archive", "Archive and restore", Archive, "text-ink-faint"],
    ["other", "Other work item activity", Layers, "text-ink-faint"],
] as const
