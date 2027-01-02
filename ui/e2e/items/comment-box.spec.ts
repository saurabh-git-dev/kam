import type { Browser, Page } from "@playwright/test"
import { kam, expect, test } from "../fixtures"

/** An item of the member's own, open in a page of the given size: a desktop with a mouse, or a phone. */
async function openItem(page: Page) {
    const board = await page.request.get(`/api/v1/projects/${kam.project}/board`)
    const state = (await board.json()).states[0].id
    const title = `Comment box ${Date.now()}`
    const made = await page.request.post(`/api/v1/projects/${kam.project}/items`, {
        data: { title, stateId: state },
        headers: { Origin: kam.url },
    })
    expect(made.status()).toBe(201)
    await page.goto(`/projects/${kam.project}`)
    await page.getByText(title, { exact: true }).click()
    const box = page.locator("form").filter({ has: page.getByRole("textbox", { name: "Comment" }) })
    await expect(box.getByRole("button", { name: "Comment" })).toBeVisible()
    return box
}

async function phone(browser: Browser) {
    const context = await browser.newContext({
        storageState: "test-results/.auth/member.json",
        viewport: { width: 390, height: 844 },
        hasTouch: true,
        isMobile: true,
    })
    return context.newPage()
}

/** How many rows of text the empty box has room for, and where its top edge is. */
const measure = (box: ReturnType<Page["locator"]>) =>
    box.getByRole("textbox", { name: "Comment" }).evaluate((text) => {
        const style = getComputedStyle(text)
        const padding = parseFloat(style.paddingTop) + parseFloat(style.paddingBottom)
        const rows = (text.getBoundingClientRect().height - padding) / parseFloat(style.lineHeight)
        return {
            rows: Math.round(rows * 10) / 10,
            top: Math.round(text.getBoundingClientRect().top),
        }
    })

test("a comment box shows three rows on a desktop, one on a phone, and stays put on focus", async ({
    as,
    browser,
}) => {
    const desktop = await as("member")
    await desktop.setViewportSize({ width: 1440, height: 900 })
    const wide = await openItem(desktop)
    const idle = await measure(wide)
    expect(idle.rows).toBe(3)
    await wide.getByRole("textbox", { name: "Comment" }).click()
    await expect(wide.getByRole("toolbar")).toBeVisible()
    expect(await measure(wide)).toEqual(idle)
    await expect(wide.getByRole("separator", { name: "Height of comment" })).toBeVisible()

    const small = await phone(browser)
    const narrow = await openItem(small)
    const one = await measure(narrow)
    expect(one.rows).toBe(1)
    await narrow.getByRole("textbox", { name: "Comment" }).tap()
    await expect(narrow.getByRole("toolbar")).toBeVisible()
    expect(await measure(narrow)).toEqual(one)
    await expect(narrow.getByRole("separator", { name: "Height of comment" })).toBeHidden()
    await small.context().close()
})
