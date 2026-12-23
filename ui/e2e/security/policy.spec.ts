import { expect, test } from "../fixtures"

test("a script put into a page doesn't run", async ({ as }) => {
    const page = await as("member")
    const answer = await page.goto("/projects")
    expect(answer?.headers()["content-security-policy"]).toContain("script-src 'self';")
    await expect(page.getByRole("link", { name: "Projects" })).toBeVisible()
    const ran = await page.evaluate(async () => {
        const seen: string[] = []
        const blocked: string[] = []
        document.addEventListener("securitypolicyviolation", (event) =>
            blocked.push(event.effectiveDirective),
        )
        document.addEventListener("ran", (event) => seen.push((event as CustomEvent).detail))
        const script = document.createElement("script")
        script.textContent = `document.dispatchEvent(new CustomEvent("ran", { detail: "script" }))`
        const picture = document.createElement("div")
        picture.innerHTML = `<img src="data:," onerror="document.dispatchEvent(new CustomEvent('ran', { detail: 'handler' }))">`
        document.body.append(script, picture)
        await new Promise((resolve) => setTimeout(resolve, 500))
        return { seen, blocked: blocked.toSorted() }
    })
    expect(ran).toEqual({ seen: [], blocked: ["script-src-attr", "script-src-elem"] })
})
