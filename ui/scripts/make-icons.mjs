// Draws kam's icons in public/ from the flat mark: node scripts/make-icons.mjs (from ui/, after pnpm install).
// The SVGs come straight from the mark; the PNGs and the ICO are pictures of them, taken with Playwright's Chromium.
import { chromium } from "@playwright/test"
import { readFileSync, writeFileSync } from "node:fs"
import { fileURLToPath } from "node:url"
import { markSvg } from "../packages/components/src/kam-mark/paths.ts"

const publicFolder = fileURLToPath(new URL("../public/", import.meta.url))
// The mark's blue as tokens.css has it.
const tokens = readFileSync(
    new URL("../packages/components/src/tokens.css", import.meta.url),
    "utf8",
)
const colours = { body: tokens.match(/--k-mark:\s*(#[0-9a-f]+)/i)[1] }
const titled = (svg) =>
    svg.replace("<svg ", '<svg width="100" height="100" ').replace(">", "><title>kam</title>")

writeFileSync(publicFolder + "logo.svg", titled(markSvg({ colours })) + "\n")
// At 16 px the drawn eyes nearly vanish: the tab gets the cut with bolder eyes.
writeFileSync(publicFolder + "favicon.svg", titled(markSvg({ colours, bold: true })) + "\n")

const browser = await chromium.launch()
const page = await browser.newPage({ deviceScaleFactor: 1 })

/** The mark as a PNG of `size` pixels, taking `share` of the square, on white when `fill` is set. */
async function picture(size, { share = 1, fill = false, bold = false } = {}) {
    const mark = Math.round(size * share)
    await page.setViewportSize({ width: size, height: size })
    await page.setContent(
        `<body style="margin:0;display:grid;place-items:center;width:${size}px;height:${size}px;background:${fill ? "#fff" : "transparent"}">` +
            markSvg({ colours, bold }).replace("<svg ", `<svg width="${mark}" height="${mark}" `) +
            "</body>",
    )
    return page.screenshot({ omitBackground: !fill, type: "png" })
}

writeFileSync(publicFolder + "icon-512.png", await picture(512))
writeFileSync(publicFolder + "icon-192.png", await picture(192))
// Android cuts a maskable icon to a shape: the mark stays in the middle, which every shape keeps.
writeFileSync(
    publicFolder + "icon-maskable-512.png",
    await picture(512, { share: 0.6, fill: true }),
)
// Apple puts a transparent icon on black and rounds its corners.
writeFileSync(publicFolder + "apple-touch-icon.png", await picture(180, { share: 0.8, fill: true }))

// An ICO of PNGs: a header, one entry per size, then the pictures.
const sizes = [16, 32, 48]
const pngs = []
for (const size of sizes) pngs.push(await picture(size, { bold: size < 48 }))
const header = Buffer.alloc(6 + 16 * sizes.length)
header.writeUInt16LE(1, 2)
header.writeUInt16LE(sizes.length, 4)
let offset = header.length
sizes.forEach((size, i) => {
    const entry = 6 + 16 * i
    header.writeUInt8(size, entry)
    header.writeUInt8(size, entry + 1)
    header.writeUInt16LE(1, entry + 4)
    header.writeUInt16LE(32, entry + 6)
    header.writeUInt32LE(pngs[i].length, entry + 8)
    header.writeUInt32LE(offset, entry + 12)
    offset += pngs[i].length
})
writeFileSync(publicFolder + "favicon.ico", Buffer.concat([header, ...pngs]))

await browser.close()
console.log("Wrote logo.svg, favicon.svg, favicon.ico and the PNG icons in public/.")
