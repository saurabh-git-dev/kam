import { expect, test } from "../fixtures"

test("an admin opens the settings", async ({ as }) => {
    const page = await as("admin")
    await page.goto("/settings/notifications")
    await expect(page.getByRole("link", { name: "Settings", exact: true })).toBeVisible()
})
