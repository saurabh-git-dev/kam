import assert from "node:assert/strict"
import test from "node:test"
import {
    agoText,
    dateText,
    dayOf,
    dayOnly,
    dayText,
    fullText,
    setDateLocale,
    setDateZone,
    timeText,
    today,
} from "../src/shared/lib/dates.ts"

setDateLocale("en-GB")
const year = new Date().getUTCFullYear()

test("dates are written in the person own time zone", () => {
    setDateZone("Asia/Kolkata")
    assert.equal(fullText("2025-12-14T20:16:55Z"), "15 Dec 2025, 01:46")
    assert.equal(dayOf("2025-12-14T20:16:55Z"), "2025-12-15")
    setDateZone("America/New_York")
    assert.equal(fullText("2025-12-14T20:16:55Z"), "14 Dec 2025, 15:16")
    setDateZone("Not/AZone")
    assert.doesNotThrow(() => fullText("2025-12-14T20:16:55Z"))
    setDateZone("UTC")
})

test("the short form leaves out this year and adds the time only today", () => {
    setDateZone("UTC")
    assert.equal(dateText("2020-03-04T10:00:00Z"), "4 Mar 2020")
    assert.equal(
        dateText(year + "-03-04T10:00:00Z"),
        today() === year + "-03-04" ? "4 Mar, 10:00" : "4 Mar",
    )
    const now = new Date()
    assert.equal(dateText(now), dayText(today()) + ", " + timeText(now))
    assert.equal(dayOnly(now), dayText(today()))
    assert.equal(dateText("not a date"), "")
})

test("stored days keep their day and drop this year", () => {
    setDateZone("Pacific/Honolulu")
    assert.equal(dayText("2020-12-31"), "31 Dec 2020")
    assert.equal(
        dayText(year + "-01-01"),
        today().startsWith(String(year)) ? "1 Jan" : "1 Jan " + year,
    )
    setDateZone("UTC")
})

test("recent moments read as time ago, older ones as dates", () => {
    setDateZone("UTC")
    const now = Date.parse("2026-06-10T12:00:00Z")
    assert.equal(agoText(now - 10_000, now), "just now")
    assert.equal(agoText(now - 2 * 60_000, now), "2 minutes ago")
    assert.equal(agoText(now - 3 * 3600_000, now), "3 hours ago")
    assert.equal(agoText(now - 24 * 3600_000, now), "yesterday")
    assert.equal(agoText(now - 8 * 24 * 3600_000, now), dateText(now - 8 * 24 * 3600_000))
})
