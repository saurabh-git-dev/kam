import { kam, expect, test } from "../fixtures"

test("a member sees the project's board", async ({ as }) => {
    const page = await as("member")
    await page.goto(`/projects/${kam.project}`)
    await expect(page.getByText("End to end").first()).toBeVisible()
})

test("the outsider doesn't see the project", async ({ as }) => {
    const page = await as("outsider")
    await page.goto("/projects")
    await expect(page.getByRole("link", { name: "Projects" })).toBeVisible()
    await expect(page.getByText("End to end")).toHaveCount(0)
})
