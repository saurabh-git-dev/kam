import type { ChannelInfo, Place, PlaceSettings, QuietHoursRow, Rule } from "@kam/api"

export type Provider = string

export type { ChannelInfo, Place, PlaceSettings, Rule }
type Event = Rule["events"][number]
type Priority = Rule["priorities"][number]
type Relation = Rule["relations"][number]

export const eventGroups: [string, [Event, string][]][] = [
    [
        "About you",
        [
            ["mention watched", "Mentioned (on items I watch)"],
            ["mention unwatched", "Mentioned (on items I don't watch)"],
            ["reply", "Replies to my comments"],
            ["reaction", "Reactions to my comments"],
            ["assignment", "Assigned to me"],
            ["due_reminder", "Due soon"],
            ["overdue_reminder", "Overdue"],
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

/** The timings a rule of the channel may have: right away or a bundle, or for a channel that always bundles, a
 * summary of at least its least minutes, up to a day. */
export function timings(channel: Pick<ChannelInfo, "leastMinutes">) {
    if (!channel.leastMinutes) return [0, 15, 30, 60, 180]
    return [15, 30, 60, 180, 1440].filter((m) => m >= channel.leastMinutes)
}

export function everyLabel(minutes: number) {
    if (minutes === 0) return "right away"
    if (minutes % 60 === 0) return minutes === 60 ? "every hour" : `every ${minutes / 60} hours`
    return `every ${minutes} min`
}

// Sunday first, as the server counts the days of a week. 0 is Sunday.
export const weekdayNames = [
    "Sunday",
    "Monday",
    "Tuesday",
    "Wednesday",
    "Thursday",
    "Friday",
    "Saturday",
]

/** When a rule sends, in words: its minutes, or its digest. */
export function ruleTiming(rule: Rule) {
    const at = " at " + (rule.at ?? "")
    if (rule.schedule === "every_day") return "every day" + at
    if (rule.schedule === "every_week") return "every " + weekdayNames[rule.day ?? 0] + at
    if (rule.schedule === "every_month") return "every month on day " + rule.day + at
    return everyLabel(rule.minutes ?? 0)
}

/** A rule with the timing chosen from the menu: minutes, or a digest that keeps the day and time it had. */
export function withTiming(rule: Rule, choice: string): Rule {
    const plain = { ...rule, minutes: undefined, day: undefined, at: undefined }
    if (choice === "every_day") return { ...plain, schedule: choice, at: rule.at ?? "08:00" }
    if (choice === "every_week")
        return { ...plain, schedule: choice, at: rule.at ?? "08:00", day: weekday(rule.day) }
    if (choice === "every_month")
        return { ...plain, schedule: choice, at: rule.at ?? "08:00", day: rule.day || 1 }
    return { ...plain, schedule: "every_minute", minutes: Number(choice) }
}

const weekday = (day: number | null | undefined) => (day != null && day <= 6 ? day : 1)

export const emptyRule = (minutes = 0, events: Event[] = []): Rule => ({
    schedule: "every_minute",
    minutes,
    events,
    priorities: [],
    relations: [],
    projects: [],
    scope: "all",
    enabled: true,
})

/** The events a new rule of a place starts with: those its default rules list, not another rule's. */
export function defaultEvents(settings: Pick<PlaceSettings, "defaultRules">): Event[] {
    const listed = new Set(settings.defaultRules.flatMap((rule) => rule.events))
    return allEvents.filter((e) => listed.has(e))
}

export function newRule(channel: Pick<ChannelInfo, "leastMinutes">, settings: PlaceSettings): Rule {
    return emptyRule(
        settings.rules.length || channel.leastMinutes ? 60 : 0,
        defaultEvents(settings),
    )
}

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
        const mentions = rule.events.every(
            (e) => e.startsWith("mention") || e.endsWith("_reminder"),
        )
        parts.push(mentions ? "mentions" : `${rule.events.length} events`)
    }
    if (rule.relations.length)
        parts.push(
            rule.relations
                .map((r) => relations.find(([id]) => id === r)?.[1] ?? r)
                .join(" or ")
                .toLowerCase(),
        )
    if (rule.scope === "chosen")
        parts.push(rule.projects.length === 1 ? "one project" : `${rule.projects.length} projects`)
    return parts.join(", ")
}

export function placeSummary(provider: Provider, place: Place) {
    const rules = place.rules.filter((rule) => rule.enabled !== false)
    if (!rules.length) return "off"
    // Email sends only what is still unseen when its summary goes out.
    const unseen = provider === "email" ? ", unseen only" : ""
    if (rules.length === 1) {
        const filter = ruleFilter(rules[0])
        return ruleTiming(rules[0]) + unseen + (filter ? " · " + filter : "")
    }
    const parts = rules.map((rule, i) => {
        const filter = ruleFilter(rule)
        return (filter || (i ? "the rest" : "everything")) + " " + ruleTiming(rule)
    })
    return `${rules.length} rules · ${parts.join(", ")}${unseen}`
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

export function quietSummary(q: Quiet) {
    if (q.snoozedUntil) return "snoozed until " + clock(q.snoozedUntil)
    if (!q.enabled) return "off"
    const days = daysLabel(q.days)
    return `${q.start}–${q.end}` + (days === "every day" ? "" : " · " + days)
}
