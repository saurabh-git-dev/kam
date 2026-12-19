// The developer docs show Scalar with everything hosted by Scalar off (ATL-225).
import assert from "node:assert/strict"
import test from "node:test"
import { readFileSync } from "node:fs"
import { scalarConfig } from "../src/features/docs/scalarConfig.ts"

test("Nothing of Scalar's hosted service is on", () => {
    const config = scalarConfig("https://kam.example.test", true)
    assert.equal(config.showDeveloperTools, "never") // also the "Deploy your API" offer
    assert.equal(config.showToolbar, "never")
    assert.equal(config.telemetry, false)
    assert.equal(config.agent.disabled, true)
    assert.equal(config.mcp.disabled, true)
    assert.equal(config.hideClientButton, true)
    assert.equal(config.withDefaultFonts, false)
    assert.equal("proxyUrl" in config, false)
    assert.deepEqual(config.servers, [{ url: "https://kam.example.test" }])
})

test("The reference follows kam's theme", () => {
    assert.equal(scalarConfig("", true).forceDarkModeState, "dark")
    assert.equal(scalarConfig("", false).forceDarkModeState, "light")
})

test("Scalar's styles are only on the page while the docs are open", () => {
    const page = readFileSync(new URL("../src/features/docs/ApiDocs.tsx", import.meta.url), "utf8")
    assert.match(page, /style\.css\?inline/)
    for (const file of ["app/Workspace.tsx", "features/docs/ApiDocs.tsx"]) {
        const text = readFileSync(new URL("../src/" + file, import.meta.url), "utf8")
        assert.doesNotMatch(text, /import\s+["']@scalar\/api-reference-react\/style\.css["']/)
    }
})
