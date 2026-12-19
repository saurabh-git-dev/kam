// Every date the web app shows is written here, in the person's own time zone (Settings → Notifications), so pages
// agree with each other and with Pilot. The forms:
//   dateText   14 Dec · 14 Dec 2026 outside this year · 14 Dec, 20:16 today. The short form for lists and asides.
//   fullText   14 Dec 2026, 20:16. On hover, and where the exact moment matters.
//   dayOnly    14 Dec · 14 Dec 2026. A moment written as its day, without the time.
//   agoText    2 minutes ago · yesterday · 3 days ago, then dateText. Pair it with fullText on hover.
//   timeText   20:16. Only beside a heading that already names the day.
//   dayText    14 Dec · 14 Dec 2026, for days stored without a time zone (start and due dates, cycles).

type Moment = string | number | Date

let zone: string | undefined
let locale: string | undefined

/** The person's time zone, an IANA name such as Europe/Berlin. Empty uses the browser's own. */
export function setDateZone(timeZone: string | undefined) {
    zone = timeZone || undefined
    try {
        // Throws for a zone the browser does not know.
        new Intl.DateTimeFormat(undefined, { timeZone: zone }).resolvedOptions()
    } catch {
        zone = undefined
    }
}

/** For tests: write dates in one language whatever the machine's is. */
export function setDateLocale(language: string | undefined) {
    locale = language
}

const asDate = (at: Moment) => (at instanceof Date ? at : new Date(at))
const write = (at: Moment, options: Intl.DateTimeFormatOptions, timeZone = zone) =>
    asDate(at).toLocaleString(locale, { ...options, timeZone })

/** The day a moment falls on for this person, as 2026-12-31. */
let days: { zone: string | undefined; format: Intl.DateTimeFormat } | undefined
export function dayOf(at: Moment) {
    // Boards ask for today once per card, so the format is made once per zone.
    if (!days || days.zone !== zone)
        days = {
            zone,
            format: new Intl.DateTimeFormat("en-CA", {
                timeZone: zone,
                year: "numeric",
                month: "2-digit",
                day: "2-digit",
            }),
        }
    const parts = days.format.formatToParts(asDate(at))
    const part = (type: string) => parts.find((one) => one.type === type)?.value ?? ""
    return part("year") + "-" + part("month") + "-" + part("day")
}

/** Today for this person, as 2026-12-31. */
export const today = () => dayOf(new Date())

const thisYear = (day: string) => day.slice(0, 4) === today().slice(0, 4)
const clock: Intl.DateTimeFormatOptions = { hour: "2-digit", minute: "2-digit" }
const valid = (at: Moment) => !Number.isNaN(asDate(at).getTime())

/** 14 Dec, 14 Dec 2026 outside this year, 14 Dec, 20:16 today. */
export function dateText(at: Moment) {
    if (!valid(at)) return ""
    const day = dayOf(at)
    return write(at, {
        day: "numeric",
        month: "short",
        ...(!thisYear(day) && { year: "numeric" }),
        ...(day === today() && clock),
    })
}

/** 14 Dec 2026, 20:16. */
export const fullText = (at: Moment) =>
    valid(at) ? write(at, { day: "numeric", month: "short", year: "numeric", ...clock }) : ""

/** 14 Dec, or 14 Dec 2026 outside this year: the day of a moment, without its time. */
export const dayOnly = (at: Moment) => (valid(at) ? dayText(dayOf(at)) : "")

/** 20:16. */
export const timeText = (at: Moment) => (valid(at) ? write(at, clock) : "")

const units: [Intl.RelativeTimeFormatUnit, number][] = [
    ["minute", 60],
    ["hour", 60 * 60],
    ["day", 24 * 60 * 60],
]

/** 2 minutes ago, yesterday, 3 days ago; a week or more ago (or in the future) it is dateText. */
export function agoText(at: Moment, now = Date.now()) {
    if (!valid(at)) return ""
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

// Days are stored as 2026-12-31, without a time zone. Read as a Date directly they would shift west of UTC, so they
// are written in UTC.
/** 14 Dec, or 14 Dec 2026 outside this year. */
export function dayText(day: string) {
    const [year, month, date] = day.split("-").map(Number)
    if (!year || !month || !date) return day
    return write(
        Date.UTC(year, month - 1, date),
        { day: "numeric", month: "short", ...(!thisYear(day) && { year: "numeric" }) },
        "UTC",
    )
}

/** A day counted from 1 January 1970, in the words of the options: for calendar and chart headings. */
export const countedDay = (number: number, options: Intl.DateTimeFormatOptions) =>
    write(number * 24 * 60 * 60 * 1000, options, "UTC")

export const isClosed = (stateGroup?: string) =>
    stateGroup === "completed" || stateGroup === "cancelled"
export const isOverdue = (dueDate: string, stateGroup?: string) =>
    dueDate !== "" && dueDate < today() && !isClosed(stateGroup)
