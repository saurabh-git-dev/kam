import { describe, expect, it } from "vitest"
import { maxSvg, safeSvg } from "./safeSvg"

const svg = (inside: string) => `<svg xmlns="http://www.w3.org/2000/svg">${inside}</svg>`
const times = (n: number, part: (i: number) => string) =>
    Array.from({ length: n }, (_, i) => part(i)).join("")

describe("a hostile SVG file is refused", () => {
    it.each([
        [
            "an entity bomb",
            '<!DOCTYPE svg [<!ENTITY a "aaaa"><!ENTITY b "&a;&a;&a;">]>' + svg("<text>&b;</text>"),
        ],
        ["a type from elsewhere", '<!doctype svg SYSTEM "https://evil.example/x.dtd">' + svg("")],
        ["an entity alone", svg("<!entity x 'y'>")],
        ["an HTML page", "<html><body><script>alert(1)</script></body></html>"],
        ["an svg without its namespace", "<svg><rect/></svg>"],
        ["an svg of another namespace", '<svg xmlns="http://www.w3.org/1999/xhtml"/>'],
        ["another root", '<g xmlns="http://www.w3.org/2000/svg"/>'],
        ["broken XML", svg("<g>")],
        ["HTML that is not XML", svg("<rect onload=alert(1)>")],
        ["no text", ""],
        ["too much text", svg("<desc>" + "a".repeat(maxSvg) + "</desc>")],
        ["too much text in fewer letters", svg("<desc>" + "€".repeat(maxSvg / 3) + "</desc>")],
        ["too many elements", svg("<g/>".repeat(50_001))],
        ["elements nested too deeply", svg("<g>".repeat(101) + "</g>".repeat(101))],
        [
            "parts that multiply",
            svg(times(10, (i) => `<g id="a${i + 1}">${`<use href="#a${i}"/>`.repeat(10)}</g>`)),
        ],
        [
            "patterns that multiply",
            svg(
                times(
                    9,
                    (i) =>
                        `<pattern id="a${i + 1}">${`<rect fill="url(#a${i})"/>`.repeat(10)}</pattern>`,
                ),
            ),
        ],
        [
            "filters that take long to draw",
            svg(
                '<filter id="f"><feGaussianBlur stdDeviation="999"/></filter>' +
                    '<rect filter="url(#f)"/>'.repeat(100),
            ),
        ],
        ["noise without end", svg('<filter><feTurbulence numOctaves="999"/></filter>')],
        [
            "markers around markers",
            svg(
                times(
                    8,
                    (i) =>
                        `<g marker-mid="url(#m${i - 1})"><marker id="m${i}"><path d="M0 0h1h1h1"/></marker></g>`,
                ),
            ),
        ],
        [
            "markers in markers",
            svg(
                times(
                    8,
                    (i) =>
                        `<marker id="m${i}"><path marker-mid="url(#m${i - 1})" d="M0 0h1h1"/></marker>`,
                ),
            ),
        ],
        [
            "filter steps that read one twice",
            svg(
                `<filter>${times(30, (i) => `<feBlend in="r${i - 1}" in2="r${i - 1}" result="r${i}"/>`)}</filter>`,
            ),
        ],
        [
            "filter steps that read the one before twice without saying so",
            svg(`<filter>${"<feComposite/>".repeat(30)}</filter>`),
        ],
        [
            "filter steps that read an unknown name twice",
            svg(`<filter>${'<feBlend in="SourceX" in2="SourceX"/>'.repeat(30)}</filter>`),
        ],
        [
            "markers around masks",
            svg(
                times(
                    4,
                    (i) =>
                        `<g marker-mid="url(#m${i - 1})"><mask id="k${i}"><path d="M0 0h1h1"/></mask></g>` +
                        `<marker id="m${i}"><rect mask="url(#k${i})"/></marker>`,
                ),
            ),
        ],
        [
            "dashes around a mask",
            svg('<g stroke-dasharray=".02"><mask id="k"><path d="M0 0h9"/></mask></g>'),
        ],
        [
            "dashes that go back without a number",
            svg(`<path stroke-dasharray="1" d="M2000 0${"L0 9z".repeat(2400)}"/>`),
        ],
        [
            "dashes without end",
            svg('<path stroke-dasharray=".0006" d="M0 0C300 900 600 0 9 99"/>'.repeat(50)),
        ],
        ["dashes in a hidden unit", svg('<path stroke-dasharray=".1em" d="M0 0h9"/>')],
        [
            "a long text shown often",
            svg(`<text id="t">${"a".repeat(10_000)}</text>` + '<use href="#t"/>'.repeat(100)),
        ],
        [
            "a gradient of many colours",
            svg(`<radialGradient>${"<stop/>".repeat(1001)}</radialGradient>`),
        ],
        ["many attributes", svg(`<g ${times(201, (i) => `a${i}="" `)}/>`)],
        ["a part that shows itself", svg('<g id="a"><use href="#a"/></g>')],
        ["a mask in a circle", svg('<mask id="a" mask="url(#b)"/><mask id="b" mask="url(#a)"/>')],
        ["a long chain", svg(times(300, (i) => `<use id="a${i}" href="#a${i + 1}"/>`))],
        [
            "styles that multiply",
            svg(`<style>g{font-family:${"a".repeat(1000)}}</style>` + "<g/>".repeat(20_000)),
        ],
    ])("%s", (_, text) => {
        expect(() => safeSvg(text)).toThrow()
    })
})

it("reads a file that is made to be slow in time", () => {
    const began = performance.now()
    safeSvg(svg(`<style>${"a,".repeat(50_000)}a{${"}".repeat(50_000)}</style>`))
    safeSvg(svg("<style>".repeat(90) + "a{}".repeat(50_000) + "</style>".repeat(90)))
    expect(() =>
        safeSvg(svg(`<g fill="${"url(#x)".repeat(20_000)}">${"<marker/>".repeat(20_000)}</g>`)),
    ).not.toThrow()
    expect(performance.now() - began).toBeLessThan(5_000)
})
