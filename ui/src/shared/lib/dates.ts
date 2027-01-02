// Every date the web app shows is written here, in the person's own time zone and formats, so pages agree with each
// other and with Pilot. Three kinds of time, each in the format the person picked:
//   date         dayText: a day stored without a time zone (start and due dates, cycles). Never shifts.
//   time         timeText: a time of day, 24-hour or 12-hour.
//   date & time  agoText under 7 days, then dateText; fullText where the exact minute matters.
// The other forms:
//   dateText   14 Dec · 14 Dec 2026 outside this year · 14 Dec, 20:16 today. The short form for lists and asides.
//   fullText   14 Dec 2026, 20:16. Where the exact moment matters.
//   dayOnly    14 Dec · 14 Dec 2026. A moment written as its day, without the time.
//   dayName    Today · Yesterday, then dayOnly. The heading over a day's entries in a feed.
//   exactDayLines The tooltip of a day. The tooltip of a moment is tipLines in datePattern.ts, in the person's pattern.

type Moment = string | number | Date

/** How a day is written: 14 Dec · Mon 14 Dec · 14/12 · 12/14 · 2026-12-14. */
export type DateFormat = "short" | "weekday" | "dmy" | "mdy" | "iso"
export type TimeFormat = "24h" | "12h"
export type DateSettings = {
    dateFormat?: DateFormat
    /** Empty follows the language. */
    timeFormat?: TimeFormat
    /** Off writes recent moments as dates too. */
    relative?: boolean
    /** The tooltip on a moment, one line of it per line, as datePattern.ts writes it. Empty is kam's own. */
    tipPattern?: string
}

let zone: string | undefined
let locale: string | undefined
let chosen: DateSettings = {}

/** The person's time zone, an IANA name such as Europe/Berlin. Empty uses the browser's own. */
export function setDateZone(timeZone: string | undefined) {
    zone = timeZone && isTimeZone(timeZone) ? timeZone : undefined
}

/** Whether the browser knows a time zone by this name, such as Europe/London or UTC. */
export function isTimeZone(name: string) {
    try {
        new Intl.DateTimeFormat(undefined, { timeZone: name }).resolvedOptions()
        return true
    } catch {
        return false
    }
}

/** The person's formats. Each field left out keeps kam's default. */
export function setDateSettings(settings: DateSettings) {
    chosen = { ...settings }
}

export const dateSettings = (): Readonly<DateSettings> => chosen

/** For tests: write dates in one language whatever the machine's is. */
export function setDateLocale(language: string | undefined) {
    locale = language
}

/** The browser's own time zone, as an IANA name. */
export const browserTimeZone = () => Intl.DateTimeFormat().resolvedOptions().timeZone || ""

const asDate = (at: Moment) => (at instanceof Date ? at : new Date(at))
const write = (at: Moment, options: Intl.DateTimeFormatOptions, timeZone = zone) =>
    asDate(at).toLocaleString(locale, { ...options, timeZone })
const valid = (at: Moment) => !Number.isNaN(asDate(at).getTime())

type Parts = Record<"year" | "month" | "day" | "hour" | "minute" | "second" | "weekday", string>
// Boards ask for today once per card, so a format is made once per zone.
const partFormats = new Map<string, Intl.DateTimeFormat>()
function partsOf(at: Moment, timeZone = zone): Parts {
    let format = partFormats.get(timeZone ?? "")
    if (!format) {
        format = new Intl.DateTimeFormat("en-US", {
            timeZone,
            year: "numeric",
            month: "2-digit",
            day: "2-digit",
            hour: "2-digit",
            minute: "2-digit",
            second: "2-digit",
            hourCycle: "h23",
            weekday: "short",
        })
        partFormats.set(timeZone ?? "", format)
    }
    return Object.fromEntries(
        format.formatToParts(asDate(at)).map((part) => [part.type, part.value]),
    ) as Parts
}

/** The day a moment falls on for this person, as 2026-12-31. */
export function dayOf(at: Moment, timeZone = zone) {
    const part = partsOf(at, timeZone)
    return part.year + "-" + part.month + "-" + part.day
}

/** Today for this person, as 2026-12-31. */
export const today = () => dayOf(new Date())

const thisYear = (day: string) => day.slice(0, 4) === today().slice(0, 4)
const clock = (): Intl.DateTimeFormatOptions => ({
    hour: "2-digit",
    minute: "2-digit",
    ...(chosen.timeFormat && { hour12: chosen.timeFormat === "12h" }),
})

// Days are stored as 2026-12-31, without a time zone. Read as a Date directly they would shift west of UTC, so they
// are written in UTC.
function dayWords(day: string, withYear: boolean) {
    const [year, month, date] = day.split("-")
    if (!Number(year) || !Number(month) || !Number(date)) return day
    if (chosen.dateFormat === "iso") return day
    if (chosen.dateFormat === "dmy") return date + "/" + month + (withYear ? "/" + year : "")
    if (chosen.dateFormat === "mdy") return month + "/" + date + (withYear ? "/" + year : "")
    const at = Date.UTC(Number(year), Number(month) - 1, Number(date))
    const words = write(
        at,
        { day: "numeric", month: "short", ...(withYear && { year: "numeric" }) },
        "UTC",
    )
    // Mon 4 Jan, without the comma some languages put after the weekday.
    return chosen.dateFormat === "weekday"
        ? write(at, { weekday: "short" }, "UTC") + " " + words
        : words
}

export const dayText = (day: string) => dayWords(day, !thisYear(day))

export const timeText = (at: Moment) => (valid(at) ? write(at, clock()) : "")

/** A time of day with no day, stored as 09:30, in the person's clock. */
export function clockText(time: string) {
    const [hour, minute] = time.split(":").map(Number)
    if (!(hour >= 0 && hour < 24 && minute >= 0 && minute < 60)) return time
    return write(Date.UTC(2000, 0, 1, hour, minute), clock(), "UTC")
}

/** A text the server wrote, such as "Weekdays at 09:00", with each time of day in the person's clock. */
export const withClock = (text: string) =>
    text.replace(/\b([01]\d|2[0-3]):[0-5]\d\b/g, (time) => clockText(time))

export function dateText(at: Moment) {
    if (!valid(at)) return ""
    const day = dayOf(at)
    return day === today() ? dayWords(day, false) + ", " + timeText(at) : dayText(day)
}

export const fullText = (at: Moment, timeZone?: string) =>
    valid(at)
        ? dayWords(dayOf(at, timeZone || zone), true) + ", " + write(at, clock(), timeZone || zone)
        : ""

export const dayOnly = (at: Moment) => (valid(at) ? dayText(dayOf(at)) : "")

export function dayName(at: Moment) {
    const day = dayOf(at)
    if (day === today()) return "Today"
    return day === dayOf(Date.now() - 24 * 60 * 60 * 1000) ? "Yesterday" : dayOnly(at)
}

const units: [Intl.RelativeTimeFormatUnit, number][] = [
    ["minute", 60],
    ["hour", 60 * 60],
    ["day", 24 * 60 * 60],
]

export function agoText(at: Moment, now = Date.now()) {
    if (!valid(at)) return ""
    if (chosen.relative === false) return dateText(at)
    const seconds = (now - asDate(at).getTime()) / 1000
    if (seconds < -60 || seconds >= 7 * 24 * 60 * 60) return dateText(at)
    if (seconds < 60) return "just now"
    const words = new Intl.RelativeTimeFormat(locale, { numeric: "auto" })
    for (let i = units.length - 1; i >= 0; i--) {
        const [unit, size] = units[i]
        if (seconds >= size) return words.format(-Math.floor(seconds / size), unit)
    }
    return dateText(at)
}

/**
 * A moment in a feed: "just now" and "10 min ago" within the hour, unless the person turned relative times off, then
 * its time today, or its date and time on an earlier day.
 */
export function recentText(at: Moment, now = Date.now()) {
    if (!valid(at)) return ""
    const minutes = (now - asDate(at).getTime()) / 60_000
    if (chosen.relative !== false && minutes > -1 && minutes < 60)
        return minutes < 1 ? "just now" : Math.floor(minutes) + " min ago"
    const day = dayOf(at)
    return day === dayOf(now) ? timeText(at) : dayText(day) + ", " + timeText(at)
}

/** A moment's full date and time to the second, in the person's formats. */
export const secondsText = (at: Moment) =>
    valid(at) ? dayWords(dayOf(at), true) + ", " + write(at, { ...clock(), second: "2-digit" }) : ""

/** The zone's offset from UTC at a moment, in minutes east. */
function offsetOf(at: Moment, part: Parts) {
    const seen = Date.UTC(
        Number(part.year),
        Number(part.month) - 1,
        Number(part.day),
        Number(part.hour),
        Number(part.minute),
        Number(part.second),
    )
    return Math.round((seen - Math.floor(asDate(at).getTime() / 1000) * 1000) / 60000)
}

/** A moment's parts in a zone, the person's by default, with the zone's offset in minutes east of UTC. */
export function momentParts(at: Moment, timeZone = zone) {
    const part = partsOf(at, timeZone)
    return { ...part, offset: offsetOf(at, part), zone: timeZone ?? browserTimeZone() }
}

/** The tooltip of a day stored without a time: the full day. */
export function exactDayLines(day: string) {
    const [year, month, date] = day.split("-").map(Number)
    if (!year || !month || !date) return [day]
    const options = { weekday: "long", day: "numeric", month: "long", year: "numeric" } as const
    return [write(Date.UTC(year, month - 1, date), options, "UTC")]
}

/** A day counted from 1 January 1970, in the words of the options: for calendar and chart headings. */
export const countedDay = (number: number, options: Intl.DateTimeFormatOptions) =>
    write(number * 24 * 60 * 60 * 1000, options, "UTC")

export const isClosed = (stateGroup?: string) =>
    stateGroup === "completed" || stateGroup === "cancelled"
export const isOverdue = (dueDate: string, stateGroup?: string) =>
    dueDate !== "" && dueDate < today() && !isClosed(stateGroup)
