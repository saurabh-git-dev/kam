import { describe, expect, it } from "vitest"
import { meOf } from "./testing"
import { settingsMenu } from "./settingsMenu"

const hrefs = (permissions: string[]) =>
    settingsMenu(meOf(permissions)).flatMap((group) => group.entries.map((entry) => entry.href))

describe("settingsMenu", () => {
    it("lists only the sections that a role opens, with the docs among the connections", () => {
        const all = hrefs(["*"])
        expect(all).toContain("/settings/backups")
        expect(all).toContain("/docs")
        const some = hrefs(["integrations.manage"])
        expect(some).toContain("/settings/apps")
        expect(some).toContain("/settings/machines")
        expect(some).not.toContain("/settings/backups")
        expect(hrefs(["backups.manage"])).toContain("/settings/backups")
    })
})
