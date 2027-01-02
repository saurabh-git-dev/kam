import { afterEach, describe, expect, it } from "vitest"
import { defaultTip, patternText, tipAdditions, tipLines, unknownZones } from "./datePattern"
import { setDateSettings, setDateZone } from "./dates"

// Monday 4 January 2027, 08:30:05 UTC: 09:30:05 in Berlin, 14:00:05 in Kolkata.
const at = Date.UTC(2027, 0, 4, 8, 30, 5)
const added = Object.fromEntries(tipAdditions)

describe("a date pattern", () => {
    afterEach(() => {
        setDateZone(undefined)
        setDateSettings({})
    })

    it("writes each token in the person's zone", () => {
        setDateZone("Europe/Berlin")
        expect(patternText(at, "YYYY-MM-DD HH:mm:ss Z")).toBe("2027-01-04 09:30:05 +01:00")
        expect(patternText(at, "dddd D MMMM YY, h:mm a ZZ z")).toBe(
            "Monday 4 January 27, 9:30 am +0100 Europe/Berlin",
        )
        expect(patternText(at, "ddd MMM M hh A")).toBe("Mon Jan 1 09 AM")
    })

    it("writes text in brackets as it is", () => {
        setDateZone("UTC")
        expect(patternText(at, "[Day] D [at] HH:mm")).toBe("Day 4 at 08:30")
    })

    it("writes kam's own tooltip for whoever hasn't written one", () => {
        setDateZone("Asia/Kolkata")
        expect(tipLines(at)).toEqual(["Mon 4 Jan 2027, 14:00:05"])
        expect(tipLines(at, "  \n ")).toEqual(tipLines(at, defaultTip))
    })

    it("writes one line per line of the pattern, each in the zone it names, and skips empty lines", () => {
        setDateZone("Asia/Kolkata")
        setDateSettings({ tipPattern: "HH:mm z\n\n{UTC} HH:mm [UTC]\n{Europe/London} HH:mm z" })
        expect(tipLines(at)).toEqual(["14:00 Asia/Kolkata", "08:30 UTC", "08:30 Europe/London"])
    })

    it("writes a line with a zone it doesn't know in the person's own, and names the zone", () => {
        setDateZone("Asia/Kolkata")
        expect(tipLines(at, "{Mars/Olympus} HH:mm z")).toEqual(["14:00 Asia/Kolkata"])
        expect(unknownZones("{Mars/Olympus} HH:mm\n{UTC} HH:mm\nHH:mm")).toEqual(["Mars/Olympus"])
    })

    it("adds the formats that were switches as lines that write the same", () => {
        setDateZone("Asia/Kolkata")
        expect(tipLines(at, added["ISO 8601"])).toEqual(["2027-01-04T14:00:05+05:30"])
        expect(tipLines(at, added["RFC 3339"])).toEqual(["2027-01-04T08:30:05Z"])
        expect(tipLines(at, added["RFC 2822"])).toEqual(["Mon, 04 Jan 2027 14:00:05 +0530"])
        expect(tipLines(at, added.UTC)).toEqual(["2027-01-04 08:30:05 UTC"])
    })

    it("has no lines for a moment that isn't one", () => {
        expect(tipLines("not a date")).toEqual([])
    })
})
