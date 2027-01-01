import { expect, kam, test } from "../fixtures"

const board = {
    name: "Website",
    lists: [{ id: "l1", name: "Doing", closed: false }],
    cards: [
        {
            id: "65a5e0800000000000000001",
            shortLink: "aB3dE5fG",
            shortUrl: "https://trello.com/c/aB3dE5fG",
            name: "Build the home page",
            desc: "With the new logo",
            idList: "l1",
            idMembers: ["m1"],
            labels: [{ name: "Design", color: "blue" }],
            due: "2026-02-20T11:00:00.000Z",
        },
    ],
    members: [{ id: "m1", fullName: "Ada Byron", username: "ada" }],
    checklists: [],
    actions: [],
}

test("an admin imports a file after checking what was found", async ({ as }) => {
    const page = await as("admin")
    await page.goto(`/projects/${kam.project}?section=settings&part=import`)
    await page.getByText("A file (Trello, Asana, CSV)").click()
    const upload = async (name: string, mimeType: string, content: string) => {
        await page
            .getByLabel("File", { exact: true })
            .setInputFiles({ name, mimeType, buffer: Buffer.from(content) })
        await page.getByRole("button", { name: "Find items" }).click()
    }
    await upload("board.json", "application/json", JSON.stringify(board))
    await expect(
        page.getByRole("heading", { name: "Found 1 item in Trello Website" }),
    ).toBeVisible()
    await page.getByRole("button", { name: "Status for Doing" }).click()
    await page.getByRole("button", { name: "Completed", exact: true }).click()
    await expect(page.getByRole("region", { name: "First items" })).toContainText("Completed")
    await page.getByRole("button", { name: "Import 1 item" }).click()
    await expect(page.getByText("1 item added, 0 updated")).toBeVisible()

    // A file with names kam does not know asks for its title, and is then read again.
    await upload("aufgaben.csv", "text/csv", "Aufgabe,Due\nPlanen,03/04/2026\n")
    await expect(page.getByText("Choose the column with the title first.")).toBeVisible()
    await page.getByRole("button", { name: "Column for Title" }).click()
    await page.getByRole("button", { name: "Aufgabe" }).click()
    await page.getByText("3 April (day first)").click()
    await expect(page.getByRole("heading", { name: /Found 1 item in CSV/ })).toBeVisible()
    await page.setViewportSize({ width: 390, height: 800 })
    await page.emulateMedia({ colorScheme: "dark" })
    await page.reload()
    // On a narrow page the list of settings opens over the part.
    await page
        .getByRole("complementary", { name: "Project settings" })
        .getByRole("button", { name: "Close project settings sections" })
        .click()
    await page.getByRole("button", { name: /fields are read from a column/ }).click()
    await expect(page.getByRole("button", { name: "Column for Title" })).toHaveText("Aufgabe")
    await page.getByRole("button", { name: "Import 1 item" }).click()
    await expect(page.getByText(/From CSV aufgaben.csv: 1 item added/)).toBeVisible()
})
