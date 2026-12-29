import { kam, expect, test } from "../fixtures"

const long =
    "Saurabh closed six items this week, mostly cleanup, and Claude has started reorganizing the Slack and delivery code so that notifications reach every channel"

// The summary opens from the project's toolbar, which keeps its buttons on one line; its text must still wrap.
test("a long project summary wraps inside its dialog", async ({ as }) => {
    const page = await as("member")
    // Pilot is not set up in this kam, so its status and the summary are answered here.
    await page.route("**/api/v1/pilot", (route) =>
        route.fulfill({
            json: {
                enabled: true,
                codeHosts: [],
                models: [],
                chatDefault: null,
                projects: [
                    {
                        id: crypto.randomUUID(),
                        key: kam.project,
                        name: "End to end",
                        mode: "read",
                        canManage: false,
                        canEdit: false,
                    },
                ],
            },
        }),
    )
    const topic = {
        title: "Slack bot handles commands it doesn't understand",
        text: long,
        items: [],
    }
    await page.route(`**/api/v1/projects/${kam.project}/summary`, (route) =>
        route.fulfill({
            json: {
                note: { headline: long + " " + long, attention: [topic, topic], progress: [topic] },
                createdAt: new Date().toISOString(),
            },
        }),
    )
    await page.goto(`/projects/${kam.project}`)
    await page.getByRole("button", { name: "Pilot" }).first().click()
    await page.getByRole("menuitem", { name: "Summarize" }).click()
    const dialog = page.getByRole("dialog")
    await expect(dialog.getByText("Needs attention")).toBeVisible()
    const cut = await dialog.evaluate((box) =>
        [...box.querySelectorAll("p, strong")]
            .filter((el) => el.scrollWidth > el.clientWidth + 1)
            .map((el) => el.textContent?.slice(0, 40)),
    )
    expect(cut, "text that runs past its box").toEqual([])
})
