import { test as base, expect, type Page } from "@playwright/test"
import { kam } from "../playwright.config"

export { kam, expect }

type Person = keyof typeof kam.people

// as opens a page signed in as one of the seeded people, and fails the test on any error in the browser console.
export const test = base.extend<{ as: (who: Person) => Promise<Page> }>({
    as: async ({ browser }, use) => {
        const pages: Page[] = []
        const errors: string[] = []
        await use(async (who) => {
            const context = await browser.newContext({
                storageState: `test-results/.auth/${who}.json`,
            })
            const page = await context.newPage()
            page.on("pageerror", (error) => errors.push(`${who}: ${error.message}`))
            pages.push(page)
            return page
        })
        for (const page of pages) await page.context().close()
        expect(errors, "errors in the browser").toEqual([])
    },
})
