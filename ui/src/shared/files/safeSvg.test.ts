import { describe, expect, it } from "vitest"
import { safeSvg } from "./safeSvg"

const start = "data:image/svg+xml;charset=utf-8,"
const svg = (inside: string, attributes = "") =>
    `<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" ${attributes}>${inside}</svg>`

/** The cleaned picture. Whatever the test is about, nothing in it may run, load, link or move. */
function clean(text: string) {
    const address = safeSvg(text)
    expect(address.startsWith(start)).toBe(true)
    const written = decodeURIComponent(address.slice(start.length))
    expect(written).not.toMatch(/<[!?]/)
    const root = new DOMParser().parseFromString(written, "image/svg+xml").documentElement
    for (const one of [root, ...root.querySelectorAll("*")]) {
        expect(one.namespaceURI).toBe("http://www.w3.org/2000/svg")
        expect(one.localName).not.toMatch(
            /script|foreign|frame|object|embed|^a$|image|style|animate|^set$|audio|video|link|handler|listener/i,
        )
        for (const { name, value } of one.attributes) {
            if (name === "xmlns") continue
            expect(name).toMatch(/^[a-zA-Z][a-zA-Z0-9-]*$/)
            expect(name).not.toMatch(/^on|^style$|^class$|^src|^base$/i)
            if (name === "href") expect(value).toMatch(/^#/)
            expect(value.replace(/url\(\s*["']?#[^)]*\)/gi, "")).not.toMatch(
                /url|script:|data:|https?:|\/\/|@|\\/i,
            )
        }
    }
    return root
}
/** The names of what is left in the picture. */
const left = (text: string) => [...clean(text).querySelectorAll("*")].map((one) => one.localName)

describe("a hostile SVG file is made harmless", () => {
    it.each([
        ["a script", "<script>alert(1)</script>"],
        ["a script in CDATA", "<script><![CDATA[alert(1)]]></script>"],
        ["a script from elsewhere", '<script href="https://evil.example/x.js"/>'],
        ["a script with a prefix", '<s:script xmlns:s="http://www.w3.org/2000/svg">x</s:script>'],
        ["a script of HTML", '<h:script xmlns:h="http://www.w3.org/1999/xhtml">x</h:script>'],
        ["a script in mixed case", "<ScRiPt>alert(1)</ScRiPt>"],
        ["a script deep inside", "<unknown><g><script>x</script></g></unknown>"],
        [
            "HTML",
            '<foreignObject><body xmlns="http://www.w3.org/1999/xhtml"><iframe src="https://evil.example"/><img src="x" onerror="alert(1)"/></body></foreignObject>',
        ],
        ["a link", '<a href="https://evil.example"><rect/></a>'],
        ["a script link", '<a xlink:href="javascript:alert(1)"><rect/></a>'],
        ["a picture from elsewhere", '<image href="https://evil.example/x.png"/>'],
        ["a picture inside", '<image xlink:href="data:image/svg+xml;base64,PHN2Zy8+"/>'],
        ["a filter's picture", '<feImage href="https://evil.example/x.png"/>'],
        ["frames", '<iframe src="https://evil.example"/><object/><embed/>'],
        ["XML events", '<e:listener xmlns:e="http://www.w3.org/2001/xml-events" event="load"/>'],
        ["a handler", '<handler type="application/ecmascript">alert(1)</handler>'],
    ])("%s", (_, inside) => {
        expect(left(svg("<circle r='1'/>" + inside))).toEqual(["circle"])
    })

    it("drops everything that runs by itself", () => {
        const root = clean(
            svg('<rect onclick="alert(1)" ONLOAD="x" width="5"/>', 'onload="alert(1)" width="9"'),
        )
        expect(root.getAttributeNames().toSorted()).toEqual(["width", "xmlns"])
        expect(root.querySelector("rect")!.getAttributeNames()).toEqual(["width"])
    })

    it("drops animations, which could change a link later", () => {
        const animations = ["animate", "set", "animateTransform", "animateMotion", "animateColor"]
        const inside = animations.map((name) => `<${name} attributeName="href" to="javascript:x"/>`)
        expect(left(svg(`<use href="#a">${inside.join("")}</use>`))).toEqual(["use"])
    })

    it.each([
        "https://evil.example/x.svg#a",
        "//evil.example/x.svg#a",
        "x.svg#a",
        "javascript:alert(1)",
        " javascript:alert(1)",
        "java&#10;script:alert(1)",
        "data:image/svg+xml,&lt;svg/>#a",
        " #a",
        "#%61",
        "",
    ])("does not follow <use> to %j", (address) => {
        for (const name of ["href", "xlink:href"])
            expect(
                clean(svg(`<use ${name}="${address}"/>`))
                    .querySelector("use")!
                    .getAttributeNames(),
            ).toEqual([])
    })

    it("does not take a link with a namespace of its own or on another element", () => {
        const root = clean(svg('<use x:href="#a" xmlns:x="urn:x"/><rect href="#a"/>'))
        expect(root.innerHTML).not.toContain("href")
    })

    it.each([
        "url(https://evil.example/x)",
        "url('//evil.example/x')",
        "URL( https://evil.example/x#a )",
        "url(x.svg#a)",
        "url(#a) url(https://evil.example/x)",
        "url(#a",
        "url(#%61)",
        "url(data:image/png;base64,AAAA)",
        "u\\72l(https://evil.example/x)",
        "url/**/(https://evil.example/x)",
        "url(&#xa0;#a)",
        "image-set('https://evil.example/x' 1x)",
        "image(https://evil.example/x)",
        "src('https://evil.example/x')",
        "-webkit-image-set(url(#a) 1x)",
        "drop-shadow(1px 1px red)",
        " Inherit ",
        "var(--x)",
        "expression(alert(1))",
        "javascript:alert(1); x",
    ])("does not keep the value %s", (value) => {
        for (const inside of [
            `<rect fill="${value}"/>`,
            `<rect style="fill:${value}"/>`,
            `<style>rect{fill:${value}}</style><rect/>`,
        ])
            expect(clean(svg(inside)).querySelector("rect")!.getAttributeNames()).toEqual([])
    })

    it("reads a style sheet without what it loads", () => {
        const rect = clean(
            svg(`<style>
                @import url(https://evil.example/x.css);
                @import "https://evil.example/x.css";
                @font-face { font-family: x; src: url(https://evil.example/x.woff) }
                @media screen { .a { fill: blue } }
                .a { fill: red; background: url(https://evil.example/x); cursor: pointer }
                .a:hover, g .a { stroke: red }
                </style><rect class="a"/>`),
        ).querySelector("rect")!
        expect(rect.outerHTML).toMatch(/^<rect[^>]* fill="red"\/>$/)
        expect(rect.getAttributeNames().filter((name) => name !== "xmlns")).toEqual(["fill"])
    })

    it("drops comments, instructions and text outside of texts", () => {
        const root = clean(
            '<?xml version="1.0"?><?xml-stylesheet href="https://evil.example/x.css"?>' +
                svg("<!-- x --><?php x ?>loose<g>loose</g><text>a<!-- x -->b</text>"),
        )
        expect(root.textContent).toBe("ab")
    })

    it("keeps markup in a text as text", () => {
        const root = clean(svg("<text>&lt;script>x&lt;/script><![CDATA[<b>]]></text>"))
        expect(root.querySelector("text")!.children).toHaveLength(0)
        expect(root.textContent).toBe("<script>x</script><b>")
    })
})

describe("an ordinary SVG file", () => {
    it("may have dashed lines, arrows and shadows on many shapes", () => {
        const shadow =
            '<filter id="f"><feFlood result="a"/><feColorMatrix in="SourceAlpha" result="hard"/><feOffset dy="4"/>' +
            '<feGaussianBlur stdDeviation="2"/><feComposite in2="hard" operator="out"/><feColorMatrix type="matrix"/>' +
            '<feBlend in2="a" result="b"/><feBlend in="SourceGraphic" in2="b"/></filter>'
        const arrow = '<marker id="m"><path d="M0 0L10 5L0 10z"/></marker>'
        const line =
            '<path stroke-dasharray="4 2" marker-end="url(#m)" d="M10 200C300 400 500 600 900 700"/>'
        const text = svg(shadow + arrow + line.repeat(200) + '<g filter="url(#f)"/>'.repeat(20))
        expect(left(text)).toHaveLength(9 + 2 + 200 + 20)
    })

    it("still looks the same", () => {
        const inside =
            '<title>Logo</title><defs><linearGradient id="g" x1="0" x2="1" gradientTransform="rotate(45)">' +
            '<stop offset="0" stop-color="#f00"/><stop offset="100%" stop-color="rgb(0, 0, 255)" stop-opacity=".5"/></linearGradient>' +
            '<clipPath id="c"><circle cx="5" cy="5" r="5"/></clipPath>' +
            '<symbol id="s" viewBox="0 0 10 10"><path d="M0 0h10v10z"/></symbol>' +
            '<filter id="f"><feGaussianBlur in="SourceAlpha" stdDeviation="2"/></filter></defs>' +
            '<g clip-path="url(#c)" transform="translate(1 2) scale(2)"><rect width="10" height="10" fill="url(#g)" filter="url(#f)"/></g>' +
            '<use href="#s" x="20"/><text x="1" y="9" font-family="Arial, sans-serif">Hi <tspan font-weight="bold">you</tspan></text>'
        const text = svg(inside, 'viewBox="0 0 40 20" width="40" height="20"')
        const root = clean(text)
        const before = new DOMParser().parseFromString(text, "image/svg+xml").documentElement
        before.removeAttribute("xmlns:xlink")
        expect(root.isEqualNode(before)).toBe(true)
    })

    it("is kept from an editor, without what only the editor needs", () => {
        const text = `<?xml version="1.0" encoding="UTF-8" standalone="no"?>
            <!-- Created with Inkscape (http://www.inkscape.org/) -->
            <svg width="9mm" height="9mm" viewBox="0 0 9 9" version="1.1" id="svg5" inkscape:version="1.2"
                xmlns:inkscape="http://www.inkscape.org/namespaces/inkscape"
                xmlns:sodipodi="http://sodipodi.sourceforge.net/DTD/sodipodi-0.dtd"
                xmlns:xlink="http://www.w3.org/1999/xlink" xmlns="http://www.w3.org/2000/svg">
            <sodipodi:namedview id="n" pagecolor="#fff"/><metadata><rdf:RDF xmlns:rdf="urn:rdf"/></metadata>
            <g inkscape:label="Layer 1" id="layer1"><rect style="fill:#1b1b1b;stroke-width:0.26;-inkscape-stroke:none" width="9" height="9"/></g>
            </svg>`
        expect(left(text)).toEqual(["g", "rect"])
        expect(clean(text).querySelector("rect")!.getAttribute("fill")).toBe("#1b1b1b")
    })

    it("keeps old links inside the picture", () => {
        const use = clean(svg('<use xlink:href="#a"/>')).querySelector("use")!
        expect(use.getAttribute("href")).toBe("#a")
    })

    it("gives each element the style that wins", () => {
        const root = clean(
            svg(`<style>/* } */ * { opacity: .5 } rect, .none { fill: red } .a { fill: green } .b { fill: blue; stroke: red !important }
                #i { fill: url("#g") }</style>
                <rect fill="black"/><rect class="b a"/><rect class="a" style="FILL: pink; stroke: blue"/><rect id="i" class="b" style="stroke: blue"/>`),
        )
        const rects = [...root.querySelectorAll("rect")]
        expect(rects.map((one) => one.getAttribute("fill"))).toEqual([
            "red",
            "blue",
            "pink",
            'url("#g")',
        ])
        expect(rects.map((one) => one.getAttribute("stroke"))).toEqual([null, "red", "blue", "red"])
        expect(rects.every((one) => one.getAttribute("opacity") === ".5")).toBe(true)
    })

    it("shows a shape whose filter had only steps that are left out", () => {
        const text = svg(
            '<filter id="f"><feMorphology radius="9"/></filter><rect filter="url(#f)"/>',
        )
        expect(left(text)).toEqual(["rect"])
    })

    it("may use letters of any language in its text", () => {
        expect(clean(svg("<text>Grüße 日本 🎉 &amp; 100%</text>")).textContent).toBe(
            "Grüße 日本 🎉 & 100%",
        )
    })
})
