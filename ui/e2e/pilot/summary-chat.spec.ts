import { kam, expect, test } from "../fixtures"

// A summary is the person's own archived chat. The dialog shows its last answer, and Continue in chat opens that chat.
test("a stored summary opens, and goes on in its chat", async ({ as }) => {
    const page = await as("member")
    const chat = crypto.randomUUID()
    const now = new Date().toISOString()
    // Pilot is not set up in this kam, so its status, the summary and the chat are answered here.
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
    let written = 0
    await page.route(`**/api/v1/projects/${kam.project}/summary`, (route) => {
        if (route.request().method() !== "GET") written++
        return route.fulfill({
            json: {
                note: { headline: "Checkout is late", attention: [], progress: [] },
                createdAt: now,
                changed: false,
                session: chat,
            },
        })
    })
    await page.route(`**/api/v1/pilot/sessions/${chat}`, (route) =>
        route.fulfill({
            json: {
                id: chat,
                title: "Summary of project " + kam.project,
                item: "",
                page: null,
                locked: false,
                everything: false,
                readOnly: false,
                projects: [kam.project],
                messages: [
                    {
                        role: "user",
                        at: now,
                        parts: [{ text: "Summarize project " + kam.project + "." }],
                    },
                    {
                        role: "assistant",
                        at: now,
                        id: 1,
                        ending: "",
                        parts: [{ text: "Checkout is late" }],
                    },
                ],
                research: false,
                working: false,
                category: "summary",
                archived: true,
                about: {
                    id: chat,
                    title: "Summary of project " + kam.project,
                    kind: "session",
                    state: "done",
                    failure: "",
                    role: "main",
                    model: "",
                    startedAt: now,
                    endedAt: now,
                    usedAt: now,
                    tokens: 0,
                    cost: 0,
                    lastStep: "",
                    resultStart: "",
                    notes: 0,
                },
                parent: null,
                elsewhere: false,
                notes: [],
            },
        }),
    )
    await page.route(`**/api/v1/pilot/sessions/${chat}/subs`, (route) =>
        route.fulfill({ json: { items: [], next: "" } }),
    )
    await page.goto(`/projects/${kam.project}`)
    await page.getByRole("button", { name: "Pilot" }).first().click()
    await page.getByRole("menuitem", { name: "Summarize" }).click()
    const dialog = page.getByRole("dialog")
    await expect(dialog.getByText("Checkout is late")).toBeVisible()
    // A stored answer that is still current is shown without writing a new one.
    expect(written).toBe(0)
    await dialog.getByRole("button", { name: "Continue in chat" }).click()
    await expect(page).toHaveURL(new RegExp("/pilot\\?chat=" + chat))
    await expect(
        page.getByRole("heading", { name: "Summary of project " + kam.project }),
    ).toBeVisible()
    await expect(page.getByText("Archived", { exact: true })).toBeVisible()
})
