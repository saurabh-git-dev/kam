import { describe, expect, it } from "vitest"
import { meOf } from "./testing"
import { seesWorkspace, settingsMenu } from "./settingsMenu"

const hrefs = (permissions: string[], half: "you" | "workspace" = "workspace") =>
    settingsMenu(meOf(permissions), half).flatMap((group) =>
        group.entries.map((entry) => entry.href),
    )

describe("settingsMenu", () => {
    it("lists only the sections that a role opens, with the docs among the connections", () => {
        const all = hrefs(["*"])
        expect(all).toContain("/settings/backups")
        expect(all).toContain("/settings/features")
        expect(all).toContain("/docs")
        const some = hrefs(["integrations.manage"])
        expect(some).toContain("/settings/apps")
        expect(some).toContain("/settings/delivery")
        expect(some).not.toContain("/settings/backups")
        expect(hrefs(["backups.manage"])).toContain("/settings/backups")
    })

    it("gives everyone the You half, and the Workspace half only to someone with an admin permission", () => {
        expect(hrefs([], "you")).toContain("/settings/appearance")
        expect(seesWorkspace(meOf([]))).toBe(false)
        expect(seesWorkspace(meOf(["features.manage"]))).toBe(true)
    })
})
