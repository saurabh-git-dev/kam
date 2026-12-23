import { checkCost } from "./svgCost"
import { cssRules } from "./svgStyles"

/** The file is refused. Any other error means that it could not be read. */
export class UnsafeSvg extends Error {}

export const maxSvg = 2 * 1024 * 1024
const maxElements = 50_000
const maxDepth = 100
const maxAttributes = 200
/** Styles are written on every element they apply to, so a small file could otherwise become a huge picture. */
const maxWritten = 4 * maxSvg

const svgSpace = "http://www.w3.org/2000/svg"
const xlinkSpace = "http://www.w3.org/1999/xlink"
const words = (text: string) => new Set(text.trim().split(/\s+/))

// Left out on purpose: script, foreignObject, a, image, feImage, style and every animation, and feMorphology,
// feConvolveMatrix, pathLength, vector-effect and the filter functions, which make a small picture very slow to draw.
const elements = words(`
    svg g defs symbol use switch title desc
    path rect circle ellipse line polyline polygon
    text tspan textPath
    linearGradient radialGradient stop pattern clipPath mask marker
    filter feBlend feColorMatrix feComponentTransfer feComposite feDiffuseLighting
    feDisplacementMap feDistantLight feDropShadow feFlood feFuncA feFuncB feFuncG feFuncR feGaussianBlur feMerge
    feMergeNode feOffset fePointLight feSpecularLighting feSpotLight feTile feTurbulence`)
const withText = words("text tspan textPath title desc")
const withLink = words("use textPath linearGradient radialGradient pattern filter")

/** What can also come from a style. All of these are attributes in SVG too. */
const properties = words(`
    alignment-baseline baseline-shift clip-path clip-rule color color-interpolation color-interpolation-filters
    direction display dominant-baseline fill fill-opacity fill-rule filter flood-color flood-opacity font-family
    font-size font-stretch font-style font-variant font-weight letter-spacing lighting-color marker-end marker-mid
    marker-start mask mask-type opacity overflow paint-order shape-rendering stop-color stop-opacity stroke
    stroke-dasharray stroke-dashoffset stroke-linecap stroke-linejoin stroke-miterlimit stroke-opacity stroke-width
    text-anchor text-decoration text-rendering transform-origin unicode-bidi visibility word-spacing
    writing-mode`)
const attributes = words(`
    id x y x1 y1 x2 y2 cx cy r rx ry fx fy fr dx dy width height d points rotate textLength lengthAdjust
    startOffset method spacing side transform viewBox preserveAspectRatio version offset
    gradientUnits gradientTransform spreadMethod patternUnits patternContentUnits patternTransform clipPathUnits
    maskUnits maskContentUnits markerUnits markerWidth markerHeight refX refY orient
    filterUnits primitiveUnits in in2 result mode type values tableValues slope intercept amplitude exponent operator
    k1 k2 k3 k4 edgeMode surfaceScale diffuseConstant
    specularConstant specularExponent limitingConeAngle pointsAtX pointsAtY pointsAtZ z azimuth elevation scale
    xChannelSelector yChannelSelector stdDeviation radius baseFrequency numOctaves seed stitchTiles`)
const functions = words(`
    rgb rgba hsl hsla hwb lab lch oklab oklch
    matrix translate scale rotate skewx skewy`)

/**
 * Whether a value can only name colours, numbers and parts of this same picture. A % in the name of a part is
 * refused, because the browser would decode it and find another part than checkCost does.
 */
function safeValue(value: string) {
    // CSS reads escapes and comments, so either could hide a url() from the check below.
    if (/[\\@<>{};]|\/\*/.test(value)) return false
    // checkCost would not see a mask or filter that is taken from the element around.
    if (value.trim().toLowerCase() === "inherit") return false
    const rest = value.replace(/url\([ \t\r\n]*(["']?)#[^\s"'()%]+\1[ \t\r\n]*\)/gi, " ")
    return rest
        .split("(")
        .slice(0, -1)
        .every((before) => {
            const name = before
                .trimEnd()
                .slice(-20)
                .split(/[\s,)]/)
                .at(-1)!
            return functions.has(name.toLowerCase())
        })
}

function read(text: string) {
    if (new TextEncoder().encode(text).length > maxSvg)
        throw new UnsafeSvg("This picture is too large.")
    // Entities can multiply a small text without end, and a type can name a file to load.
    if (/<!(DOCTYPE|ENTITY)/i.test(text))
        throw new UnsafeSvg("A picture may not declare its own type.")
    const doc = new DOMParser().parseFromString(text, "image/svg+xml")
    const root = doc.documentElement
    if (
        doc.doctype ||
        doc.getElementsByTagNameNS("*", "parsererror").length ||
        root.namespaceURI !== svgSpace ||
        root.localName !== "svg"
    )
        throw new UnsafeSvg("This is not an SVG picture.")
    return doc
}

/** Builds the picture again from the parts that are known to only draw. */
function rebuild(doc: Document) {
    const styles = cssRules(
        [...doc.getElementsByTagNameNS(svgSpace, "style")]
            // Not textContent: a style in a style would be read again and again.
            .flatMap((one) => [...one.childNodes])
            .map((node) => (node instanceof CharacterData ? node.data : ""))
            .join("\n"),
        (name, value) => properties.has(name) && safeValue(value),
    )
    const clean = document.implementation.createDocument(svgSpace, "svg")
    let count = 0
    let written = 0

    function write(to: Element, name: string, value: string) {
        written += name.length + value.length
        if (written > maxWritten) throw new UnsafeSvg("This picture is too large.")
        to.setAttribute(name, value)
    }

    function fill(from: Element, to: Element, depth: number) {
        if (++count > maxElements || depth > maxDepth)
            throw new UnsafeSvg("This picture is too complex.")
        // Browsers take very long to go through very many.
        if (from.attributes.length > maxAttributes)
            throw new UnsafeSvg("This picture is too complex.")
        for (const { namespaceURI, localName, value } of from.attributes) {
            const known = attributes.has(localName) || properties.has(localName)
            if (namespaceURI === null && known && safeValue(value)) write(to, localName, value)
            const link = localName === "href" && (!namespaceURI || namespaceURI === xlinkSpace)
            if (link && withLink.has(to.localName) && /^#[^\s#%]+$/.test(value))
                write(to, "href", value)
        }
        for (const { name, value } of styles(from)) write(to, name, value)

        for (const node of from.childNodes) {
            if (node instanceof CharacterData && withText.has(to.localName)) {
                const isText =
                    node.nodeType === Node.TEXT_NODE || node.nodeType === Node.CDATA_SECTION_NODE
                if (isText) to.append(clean.createTextNode(node.data))
            }
            if (!(node instanceof Element)) continue
            if (node.namespaceURI !== svgSpace || !elements.has(node.localName)) continue
            const child = clean.createElementNS(svgSpace, node.localName)
            to.append(child)
            fill(node, child, depth + 1)
            // A filter without steps hides what it is on, and a missing one does nothing.
            if (child.localName === "filter" && !child.childElementCount) child.remove()
        }
    }

    fill(doc.documentElement, clean.documentElement, 1)
    return clean.documentElement
}

/**
 * Turns the text of an SVG file into the address of a picture that can only draw, for an <img>. Anyone can attach a
 * file, so the text is hostile until proven otherwise: only known elements, attributes and values are kept, and a
 * file that is not clearly a picture is refused with an error.
 */
export function safeSvg(text: string): string {
    const picture = rebuild(read(text))
    try {
        checkCost(picture)
    } catch (error) {
        throw new UnsafeSvg("This picture is too complex.", { cause: error })
    }
    // Never a blob: address. It would belong to kam's own site, so the picture, opened in a tab, would act as kam.
    return (
        "data:image/svg+xml;charset=utf-8," +
        encodeURIComponent(new XMLSerializer().serializeToString(picture))
    )
}
