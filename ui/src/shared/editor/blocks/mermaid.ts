import mermaid from "mermaid"

// A diagram can name pictures and styles on other websites. Loading one would tell that website who reads the page.
const picture = /@\{[\s\S]*(\bimg\b|\\)/i
const style =
    /(^|[;\n])\s*(style|linkStyle|classDef|cssClass)\b[^\n]*(\\|\b(url|image|image-set|src|cross-fade)\s*\()/i

let count = 0
let queue: Promise<unknown> = Promise.resolve()

/** Draws a diagram as a picture. Inside a picture nothing can run, link or load, whatever the text asked for. */
export function draw(source: string, dark: boolean): Promise<string> {
    const job = queue.then(async () => {
        if (picture.test(source) || style.test(source))
            throw Error("Pictures from other websites do not work in a diagram.")
        mermaid.initialize({
            startOnLoad: false,
            securityLevel: "strict",
            suppressErrorRendering: true,
            theme: dark ? "dark" : "default",
            // Inside a picture the browser has only the fonts of the computer.
            fontFamily: "system-ui, sans-serif",
            htmlLabels: false,
            // The usual layout, elk, has a licence that kam leaves out. See noElk.ts.
            layout: "dagre",
            // What the text itself cannot change.
            secure: [
                "secure",
                "securityLevel",
                "startOnLoad",
                "maxTextSize",
                "maxEdges",
                "suppressErrorRendering",
                "htmlLabels",
                "fontFamily",
                "layout",
                "themeCSS",
            ],
        })
        const { svg } = await mermaid.render("kam-diagram-" + ++count, source)
        // Read without loading anything, and written again as the strict XML a picture needs.
        const drawn = new DOMParser().parseFromString(svg, "text/html").querySelector("svg")
        if (!drawn) throw Error("Could not draw this diagram.")
        const [, , width, height] = (drawn.getAttribute("viewBox") ?? "")
            .split(/[\s,]+/)
            .map(Number)
        if (width > 0 && height > 0) {
            drawn.setAttribute("width", String(Math.ceil(width)))
            drawn.setAttribute("height", String(Math.ceil(height)))
            drawn.style.maxWidth = ""
        }
        return (
            "data:image/svg+xml;charset=utf-8," +
            encodeURIComponent(new XMLSerializer().serializeToString(drawn))
        )
    })
    queue = job.catch(() => {})
    return job
}
