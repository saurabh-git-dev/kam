import { kam, expect, test } from "../fixtures"

test("a member signs in with a password and lands in kam", async ({ page }) => {
    await page.goto("/login")
    await page.getByLabel("Username or email").fill(kam.people.member)
    await page.getByLabel("Password", { exact: true }).fill(kam.password)
    await page.getByRole("button", { name: "Sign in" }).click()
    await expect(page).not.toHaveURL(/\/login/)
    await expect(page.getByRole("link", { name: "Projects" })).toBeVisible()
})

test("a wrong password keeps them on the sign-in page with a message", async ({ page }) => {
    await page.goto("/login")
    await page.getByLabel("Username or email").fill(kam.people.member)
    await page.getByLabel("Password", { exact: true }).fill("not the password")
    await page.getByRole("button", { name: "Sign in" }).click()
    await expect(page.getByRole("alert")).toBeVisible()
    await expect(page).toHaveURL(/\/login/)
})

test("without a session a page asks people to sign in, and shows nothing of the project", async ({
    page,
}) => {
    await page.goto(`/projects/${kam.project}`)
    // kam shows the sign-in form in place, so the address stays where the person was going.
    await expect(page.getByRole("heading", { name: "Sign in to kam" })).toBeVisible()
    await expect(page.getByText("End to end")).toHaveCount(0)
})
