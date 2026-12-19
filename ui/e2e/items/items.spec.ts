import { kam, expect, test } from "../fixtures"

test("a member adds an item through the API and finds it on the board", async ({ as }) => {
    const page = await as("member")
    const board = await page.request.get(`/api/v1/projects/${kam.project}/board`)
    const state = (await board.json()).states[0].id
    const title = `Browser item ${Date.now()}`
    const made = await page.request.post(`/api/v1/projects/${kam.project}/items`, {
        data: { title, stateId: state },
        headers: { Origin: kam.url },
    })
    expect(made.status()).toBe(201)
    await page.goto(`/projects/${kam.project}`)
    await expect(page.getByText(title)).toBeVisible()
})
