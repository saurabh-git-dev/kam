import { afterEach, describe, expect, it } from "vitest"
import { patternText, tipLines } from "./datePattern"
import { exactFormat, setDateSettings, setDateZone } from "./dates"

// Monday 4 January 2027, 08:30:05 UTC: 09:30:05 in Berlin.
const at = Date.UTC(2027, 0, 4, 8, 30, 5)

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

    it("writes the exact formats' patterns as they are written", () => {
        setDateZone("Europe/Berlin")
        expect(patternText(at, "ddd, DD MMM YYYY HH:mm:ss ZZ")).toBe(exactFormat(at, "rfc2822"))
        expect(patternText(at, "YYYY-MM-DD[T]HH:mm:ssZ")).toBe(exactFormat(at, "iso8601"))
    })

    it("puts the person's own pattern first in the tooltip, and only the lines they kept", () => {
        setDateZone("UTC")
        setDateSettings({ tipPattern: "YYYY-MM-DD HH:mm", exactFormats: ["utc"] })
        expect(tipLines(at)).toEqual(["2027-01-04 08:30", "UTC: 2027-01-04 08:30:05 UTC"])
        setDateSettings({ exactFormats: [] })
        expect(tipLines(at)).toHaveLength(1)
    })
})
