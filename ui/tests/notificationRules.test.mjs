import assert from "node:assert/strict"
import test from "node:test"
import {
    allEvents,
    defaultEvents,
    emptyRule,
    eventSummary,
    everyLabel,
    newRule,
    placeSummary,
    ruleTiming,
    timings,
    withTiming,
    toggle,
} from "../src/features/account/notificationRules.ts"

test("timing reads as plain words", () => {
    assert.equal(everyLabel(0), "right away")
    assert.equal(everyLabel(30), "every 30 min")
    assert.equal(everyLabel(60), "every hour")
    assert.equal(everyLabel(180), "every 3 hours")
})

test("filters: an empty list means any", () => {
    assert.deepEqual(toggle([], "urgent"), ["urgent"])
    assert.deepEqual(toggle(["urgent", "high"], "urgent"), ["high"])
    assert.deepEqual(toggle(["urgent"], null), [])
})

test("the status row says what each place does", () => {
    assert.equal(placeSummary("inbox", { rules: [emptyRule()] }), "right away")
    assert.equal(
        placeSummary("slack", {
            rules: [{ ...emptyRule(), priorities: ["urgent"] }, emptyRule(30)],
        }),
        "2 rules · urgent right away, the rest every 30 min",
    )
    assert.equal(placeSummary("email", { rules: [emptyRule(60)] }), "every hour, unseen only")
    assert.equal(placeSummary("email", { rules: [] }), "off")
    assert.equal(
        placeSummary("email", {
            rules: [
                { ...emptyRule(15), priorities: ["urgent"] },
                { ...emptyRule(), schedule: "every_day", minutes: undefined, at: "08:00" },
            ],
        }),
        "2 rules · urgent every 15 min, the rest every day at 08:00, unseen only",
    )
    assert.equal(
        placeSummary("web", {
            rules: [
                { ...emptyRule(), events: ["mention watched", "due_reminder"] },
                { ...emptyRule(), relations: ["watching"] },
            ],
        }),
        "2 rules · mentions right away, watching right away",
    )
})

test("each rule has its own events, and a new one starts from the defaults", () => {
    const settings = {
        provider: "web",
        customized: true,
        rules: [{ ...emptyRule(), events: ["label"] }],
        defaultRules: [
            emptyRule(0, ["due_reminder", "mention watched"]),
            emptyRule(0, ["state", "due_reminder"]),
        ],
    }
    assert.deepEqual(defaultEvents(settings), ["mention watched", "due_reminder", "state"])
    const added = newRule({ leastMinutes: 0 }, settings)
    assert.deepEqual(
        [added.minutes, added.events],
        [60, ["mention watched", "due_reminder", "state"]],
    )
    assert.deepEqual(newRule({ leastMinutes: 15 }, { ...settings, rules: [] }).minutes, 60)
    assert.deepEqual(newRule({ leastMinutes: 0 }, { ...settings, rules: [] }).minutes, 0)
    added.events.push("comment")
    assert.deepEqual(settings.rules[0].events, ["label"])
    assert.deepEqual(defaultEvents(settings), ["mention watched", "due_reminder", "state"])
    assert.equal(eventSummary(allEvents), "All events")
    assert.equal(eventSummary(["comment", "state"]), "Comments, Status")
    assert.equal(eventSummary(["comment", "state", "label", "title"]), "4 events")
})

test("quiet hours read as plain words", async () => {
    const { daysLabel, quietSummary } = await import("../src/features/account/notificationRules.ts")
    assert.equal(daysLabel([0, 1, 2, 3, 4, 5, 6]), "every day")
    assert.equal(daysLabel([5, 4, 3, 2, 1]), "weekdays")
    assert.equal(daysLabel([6, 0]), "weekends")
    assert.equal(daysLabel([0, 3]), "Wed, Sun")
    const q = {
        enabled: true,
        days: [1, 2, 3, 4, 5],
        start: "22:00",
        end: "08:00",
        urgentThrough: true,
        snoozedUntil: null,
        quietUntil: null,
        timeZone: "UTC",
    }
    assert.equal(quietSummary(q), "22:00–08:00 · weekdays")
    assert.equal(quietSummary({ ...q, enabled: false }), "off")
    assert.match(quietSummary({ ...q, snoozedUntil: "2026-12-16T08:00:00Z" }), /^snoozed until /)
})

test("a channel's timings come from its least minutes, and a rule that is off is left out", () => {
    assert.deepEqual(timings({ leastMinutes: 0 }), [0, 15, 30, 60, 180])
    assert.deepEqual(timings({ leastMinutes: 30 }), [30, 60, 180, 1440])
    const off = { ...emptyRule(0, ["state"]), enabled: false }
    assert.equal(placeSummary("inbox", { rules: [off] }), "off")
    const chosen = { ...emptyRule(0, ["state"]), scope: "chosen", projects: [] }
    assert.equal(placeSummary("inbox", { rules: [chosen] }), "right away · status, 0 projects")
})

test("a digest keeps its day and time, and only what its schedule uses", () => {
    const rule = emptyRule(60, ["state"])
    const weekly = withTiming(rule, "every_week")
    assert.deepEqual(
        [weekly.schedule, weekly.day, weekly.at, weekly.minutes],
        ["every_week", 1, "08:00", undefined],
    )
    assert.equal(ruleTiming(weekly), "every Monday at 08:00")
    const monthly = withTiming({ ...weekly, day: 0, at: "17:30" }, "every_month")
    assert.deepEqual([monthly.day, monthly.at], [1, "17:30"])
    assert.equal(ruleTiming({ ...monthly, day: 31 }), "every month on day 31 at 17:30")
    const daily = withTiming({ ...monthly, day: 31 }, "every_day")
    assert.deepEqual([daily.day, daily.at], [undefined, "17:30"])
    assert.equal(
        placeSummary("email", { rules: [daily] }),
        "every day at 17:30, unseen only · status",
    )
    const back = withTiming(daily, "15")
    assert.deepEqual([back.schedule, back.minutes, back.at], ["every_minute", 15, undefined])
})
