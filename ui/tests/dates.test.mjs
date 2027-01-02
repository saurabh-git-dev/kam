import assert from "node:assert/strict"
import test from "node:test"
import {
    agoText,
    clockText,
    recentText,
    dateText,
    dayOf,
    dayOnly,
    dayText,
    exactDayLines,
    exactLines,
    fullText,
    setDateLocale,
    setDateSettings,
    setDateZone,
    timeText,
    today,
    withClock,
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

test("a feed's moment is relative for 59 minutes, then its time, or its date and time", () => {
    setDateZone("UTC")
    const now = Date.parse("2026-06-10T12:00:00Z")
    assert.equal(recentText(now - 30_000, now), "just now")
    assert.equal(recentText(now - 10 * 60_000, now), "10 min ago")
    assert.equal(recentText(now - 59 * 60_000, now), "59 min ago")
    assert.equal(recentText(now - 60 * 60_000, now), timeText(now - 60 * 60_000))
    assert.equal(
        recentText(now - 30 * 3600_000, now),
        dayText("2026-06-09") + ", " + timeText(now - 30 * 3600_000),
    )
    setDateSettings({ relative: false })
    assert.equal(recentText(now - 10 * 60_000, now), timeText(now - 10 * 60_000))
    setDateSettings({})
})

test("each person picks the format of days, times and recent moments", () => {
    setDateZone("UTC")
    setDateSettings({ dateFormat: "dmy" })
    assert.equal(dayText("2020-01-04"), "04/01/2020")
    setDateSettings({ dateFormat: "mdy" })
    assert.equal(dayText("2020-01-04"), "01/04/2020")
    setDateSettings({ dateFormat: "iso" })
    assert.equal(dayText("2020-01-04"), "2020-01-04")
    setDateSettings({ dateFormat: "weekday" })
    assert.equal(dayText("2020-01-04"), "Sat 4 Jan 2020")
    setDateSettings({ timeFormat: "12h" })
    assert.match(timeText("2025-12-14T20:16:55Z"), /^08:16\s?pm$/i)
    setDateSettings({ timeFormat: "24h" })
    assert.equal(fullText("2025-12-14T20:16:55Z"), "14 Dec 2025, 20:16")
    setDateSettings({ relative: false })
    const now = Date.now()
    assert.equal(agoText(now - 60_000, now), dateText(now - 60_000))
    setDateSettings({})
})

test("the tooltip is exact to the second in the person zone, with the extra formats", () => {
    setDateZone("Asia/Kolkata")
    const at = "2025-12-14T20:16:55.250Z"
    assert.deepEqual(exactLines(at, ["iso8601", "rfc3339", "rfc2822", "utc"]), [
        "Monday, 15 December 2025, 01:46:55 Asia/Kolkata",
        "ISO 8601: 2025-12-15T01:46:55+05:30",
        "RFC 3339: 2025-12-14T20:16:55.250Z",
        "RFC 2822: Mon, 15 Dec 2025 01:46:55 +0530",
        "UTC: 2025-12-14 20:16:55 UTC",
    ])
    setDateZone("America/New_York")
    assert.equal(exactLines(at, ["rfc2822"])[1], "RFC 2822: Sun, 14 Dec 2025 15:16:55 -0500")
    assert.deepEqual(exactLines("not a date"), [])
    assert.deepEqual(exactDayLines("2020-01-04", ["iso8601"]), [
        "Saturday, 4 January 2020",
        "ISO 8601: 2020-01-04",
    ])
    setDateZone("UTC")
})

test("a time of day, and the times in a server's words, follow the person's clock", () => {
    setDateSettings({ timeFormat: "12h" })
    assert.match(clockText("21:05"), /^09:05\s?pm$/i)
    assert.match(
        withClock("Weekdays at 09:00 and 17:30"),
        /^Weekdays at 09:00\s?am and 05:30\s?pm$/i,
    )
    setDateSettings({ timeFormat: "24h" })
    assert.equal(clockText("09:00"), "09:00")
    assert.equal(withClock("Every 2 days at 7:5"), "Every 2 days at 7:5")
    setDateSettings({})
})
