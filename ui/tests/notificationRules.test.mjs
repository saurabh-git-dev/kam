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
    timings,
    toggle,
} from "../src/features/account/notificationRules.ts"

test("timing reads as plain words", () => {
    assert.equal(everyLabel(0), "right away")
    assert.equal(everyLabel(30), "every 30 min")
    assert.equal(everyLabel(60), "every hour")
    assert.equal(everyLabel(180), "every 3 hours")
    assert.equal(everyLabel(1440), "once a day")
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
            rules: [{ ...emptyRule(15), priorities: ["urgent"] }, emptyRule(1440)],
        }),
        "2 rules · urgent every 15 min, the rest once a day, unseen only",
    )
    assert.equal(
        placeSummary("web", {
            rules: [
                { ...emptyRule(), events: ["mention watched", "reminder"] },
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
            emptyRule(0, ["reminder", "mention watched"]),
            emptyRule(0, ["state", "reminder"]),
        ],
    }
    assert.deepEqual(defaultEvents(settings), ["mention watched", "reminder", "state"])
    const added = newRule({ leastMinutes: 0 }, settings)
    assert.deepEqual(
        [added.everyMinutes, added.events],
        [60, ["mention watched", "reminder", "state"]],
    )
    assert.deepEqual(newRule({ leastMinutes: 15 }, { ...settings, rules: [] }).everyMinutes, 60)
    assert.deepEqual(newRule({ leastMinutes: 0 }, { ...settings, rules: [] }).everyMinutes, 0)
    added.events.push("comment")
    assert.deepEqual(settings.rules[0].events, ["label"])
    assert.deepEqual(defaultEvents(settings), ["mention watched", "reminder", "state"])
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
