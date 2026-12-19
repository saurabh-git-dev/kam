import { expect, test } from "../fixtures"

test("the wiki opens for a member", async ({ as }) => {
    const page = await as("member")
    await page.goto("/wiki")
    await expect(page.getByRole("link", { name: "Wiki" })).toBeVisible()
})
