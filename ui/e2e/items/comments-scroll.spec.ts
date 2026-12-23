import type { Page } from "@playwright/test"
import { expect, test } from "../fixtures"
import { givePictures, longThread, slowComments, tall, withPicture, type Thread } from "./threads"

// Each writes a long discussion first, and unread comments are only told every few seconds.
test.setTimeout(90_000)

type Options = Parameters<typeof longThread>[2]

async function open(
    as: (who: "admin" | "member") => Promise<Page>,
    options: Options = {},
    before?: (page: Page) => Promise<void>,
) {
    const admin = await as("admin")
    const page = await as("member")
    const thread = await longThread(admin.request, page.request, options)
    await givePictures(page)
    await before?.(page)
    return { page, thread, list: page.getByRole("tabpanel", { name: "Comments" }) }
}

async function openFromBoard(page: Page, { key, title }: Thread) {
    await page.goto("/projects/" + key.split("-")[0])
    await page.getByText(title, { exact: true }).click()
    await expect(page.locator("[id^=comment-]").first()).toBeAttached()
}

/** Where a comment is in the list's view, and how far the list is from its end. */
const placeOf = (page: Page, id: number) =>
    page.evaluate((one) => {
        const line = document.getElementById("comment-" + one)
        const list = document.querySelector("[role=tabpanel]:has([id^=comment-])")!
        const view = list.getBoundingClientRect()
        const at = line?.getBoundingClientRect()
        return {
            top: at ? Math.round(at.top - view.top) : null,
            height: at ? Math.round(at.height) : 0,
            view: list.clientHeight,
            below: Math.round(list.scrollHeight - list.scrollTop - list.clientHeight),
            first: [...list.querySelectorAll("[id^=comment-]")].find(
                (each) => each.getBoundingClientRect().bottom > view.top + 1,
            )?.id,
        }
    }, id)

/** What the list shows once nothing in it moves any more. */
async function settled(page: Page, id: number) {
    let last = ""
    let same = 0
    await expect
        .poll(
            async () => {
                const now = JSON.stringify(await placeOf(page, id))
                same = now === last ? same + 1 : 0
                last = now
                return same
            },
            { intervals: [300], timeout: 20_000 },
        )
        .toBeGreaterThan(5)
    return placeOf(page, id)
}

async function startsInView(page: Page, id: number) {
    const place = await settled(page, id)
    expect(place.top, JSON.stringify(place)).not.toBeNull()
    expect(place.top!, JSON.stringify(place)).toBeGreaterThanOrEqual(0)
    // At the top, or as near to it as the end of the list lets it be.
    if (place.below > 4) expect(place.top!, JSON.stringify(place)).toBeLessThan(60)
    else expect(place.top!, JSON.stringify(place)).toBeLessThan(place.view - 40)
}

async function wheel(page: Page, by: number) {
    const box = (await page.getByRole("tabpanel", { name: "Comments" }).boundingBox())!
    await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2)
    await page.mouse.wheel(0, by)
    await page.waitForTimeout(600)
}

test.describe("Opening an item with a long discussion", () => {
    test("shows the first unread comment at the top, under a line", async ({ as }) => {
        const { page, thread } = await open(as, { unread: 12 })
        await openFromBoard(page, thread)
        const first = thread.ids.at(-12)!
        await startsInView(page, first)
        await expect(page.locator(`[data-new-line] + #comment-${first}`)).toBeVisible()
    })

    test("shows a tall unread comment from its start", async ({ as }) => {
        const { page, thread } = await open(as, { unread: 3, firstUnread: tall })
        await openFromBoard(page, thread)
        await startsInView(page, thread.ids.at(-3)!)
    })

    test("reads older pages for the first unread comment", async ({ as }) => {
        const { page, thread } = await open(as, { count: 70, unread: 55 })
        await openFromBoard(page, thread)
        await expect(page.locator("#comment-" + thread.ids.at(-55))).toBeAttached()
        await startsInView(page, thread.ids.at(-55)!)
    })

    test("from the inbox shows the first of several unread comments", async ({ as }) => {
        const { page, thread } = await open(as, { unread: 5 })
        await page.goto("/inbox")
        await page.locator(`a[href*="item=${thread.key}&"]`).first().click()
        await expect(page.locator("#comment-" + thread.ids.at(-5))).toBeAttached()
        await startsInView(page, thread.ids.at(-5)!)
    })

    test("shows the newest comment when all are read", async ({ as }) => {
        const { page, thread } = await open(as)
        await openFromBoard(page, thread)
        expect((await settled(page, thread.ids.at(-1)!)).below).toBeLessThanOrEqual(4)
    })

    test("through a link holds that comment, also one on an older page", async ({ as }) => {
        const { page, thread } = await open(as)
        const old = thread.ids[4]
        await page.goto(`/projects/${thread.key.split("-")[0]}?item=${thread.key}#comment-${old}`)
        await expect(page.locator("#comment-" + old)).toBeAttached()
        const place = await settled(page, old)
        expect(place.top!, JSON.stringify(place)).toBeGreaterThanOrEqual(0)
        expect(place.top!, JSON.stringify(place)).toBeLessThan(place.view)
    })
})

test.describe("While an item is open", () => {
    test("a comment is followed at the end, also when it loads slowly", async ({ as }) => {
        const { page, thread } = await open(as, {}, (one) => slowComments(one, 1500))
        await openFromBoard(page, thread)
        await settled(page, thread.ids.at(-1)!)
        await wheel(page, -400)
        await wheel(page, 4000)
        const id = await thread.post("Just arrived.")
        await expect(page.locator("#comment-" + id)).toBeAttached({ timeout: 15_000 })
        expect((await settled(page, id)).below).toBeLessThanOrEqual(4)
    })

    test("a tall comment and one with a picture show from their start", async ({ as }) => {
        const { page, thread } = await open(as)
        await openFromBoard(page, thread)
        await settled(page, thread.ids.at(-1)!)
        const id = await thread.post(withPicture())
        await expect(page.locator("#comment-" + id)).toBeAttached()
        await startsInView(page, id)
        await wheel(page, 4000)
        const next = await thread.post(tall)
        await expect(page.locator("#comment-" + next)).toBeAttached()
        await startsInView(page, next)
    })

    test("a reader who scrolled up keeps their place and is told", async ({ as }) => {
        const { page, thread } = await open(as)
        await openFromBoard(page, thread)
        await settled(page, thread.ids.at(-1)!)
        for (let i = 0; i < 3; i++) await wheel(page, -700)
        const before = await settled(page, thread.ids.at(-1)!)
        const id = await thread.post("Just arrived.")
        const told = page.getByRole("button", { name: "1 new comment" })
        await expect(told).toBeVisible()
        expect((await settled(page, id)).first).toBe(before.first)
        await told.click()
        await expect(told).toBeHidden()
        await startsInView(page, id)
    })

    test("the person's own comment shows at the end", async ({ as }) => {
        const { page, thread } = await open(as)
        await openFromBoard(page, thread)
        await settled(page, thread.ids.at(-1)!)
        await wheel(page, -1500)
        await page.getByRole("textbox", { name: "Comment" }).last().click()
        await page.keyboard.type("Mine, just sent.")
        await page.getByRole("button", { name: "Comment", exact: true }).last().click()
        await expect(page.getByText("Mine, just sent.")).toBeVisible()
        expect((await settled(page, thread.ids.at(-1)!)).below).toBeLessThanOrEqual(4)
    })
})
