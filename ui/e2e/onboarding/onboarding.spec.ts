import { expect, test } from "@playwright/test"
import { kam } from "../../playwright.config"

test.use({ baseURL: kam.freshUrl, timezoneId: "Europe/Lisbon" })

test("the first person sets up a new kam, from the first page to the list of what is left", async ({
    page,
}) => {
    const errors: string[] = []
    page.on("pageerror", (error) => errors.push(error.message))
    const heading = (name: string | RegExp) => page.getByRole("heading", { name })
    const press = (name: string) => page.getByRole("button", { name, exact: true }).click()
    const step = (number: number) =>
        expect(page.getByText(`Step ${number} of 6`, { exact: true })).toBeVisible()

    await page.goto("/")
    await expect(heading(/^Welcome/)).toBeVisible()
    await step(1)
    await expect(page.getByText(/^Setup is open until/)).toBeVisible()
    await press("Restore from a backup")
    await expect(page.getByLabel("Bucket")).toBeVisible()
    await expect(page.getByLabel("Setup code")).toHaveCount(0)
    await press("Start new instead")
    await press("Start new")

    await step(2)
    await expect(page.getByLabel("Setup code")).toHaveCount(0)
    await page.getByLabel("Name").fill("Mara Lindqvist")
    await page.getByLabel("Email").fill("mara@example.test")
    await page.getByLabel("Password", { exact: true }).fill(kam.password)
    await press("Create account")

    await expect(heading("Your team")).toBeVisible()
    await step(3)
    await expect(page.getByLabel("Your time zone")).toHaveValue("Europe/Lisbon")
    // Leaving and coming back goes on at the same step.
    await page.goto("/")
    await expect(heading("Your team")).toBeVisible()
    await page.getByLabel("Name").fill("Juniper Works")
    await press("Continue")

    await step(4)
    await expect(page.getByLabel("Send a test message to")).toHaveValue("mara@example.test")
    await press("Send")
    await expect(page.getByText("Sent. Check that inbox.")).toBeVisible()
    await press("Continue")

    await step(5)
    await page.reload()
    await step(5)
    await press("Skip this step")

    await step(6)
    await page.getByRole("textbox", { name: "Name" }).fill("Tomas Okafor")
    await page.getByRole("textbox", { name: "Email" }).fill("tomas@example.test")
    await press("Add person")
    await expect(heading("Tomas Okafor is added")).toBeVisible()
    await press("Finish")

    const card = page.getByRole("region", { name: "Finish setting up" })
    await expect(card).toBeVisible()
    await expect(card.getByRole("link")).toHaveText([
        "Connect Slack",
        "Connect a code host",
        "Set up Pilot",
    ])
    await card.getByRole("button", { name: "Create a project" }).click()
    await page.getByLabel("Project name").fill("Website")
    await page.getByLabel("Project key").fill("WEB")
    await press("Create project")
    await expect(page.getByRole("link", { name: "Website" }).first()).toBeVisible()
    await expect(card.getByRole("button", { name: "Create a project" })).toHaveCount(0)

    await card.getByRole("button", { name: "Dismiss" }).click()
    await expect(card).toHaveCount(0)
    await page.reload()
    await expect(page.getByRole("link", { name: "Website" }).first()).toBeVisible()
    await expect(card).toHaveCount(0)
    await page.goto("/setup")
    await expect(page.getByRole("heading", { name: "Projects", level: 2 })).toBeVisible()
    expect(errors, "errors in the browser").toEqual([])
})

test("a kam that is in use shows neither the setup page nor the list", async ({ browser }) => {
    const context = await browser.newContext({ baseURL: kam.url })
    const page = await context.newPage()
    await page.goto("/setup")
    await expect(page.getByLabel("Username or email")).toBeVisible()
    await context.close()
})
