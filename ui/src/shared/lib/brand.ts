// The workspace's accent, from one brand colour. Both themes are worked out in OKLCH, keeping the colour's hue:
//   light  the lightest shade at or below the colour's own lightness that carries white text at 4.5:1;
//   dark   calmer (chroma × 0.8) and at least L 0.70, raised until it reaches 4.5:1 on the dark page, which is also
//          the contrast of dark text on it. A grey colour takes L 0.90.
// Chroma is lowered where a shade would fall outside sRGB. kam's own marks (--k-brand) never follow the accent.

type Lch = { l: number; c: number; h: number }

/** The state colour a brand colour is close to, so a person can be told before picking it. */
export type BrandClash = "bad" | "warn" | "ok"

export type BrandPalette = {
    light: string
    lightInk: string
    lightSoft: string
    dark: string
    darkInk: string
    darkSoft: string
    hue: number
    clashes: BrandClash[]
}

const white = "#ffffff"
/** The dark theme's page, and the ink on a dark accent. */
export const darkPage = "#121214"

const toLinear = (c: number) => (c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4)
const fromLinear = (c: number) => (c <= 0.0031308 ? 12.92 * c : 1.055 * c ** (1 / 2.4) - 0.055)

function rgbOf(hex: string) {
    const match = /^#?([0-9a-f]{6})$/i.exec(hex.trim())
    if (!match) return null
    const n = parseInt(match[1], 16)
    return [(n >> 16) & 0xff, (n >> 8) & 0xff, n & 0xff].map((one) => one / 255)
}

const hexOf = (rgb: number[]) =>
    "#" +
    rgb
        .map((one) =>
            Math.round(Math.min(1, Math.max(0, one)) * 255)
                .toString(16)
                .padStart(2, "0"),
        )
        .join("")

function lchOf(rgb: number[]): Lch {
    const [r, g, b] = rgb.map(toLinear)
    const l = Math.cbrt(0.4122214708 * r + 0.5363325363 * g + 0.0514459929 * b)
    const m = Math.cbrt(0.2119034982 * r + 0.6806995451 * g + 0.1073969566 * b)
    const s = Math.cbrt(0.0883024619 * r + 0.2817188376 * g + 0.6299787005 * b)
    const a = 1.9779984951 * l - 2.428592205 * m + 0.4505937099 * s
    const bb = 0.0259040371 * l + 0.7827717662 * m - 0.808675766 * s
    const h = (Math.atan2(bb, a) * 180) / Math.PI
    return {
        l: 0.2104542553 * l + 0.793617785 * m - 0.0040720468 * s,
        c: Math.hypot(a, bb),
        h: (h + 360) % 360,
    }
}

/** Linear sRGB of a colour, possibly outside 0–1. */
function linearOf({ l: lightness, c, h }: Lch) {
    const a = c * Math.cos((h * Math.PI) / 180)
    const b = c * Math.sin((h * Math.PI) / 180)
    const l = (lightness + 0.3963377774 * a + 0.2158037573 * b) ** 3
    const m = (lightness - 0.1055613458 * a - 0.0638541728 * b) ** 3
    const s = (lightness - 0.0894841775 * a - 1.291485548 * b) ** 3
    return [
        4.0767416621 * l - 3.3077115913 * m + 0.2309699292 * s,
        -1.2684380046 * l + 2.6097574011 * m - 0.3413193965 * s,
        -0.0041960863 * l - 0.7034186147 * m + 1.707614701 * s,
    ]
}

const inside = (rgb: number[]) => rgb.every((one) => one >= -1e-4 && one <= 1 + 1e-4)

/** The colour as hex, with its chroma lowered as little as needed to fit sRGB. */
function hexAt(lch: Lch) {
    if (!inside(linearOf(lch))) {
        let [low, high] = [0, lch.c]
        for (let i = 0; i < 30; i++) {
            const mid = (low + high) / 2
            if (inside(linearOf({ ...lch, c: mid }))) low = mid
            else high = mid
        }
        lch = { ...lch, c: low }
    }
    return hexOf(linearOf(lch).map((one) => fromLinear(Math.min(1, Math.max(0, one)))))
}

function luminance(hex: string) {
    const [r, g, b] = (rgbOf(hex) ?? [0, 0, 0]).map(toLinear)
    return 0.2126 * r + 0.7152 * g + 0.0722 * b
}

/** The WCAG contrast ratio of two colours, from 1 to 21. */
export function contrast(one: string, other: string) {
    const [high, low] = [luminance(one), luminance(other)].toSorted((a, b) => b - a)
    return (high + 0.05) / (low + 0.05)
}

const enough = 4.5
const clashHues: [BrandClash, number, number][] = [
    ["bad", 0, 35],
    ["warn", 40, 95],
    ["ok", 135, 165],
]

/** Both themes' accent from one brand colour as #rrggbb, or null for anything else. */
export function brandPalette(seed: string): BrandPalette | null {
    const rgb = rgbOf(seed)
    if (!rgb) return null
    const { l, c, h } = lchOf(rgb)

    let light = hexOf(rgb)
    let lightness = l
    if (contrast(light, white) < enough) {
        // The lightest lightness below the colour's own that still carries white text.
        let [low, high] = [0, l]
        for (let i = 0; i < 40; i++) {
            const mid = (low + high) / 2
            if (contrast(hexAt({ l: mid, c, h }), white) >= enough) low = mid
            else high = mid
        }
        lightness = low
        light = hexAt({ l: lightness, c, h })
    }

    const darkChroma = c * 0.8
    let darkLightness = c < 0.03 ? 0.9 : Math.max(l, 0.7)
    let dark = hexAt({ l: darkLightness, c: darkChroma, h })
    while (contrast(dark, darkPage) < enough && darkLightness < 0.99) {
        darkLightness += 0.005
        dark = hexAt({ l: darkLightness, c: darkChroma, h })
    }

    return {
        light,
        lightInk: white,
        lightSoft: hexAt({ l: 0.955, c: Math.min(c, 0.04), h }),
        dark,
        darkInk: darkPage,
        darkSoft: hexAt({ l: 0.3, c: Math.min(darkChroma, 0.07), h }),
        hue: Math.round(h),
        clashes:
            c > 0.06
                ? clashHues.filter(([, from, to]) => h >= from && h <= to).map(([kind]) => kind)
                : [],
    }
}

const accentProperties = [
    "--k-accent-light",
    "--k-accent-light-ink",
    "--k-accent-dark",
    "--k-accent-dark-ink",
]

/** Sets the workspace's accent on the page, or clears it back to kam's blue for null or a colour that is not one. */
export function applyBrand(seed: string | null, root = document.documentElement) {
    const palette = seed ? brandPalette(seed) : null
    if (!palette) {
        for (const property of accentProperties) root.style.removeProperty(property)
        delete root.dataset.accent
        return
    }
    const values = [palette.light, palette.lightInk, palette.dark, palette.darkInk]
    accentProperties.forEach((property, i) => root.style.setProperty(property, values[i]))
    root.dataset.accent = ""
}
