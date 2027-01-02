import type { Browser, Page } from "@playwright/test"
import { kam, expect, test } from "../fixtures"

// Every dialog scrolls in one place, fits the part of the screen you can see and keeps its header, footer and focus,
// on a desktop, a short window, a tablet held both ways, a phone, and a phone and a tablet with the keyboard open.
const screens = [
    { name: "desktop", width: 1440, height: 900 },
    { name: "short window", width: 1024, height: 600, touch: true },
    { name: "tablet", width: 820, height: 1180, touch: true },
    { name: "tablet turned", width: 1180, height: 820, touch: true },
    { name: "phone", width: 390, height: 844, touch: true, phone: true },
    { name: "phone with keyboard", width: 390, height: 500, touch: true, phone: true },
    // A tablet's keyboard covers the lower half: the visible part shrinks while the page keeps its size.
    {
        name: "tablet turned with its keyboard",
        width: 1180,
        height: 820,
        touch: true,
        keyboard: 420,
    },
]

type Screen = (typeof screens)[number]

async function open(browser: Browser, screen: Screen) {
    const context = await browser.newContext({
        storageState: "test-results/.auth/admin.json",
        viewport: { width: screen.width, height: screen.height },
        hasTouch: !!screen.touch,
        isMobile: !!screen.phone,
    })
    if (screen.keyboard)
        await context.addInitScript((keyboard) => {
            const viewport = Object.getPrototypeOf(window.visualViewport)
            const height = Object.getOwnPropertyDescriptor(viewport, "height")!.get!
            Object.defineProperty(viewport, "height", {
                get() {
                    return height.call(this) - keyboard
                },
            })
        }, screen.keyboard)
    const page = await context.newPage()
    const errors: string[] = []
    page.on("pageerror", (error) => errors.push(error.message))
    return { page, errors, done: () => context.close() }
}

// Any open dialog, however it is built, but not the item panel, which is a sheet.
const openDialog =
    ":is([role=dialog], [role=alertdialog])[data-open]:not([data-item-sheet]), dialog[open]"

/** What is wrong with the open dialog on top, as a list of findings. */
async function problems(page: Page) {
    await page.locator(openDialog).last().waitFor()
    // Let the opening animation end, so what is measured is where the dialog rests.
    await page.waitForTimeout(400)
    return page.evaluate((selector) => {
        const frame = [...document.querySelectorAll<HTMLElement>(selector)].pop()!
        const found: string[] = []
        // oxlint-disable-next-line unicorn/consistent-function-scoping -- it runs in the page, so it is written here
        const scrolls = (one: Element) =>
            /(auto|scroll)/.test(getComputedStyle(one).overflowY) &&
            one.scrollHeight > one.clientHeight + 1
        const scrolling = [frame, ...frame.querySelectorAll("*")].filter(scrolls)
        // Side by side panes of one body may each scroll; nothing may scroll inside what scrolls.
        const nested = scrolling.filter((one) =>
            scrolling.some((other) => other !== one && other.contains(one)),
        )
        const unpaned = scrolling.filter((one) => !one.hasAttribute("data-dialog-pane"))
        if (nested.length || unpaned.length > 1)
            found.push(
                "scrolls in " +
                    scrolling.map((one) => one.getAttribute("data-slot") ?? one.tagName),
            )
        const box = frame.getBoundingClientRect()
        const screen = window.visualViewport!
        if (box.top < screen.offsetTop - 1 || box.bottom > screen.offsetTop + screen.height + 1)
            found.push(`runs past the screen: ${Math.round(box.top)}..${Math.round(box.bottom)}`)
        for (const slot of ["dialog-header", "dialog-footer"]) {
            const part = frame.querySelector(`[data-slot=${slot}]`)?.getBoundingClientRect()
            if (part && part.height && (part.top < box.top - 1 || part.bottom > box.bottom + 1))
                found.push(slot + " is out of view")
        }
        if (!frame.contains(document.activeElement)) found.push("focus is outside the dialog")
        return found
    }, openDialog)
}

async function newItem(page: Page) {
    const board = await page.request.get(`/api/v1/projects/${kam.project}/board`)
    const stateId = (await board.json()).states[0].id
    const made = await page.request.post(`/api/v1/projects/${kam.project}/items`, {
        data: { title: `Dialogs ${Date.now()}`, stateId },
        headers: { Origin: kam.url },
    })
    const { number } = await made.json()
    await page.goto(`/projects/${kam.project}?item=${kam.project}-${number}`)
    await page.locator("[data-item-sheet]").waitFor()
}

/** Presses a button of the item panel, opening its section first when the button is inside. */
async function inPanel(page: Page, name: string, section: RegExp) {
    const button = page.getByRole("button", { name, exact: true }).first()
    if (!(await button.isVisible()))
        await page.getByRole("button", { name: section }).first().click()
    await button.click({ force: true })
}

const dialogs: Record<string, (page: Page) => Promise<void>> = {
    "new reminder, each step": async (page) => {
        await page.goto("/reminders")
        await page.getByRole("button", { name: "New reminder" }).first().click()
        for (const step of ["What", "When", "Where"]) {
            expect(await problems(page), step).toEqual([])
            if (step === "What") {
                await page.getByLabel("Title").fill("Check")
                await page.getByLabel("Text").fill("Hello")
            }
            if (step !== "Where") await page.getByRole("button", { name: "Next" }).click()
        }
    },
    "command menu": async (page) => {
        await page.goto(`/projects/${kam.project}`)
        await page.getByRole("button", { name: "Project commands" }).click()
        await page.keyboard.type("e")
        expect(await problems(page)).toEqual([])
    },
    "a person": async (page) => {
        await page.goto("/settings/people")
        await page.getByText(kam.people.member).first().click()
        expect(await problems(page)).toEqual([])
    },
    "add a service": async (page) => {
        await page.goto("/settings/pilot?view=services")
        await page.getByRole("button", { name: "Add service" }).first().click()
        expect(await problems(page)).toEqual([])
    },
    "new work item": async (page) => {
        await page.goto(`/projects/${kam.project}`)
        await page.getByRole("button", { name: "New item" }).first().click()
        expect(await problems(page)).toEqual([])
    },
    "the item panel's dialogs": async (page) => {
        for (const [name, section] of [
            ["Add relation", /^Relations/],
            ["Link existing", /^Sub-items/],
            ["Add sub-item", /^Sub-items/],
        ] as const) {
            await newItem(page)
            await inPanel(page, name, section)
            expect(await problems(page), name).toEqual([])
        }
    },
}

for (const screen of screens)
    test.describe(`on a ${screen.name}, ${screen.width}×${screen.height}`, () => {
        for (const [name, run] of Object.entries(dialogs))
            test(`${name} scrolls once and stays in view`, async ({ browser }) => {
                // On a phone the item panel lays its sections out in another way, without these buttons.
                test.skip(!!screen.phone && name === "the item panel's dialogs")
                const { page, errors, done } = await open(browser, screen)
                await run(page)
                expect(errors, "errors in the browser").toEqual([])
                await done()
            })
    })

// The item panel is a sheet, not a dialog: the frame must leave it full height at the right edge.
for (const screen of screens.slice(0, 5))
    test(`the item panel keeps its place on a ${screen.name}`, async ({ browser }) => {
        const { page, done } = await open(browser, screen)
        await newItem(page)
        // Let it finish sliding in.
        await page.waitForTimeout(400)
        const panel = await page.locator("[data-item-sheet]").boundingBox()
        expect(panel).not.toBeNull()
        expect(Math.round(panel!.y)).toBe(0)
        expect(Math.round(panel!.y + panel!.height)).toBe(screen.height)
        // It reaches the right edge (its border may lie just past it).
        expect(panel!.x + panel!.width).toBeGreaterThanOrEqual(screen.width - 1)
        if (screen.phone) expect(Math.abs(panel!.x)).toBeLessThanOrEqual(3)
        await done()
    })
