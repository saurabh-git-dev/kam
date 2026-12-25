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
            body: "List my open tasks due today, the most urgent first.",
            repeat: "week",
            weekDays: weekdays,
            at: "08:30",
        },
    },
    {
        name: "Overdue",
        about: "Each weekday, your work past its due date.",
        draft: {
            kind: "pilot",
            title: "Overdue work",
            body: "What is overdue for me?",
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
            body: "Weekly report of what changed in my projects: what was done, what started and what is blocked.",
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
            body: "What changed since the last run?",
            repeat: "week",
            weekDays: weekdays,
            at: "09:00",
        },
    },
]
