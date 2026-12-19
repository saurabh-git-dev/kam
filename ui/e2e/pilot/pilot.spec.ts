import { expect, test } from "../fixtures"

test("Pilot opens for a member", async ({ as }) => {
    const page = await as("member")
    await page.goto("/pilot")
    await expect(page.getByRole("link", { name: "Pilot" })).toBeVisible()
})
