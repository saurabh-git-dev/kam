import type { Draft } from "./hooks/useReminderForm"

export type Template = { name: string; about: string; draft: Partial<Draft> }

const weekdays = [1, 2, 3, 4, 5]

/** Pilot prompts that work in any team, as a start. */
export const templates: Template[] = [
    {
        name: "Today's tasks",
        about: "Each weekday morning, what you have due today.",
        draft: {
            kind: "pilot",
            title: "Today's tasks",
            body: "List the work items assigned to me that are due today or overdue, the most urgent first.",
            repeat: "week",
            weekDays: weekdays,
            at: "08:30",
        },
    },
    {
        name: "Overdue",
        about: "Each weekday, open work past its due date.",
        draft: {
            kind: "pilot",
            title: "Overdue work",
            body: "List the open work items in my projects that are past their due date, with who has each.",
            repeat: "week",
            weekDays: weekdays,
            at: "09:00",
        },
    },
    {
        name: "Weekly report",
        about: "On Friday afternoon, a short report of the week.",
        draft: {
            kind: "pilot",
            title: "Weekly report",
            body: "Write a short report of this week by project: what was completed, what started and what is blocked.",
            repeat: "week",
            weekDays: [5],
            at: "16:00",
        },
    },
    {
        name: "What changed since last time",
        about: "Each weekday, the work that changed since the last run.",
        draft: {
            kind: "pilot",
            title: "What changed",
            body: "List the work items that changed since the last run, grouped by project, with what changed.",
            repeat: "week",
            weekDays: weekdays,
            at: "09:00",
        },
    },
]
