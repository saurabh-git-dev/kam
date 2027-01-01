import type { Draft } from "./hooks/useReminderForm"

export type Template = { name: string; about: string; draft: Partial<Draft> }

const weekdays = [1, 2, 3, 4, 5]

/** Pilot prompts that work in any team, as a start. */
export const templates: Template[] = [
    {
        name: "My work today",
        about: "Each weekday morning, what you have due today.",
        draft: {
            kind: "pilot",
            title: "My work today",
            body: "List my open work items that are due today, the most urgent first.",
            repeat: "week",
            weekDays: weekdays,
            at: "08:30",
        },
    },
    {
        name: "Overdue items",
        about: "Each weekday morning, your work past its due date.",
        draft: {
            kind: "pilot",
            title: "Overdue items",
            body: "List my open work items that are past their due date, the longest overdue first.",
            repeat: "week",
            weekDays: weekdays,
            at: "09:00",
        },
    },
    {
        name: "Stalled items",
        about: "On Monday, open work that did not move in a week.",
        draft: {
            kind: "pilot",
            title: "Stalled items",
            body: "List the open work items in my projects that did not change in the last 7 days, grouped by project. For each, say who it is assigned to and when it last changed.",
            repeat: "week",
            weekDays: [1],
            at: "10:00",
        },
    },
    {
        name: "Weekly team digest",
        about: "On Friday afternoon, what the team did this week.",
        draft: {
            kind: "pilot",
            title: "Weekly team digest",
            body: "Write a short digest of this week in my projects: what the team finished, what it started and what is blocked.",
            repeat: "week",
            weekDays: [5],
            at: "16:00",
        },
    },
    {
        name: "Friday summary for your manager",
        about: "On Friday afternoon, your week, ready to pass on.",
        draft: {
            kind: "pilot",
            title: "Friday summary for your manager",
            body: "Write a short summary of my work this week that I can pass on to my manager. Use four parts: done, in progress, blocked, and next week.",
            repeat: "week",
            weekDays: [5],
            at: "16:30",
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
