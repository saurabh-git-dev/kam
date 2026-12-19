import type { Place, PlaceSettings, QuietHoursRow, Rule } from "@kam/api"
// What the notification settings page shows and saves, without React, so it can be tested on its own.

export type Provider = PlaceSettings["provider"]

export type { Place, PlaceSettings, Rule }
type Event = Rule["events"][number]
type Priority = Rule["priorities"][number]
type Relation = Rule["relations"][number]

export const places: Provider[] = ["inbox", "slack", "email", "web"]
export const placeNames: Record<Provider, string> = {
    inbox: "Inbox",
    slack: "Slack",
    email: "Email",
    web: "Web Push",
}

export const eventGroups: [string, [Event, string][]][] = [
    [
        "About you",
        [
            ["mention watched", "Mentioned (on items I watch)"],
            ["mention unwatched", "Mentioned (on items I don't watch)"],
            ["assignment", "Assigned to me"],
            ["reminder", "Reminders"],
            ["unblocked", "No longer blocked"],
        ],
    ],
    [
        "Work changes",
        [
            ["state", "Status"],
            ["comment", "Comments"],
            ["assignee", "Other assignees"],
            ["due date", "Due date"],
            ["archive", "Archived and restored"],
            ["other", "Other activity"],
        ],
    ],
    [
        "Minor edits",
        [
            ["title", "Title"],
            ["description", "Description"],
            ["label", "Labels"],
            ["priority", "Priority"],
            ["start date", "Start date"],
            ["cycle", "Cycle"],
            ["module", "Module"],
            ["snooze", "Snooze"],
        ],
    ],
]

const eventNames: Record<string, string> = Object.fromEntries(
    eventGroups.flatMap(([, list]) => list),
)
export const allEvents = eventGroups.flatMap(([, list]) => list.map(([id]) => id))

export const priorities: [Priority, string][] = [
    ["urgent", "Urgent"],
    ["high", "High"],
    ["medium", "Medium"],
    ["low", "Low"],
    ["none", "None"],
]

export const relations: [Relation, string][] = [
    ["assigned", "Assigned to me"],
    ["watching", "Watching"],
    ["mentioned", "Mentioned"],
    ["created", "Created by me"],
]

export const bundleMinutes = [15, 30, 60, 180]
export const emailMinutes = [15, 30, 60, 180, 1440]

export function everyLabel(minutes: number) {
    if (minutes === 0) return "right away"
    if (minutes === 1440) return "once a day"
    if (minutes % 60 === 0) return minutes === 60 ? "every hour" : `every ${minutes / 60} hours`
    return `every ${minutes} min`
}

export const emptyRule = (everyMinutes = 0, events: Event[] = []): Rule => ({
    everyMinutes,
    events,
    priorities: [],
    relations: [],
    projects: [],
})

/** The events a new rule of a place starts with: those its default rules list, not another rule's. */
export function defaultEvents(settings: Pick<PlaceSettings, "defaultRules">): Event[] {
    const listed = new Set(settings.defaultRules.flatMap((rule) => rule.events))
    return allEvents.filter((e) => listed.has(e))
}

/** A new rule for a place: email is always a summary, an hour by default; elsewhere the first rule is right away. */
export function newRule(provider: Provider, settings: PlaceSettings): Rule {
    return emptyRule(
        settings.rules.length || provider === "email" ? 60 : 0,
        defaultEvents(settings),
    )
}

/** The events of one rule in a few words. */
export function eventSummary(events: Event[]) {
    if (events.length === allEvents.length) return "All events"
    if (events.length <= 3) return events.map((e) => eventNames[e] ?? e).join(", ")
    return `${events.length} events`
}

/** Turns one choice in a filter on or off. An empty list means any, and choosing "any" clears the list. */
export function toggle<T extends string>(list: T[], value: T | null): T[] {
    if (value === null) return []
    return list.includes(value) ? list.filter((v) => v !== value) : [...list, value]
}

/** A few words on what a rule filters by, for the status row. */
export function ruleFilter(rule: Rule) {
    const parts: string[] = []
    if (rule.priorities.length)
        parts.push(
            rule.priorities
                .map((p) => priorities.find(([id]) => id === p)?.[1] ?? p)
                .join(" or ")
                .toLowerCase(),
        )
    if (rule.events.length === 1)
        parts.push((eventNames[rule.events[0]] ?? rule.events[0]).toLowerCase())
    else if (rule.events.length) {
        const mentions = rule.events.every((e) => e.startsWith("mention") || e === "reminder")
        parts.push(mentions ? "mentions" : `${rule.events.length} events`)
    }
    if (rule.relations.length)
        parts.push(
            rule.relations
                .map((r) => relations.find(([id]) => id === r)?.[1] ?? r)
                .join(" or ")
                .toLowerCase(),
        )
    if (rule.projects.length)
        parts.push(rule.projects.length === 1 ? "one project" : `${rule.projects.length} projects`)
    return parts.join(", ")
}

/** What a place does now, in a few words, for the status row at the top of the page. */
export function placeSummary(provider: Provider, place: Place) {
    if (!place.rules.length) return "off"
    // Email sends only what is still unseen when its summary goes out.
    const unseen = provider === "email" ? ", unseen only" : ""
    if (place.rules.length === 1) {
        const filter = ruleFilter(place.rules[0])
        return everyLabel(place.rules[0].everyMinutes) + unseen + (filter ? " · " + filter : "")
    }
    const parts = place.rules.map((rule, i) => {
        const filter = ruleFilter(rule)
        return (filter || (i ? "the rest" : "everything")) + " " + everyLabel(rule.everyMinutes)
    })
    return `${place.rules.length} rules · ${parts.join(", ")}${unseen}`
}

export type Quiet = QuietHoursRow

// Monday first, as people read a week. 0 is Sunday.
export const weekDays: [number, string][] = [
    [1, "Mon"],
    [2, "Tue"],
    [3, "Wed"],
    [4, "Thu"],
    [5, "Fri"],
    [6, "Sat"],
    [0, "Sun"],
]

const clock = (at: string) =>
    new Date(at).toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" })

/** Which days, in a few words: every day, weekdays, weekends, or the list. */
export function daysLabel(days: number[]) {
    const set = [...new Set(days)].toSorted()
    if (set.length === 7) return "every day"
    if (set.join() === "1,2,3,4,5") return "weekdays"
    if (set.join() === "0,6") return "weekends"
    if (!set.length) return "no days"
    return weekDays
        .filter(([d]) => set.includes(d))
        .map(([, name]) => name)
        .join(", ")
}

/** What quiet hours do now, for the status row. */
export function quietSummary(q: Quiet) {
    if (q.snoozedUntil) return "snoozed until " + clock(q.snoozedUntil)
    if (!q.enabled) return "off"
    const days = daysLabel(q.days)
    return `${q.start}–${q.end}` + (days === "every day" ? "" : " · " + days)
}
