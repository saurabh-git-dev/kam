// The tooltip on a moment, written by the person's own pattern of tokens, such as ddd D MMM YYYY, HH:mm:ss. Each line
// of the pattern is a line of the tooltip. A line may start with a zone in braces, {UTC} or {Europe/London}, to be
// written in that zone instead of the person's own. The longest token wins (MMMM before MM), and text in [brackets] is
// written as it is.
import { dateSettings, isTimeZone, momentParts } from "./dates"

type PatternParts = ReturnType<typeof momentParts>
type Moment = Parameters<typeof momentParts>[0]

const monthNames =
    "January February March April May June July August September October November December".split(
        " ",
    )
const dayNames = "Sunday Monday Tuesday Wednesday Thursday Friday Saturday".split(" ")
const pad = (n: number) => String(n).padStart(2, "0")
const offsetText = (minutes: number, colon: string) =>
    (minutes < 0 ? "-" : "+") +
    pad(Math.floor(Math.abs(minutes) / 60)) +
    colon +
    pad(Math.abs(minutes) % 60)
const month = (p: PatternParts) => monthNames[Number(p.month) - 1]
const weekday = (p: PatternParts) => dayNames.find((name) => name.startsWith(p.weekday))!
const twelve = (p: PatternParts) => Number(p.hour) % 12 || 12

/** Every token, in the order the help lists them. */
export const patternTokens: [string, (p: PatternParts) => string][] = [
    ["YYYY", (p) => p.year],
    ["YY", (p) => p.year.slice(-2)],
    ["MMMM", month],
    ["MMM", (p) => month(p).slice(0, 3)],
    ["MM", (p) => p.month],
    ["M", (p) => String(Number(p.month))],
    ["DD", (p) => p.day],
    ["D", (p) => String(Number(p.day))],
    ["dddd", weekday],
    ["ddd", (p) => p.weekday],
    ["HH", (p) => p.hour],
    ["H", (p) => String(Number(p.hour))],
    ["hh", (p) => pad(twelve(p))],
    ["h", (p) => String(twelve(p))],
    ["mm", (p) => p.minute],
    ["ss", (p) => p.second],
    ["A", (p) => (Number(p.hour) < 12 ? "AM" : "PM")],
    ["a", (p) => (Number(p.hour) < 12 ? "am" : "pm")],
    ["ZZ", (p) => offsetText(p.offset, "")],
    ["Z", (p) => offsetText(p.offset, ":")],
    ["z", (p) => p.zone],
]

const byToken = new Map(patternTokens)
const tokenSearch = new RegExp(
    "\\[([^\\]]*)\\]|" +
        patternTokens
            .map(([token]) => token)
            .toSorted((a, b) => b.length - a.length)
            .join("|"),
    "g",
)

/** The tooltip for whoever hasn't written their own: Mon 4 Jan 2027, 14:00:00 in their zone. */
export const defaultTip = "ddd D MMM YYYY, HH:mm:ss"

/** Lines a person may add with one press, each written like any other line. */
export const tipAdditions = [
    ["ISO 8601", "YYYY-MM-DD[T]HH:mm:ssZ"],
    ["RFC 3339", "{UTC} YYYY-MM-DD[T]HH:mm:ss[Z]"],
    ["RFC 2822", "ddd, DD MMM YYYY HH:mm:ss ZZ"],
    ["UTC", "{UTC} YYYY-MM-DD HH:mm:ss [UTC]"],
] as const

/** A moment written by a pattern of tokens, in a zone or the person's own, such as YYYY-MM-DD HH:mm:ss Z. */
export function patternText(at: Moment, pattern: string, timeZone?: string) {
    const parts = momentParts(at, timeZone)
    return pattern.replace(tokenSearch, (token, literal?: string) =>
        literal === undefined ? byToken.get(token)!(parts) : literal,
    )
}

/** Each line of a pattern that isn't empty, with the zone it names, if any, and the rest. */
function linesOf(pattern: string) {
    return pattern.split("\n").flatMap((line) => {
        const [, named, rest] = /^\s*(?:\{([^}]*)\}\s*)?(.*)$/.exec(line)!
        return rest.trim() ? [{ zone: named?.trim(), pattern: rest.trim() }] : []
    })
}

/** The zones a pattern names that the browser doesn't know. Their lines are written in the person's own zone. */
export const unknownZones = (pattern: string) =>
    linesOf(pattern).flatMap((line) => (line.zone && !isTimeZone(line.zone) ? [line.zone] : []))

/** The tooltip of a moment, one entry per line of the pattern: the person's own, or kam's. */
export function tipLines(at: Moment, pattern = dateSettings().tipPattern) {
    if (Number.isNaN(new Date(at).getTime())) return []
    return linesOf(pattern?.trim() || defaultTip).map((line) =>
        patternText(at, line.pattern, line.zone && isTimeZone(line.zone) ? line.zone : undefined),
    )
}
