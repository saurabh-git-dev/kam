import { readFileSync } from "node:fs"
import { defineConfig, devices } from "@playwright/test"

// scripts/e2e-ui.sh starts kam through the Go harness and says where in E2E_UI_INFO.
export const kam = JSON.parse(readFileSync(process.env.E2E_UI_INFO ?? "", "utf8")) as {
    url: string
    freshUrl: string
    password: string
    project: string
    people: Record<"admin" | "member" | "viewer" | "outsider", string>
}

export default defineConfig({
    testDir: "./e2e",
    fullyParallel: true,
    reporter: [["list"]],
    use: {
        baseURL: kam.url,
        ...devices["Desktop Chrome"],
        trace: "retain-on-failure",
        screenshot: "only-on-failure",
    },
    projects: [
        { name: "setup", testMatch: /setup\.ts/ },
        // On a kam of its own, which has no people yet.
        { name: "onboarding", testDir: "./e2e/onboarding" },
        ...["sign-in", "board", "items", "wiki", "settings", "pilot", "security", "dialogs"].map(
            (area) => ({
                name: area,
                testDir: `./e2e/${area}`,
                dependencies: ["setup"],
            }),
        ),
    ],
})
