import assert from "node:assert/strict"
import test from "node:test"
import { applyBrand, brandPalette, contrast, darkPage } from "../src/shared/lib/brand.ts"

const hex = (n) => "#" + n.toString(16).padStart(6, "0")
// An HSL colour as hex, to sweep every hue at several lightnesses and saturations.
function hsl(h, s, l) {
    const k = (n) => (n + h / 30) % 12
    const a = s * Math.min(l, 1 - l)
    const f = (n) => l - a * Math.max(-1, Math.min(k(n) - 3, 9 - k(n), 1))
    return hex(
        (Math.round(f(0) * 255) << 16) | (Math.round(f(8) * 255) << 8) | Math.round(f(4) * 255),
    )
}

test("kam's royal blue keeps its own shade in the light theme", () => {
    assert.equal(brandPalette("#2F54D8").light, "#2f54d8")
})

test("every brand colour gives both themes text at 4.5:1", () => {
    const failed = []
    for (let h = 0; h < 360; h += 5)
        for (const s of [0, 0.3, 0.7, 1])
            for (const l of [0.1, 0.3, 0.5, 0.7, 0.9]) {
                const seed = hsl(h, s, l)
                const p = brandPalette(seed)
                if (
                    contrast(p.light, p.lightInk) < 4.5 ||
                    contrast(p.dark, darkPage) < 4.5 ||
                    contrast(p.dark, p.darkInk) < 4.5
                )
                    failed.push(seed + " → " + p.light + " / " + p.dark)
                assert.match(p.light + p.dark + p.lightSoft + p.darkSoft, /^(#[0-9a-f]{6}){4}$/)
            }
    assert.deepEqual(failed, [])
})

test("a colour that already carries white text is kept, a light one is darkened only as needed", () => {
    assert.equal(brandPalette("#123456").light, "#123456")
    const yellow = brandPalette("#ffd400")
    assert.ok(contrast(yellow.light, "#ffffff") >= 4.5)
    assert.ok(contrast(yellow.light, "#ffffff") < 4.8)
})

test("a grey colour takes a light shade in the dark theme", () => {
    const grey = brandPalette("#777777")
    assert.ok(contrast(grey.dark, darkPage) > 10)
    assert.deepEqual(grey.clashes, [])
})

test("colours close to a state colour are named", () => {
    assert.deepEqual(brandPalette("#d92b2b").clashes, ["bad"])
    assert.deepEqual(brandPalette("#e3a008").clashes, ["warn"])
    assert.deepEqual(brandPalette("#1f9d55").clashes, ["ok"])
    assert.deepEqual(brandPalette("#2f54d8").clashes, [])
    assert.equal(brandPalette("blue"), null)
})

test("the accent is set on the page and cleared again", () => {
    const set = new Map()
    const root = {
        dataset: {},
        style: { setProperty: (k, v) => set.set(k, v), removeProperty: (k) => set.delete(k) },
    }
    applyBrand("#2f54d8", root)
    assert.equal(set.get("--k-accent-light"), "#2f54d8")
    assert.equal(set.get("--k-accent-dark-ink"), darkPage)
    assert.equal(root.dataset.accent, "")
    applyBrand(null, root)
    assert.equal(set.size, 0)
    assert.equal("accent" in root.dataset, false)
})
