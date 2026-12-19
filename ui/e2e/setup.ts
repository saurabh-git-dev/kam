import { test as setup } from "@playwright/test"
import { kam } from "../playwright.config"

// Each person signs in once through the API, and the specs start from their saved cookies.
for (const [who, email] of Object.entries(kam.people)) {
    setup(`sign in as ${who}`, async ({ request }) => {
        const answer = await request.post("/api/auth/login", {
            data: { login: email, password: kam.password },
            headers: { Origin: kam.url },
        })
        if (answer.status() !== 204)
            throw new Error(`${who} could not sign in: ${answer.status()} ${await answer.text()}`)
        await request.storageState({ path: `test-results/.auth/${who}.json` })
    })
}
