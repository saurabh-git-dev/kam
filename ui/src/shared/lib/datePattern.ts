// A moment written by a pattern of tokens, such as YYYY-MM-DD HH:mm:ss Z, for the tooltip a person sets up
// themselves. The longest token wins (MMMM before MM), and text in [brackets] is written as it is.
import { dateSettings, exactLines, momentParts } from "./dates"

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

/** Every token, with an example, in the order the help lists them. */
export const patternTokens: [string, string, (p: PatternParts) => string][] = [
    ["YYYY", "2027", (p) => p.year],
    ["YY", "27", (p) => p.year.slice(-2)],
    ["MMMM", "January", month],
    ["MMM", "Jan", (p) => month(p).slice(0, 3)],
    ["MM", "01", (p) => p.month],
    ["M", "1", (p) => String(Number(p.month))],
    ["DD", "04", (p) => p.day],
    ["D", "4", (p) => String(Number(p.day))],
    ["dddd", "Monday", weekday],
    ["ddd", "Mon", (p) => p.weekday],
    ["HH", "09", (p) => p.hour],
    ["H", "9", (p) => String(Number(p.hour))],
    ["hh", "09", (p) => pad(twelve(p))],
    ["h", "9", (p) => String(twelve(p))],
    ["mm", "05", (p) => p.minute],
    ["ss", "07", (p) => p.second],
    ["A", "AM", (p) => (Number(p.hour) < 12 ? "AM" : "PM")],
    ["a", "am", (p) => (Number(p.hour) < 12 ? "am" : "pm")],
    ["ZZ", "+0100", (p) => offsetText(p.offset, "")],
    ["Z", "+01:00", (p) => offsetText(p.offset, ":")],
    ["z", "Europe/Berlin", (p) => p.zone],
]

const byToken = new Map(patternTokens.map(([token, , write]) => [token, write]))
const tokenSearch = new RegExp(
    "\\[([^\\]]*)\\]|" +
        patternTokens
            .map(([token]) => token)
            .toSorted((a, b) => b.length - a.length)
            .join("|"),
    "g",
)

/** A moment written by a pattern of tokens in the person's zone, such as YYYY-MM-DD HH:mm:ss Z. */
export function patternText(at: Moment, pattern: string) {
    const parts = momentParts(at)
    return pattern.replace(tokenSearch, (token, literal?: string) =>
        literal === undefined ? byToken.get(token)!(parts) : literal,
    )
}

/** The tooltip of a moment: its first line in the person's own pattern when they set one, then exactLines' others. */
export function tipLines(at: Moment, pattern = dateSettings().tipPattern) {
    const lines = exactLines(at)
    return pattern && lines.length ? [patternText(at, pattern), ...lines.slice(1)] : lines
}
