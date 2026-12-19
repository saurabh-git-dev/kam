import { readdirSync, readFileSync } from "node:fs"
import { createRequire } from "node:module"
import { dirname, join } from "node:path"

/**
 * Serves the fonts of Excalidraw from kam itself, for vite.config.ts. Excalidraw looks for them under a fixed path and
 * asks a public website when one is missing, so that address is taken out of its code too.
 *
 * @returns {import("vite").Plugin}
 */
export function drawingFonts() {
    const root = join(
        dirname(createRequire(import.meta.url).resolve("@excalidraw/excalidraw")),
        "fonts",
    )
    // Xiaolai, for handwritten Chinese, is 13 MB. Such text uses a font of the computer.
    const fonts = readdirSync(root)
        .filter((family) => family !== "Xiaolai")
        .flatMap((family) => readdirSync(join(root, family)).map((file) => family + "/" + file))
    return {
        name: "kam-drawing-fonts",
        config: () => ({ define: { "import.meta.env.DRAWING_FONTS": "true" } }),
        transform(code, id) {
            if (!id.includes("@excalidraw/excalidraw") || !code.includes("`https://esm.sh/")) return
            return {
                code: code.replaceAll("`https://esm.sh/", "`${location.origin}/excalidraw/none/"),
                map: null,
            }
        },
        generateBundle() {
            for (const font of fonts)
                this.emitFile({
                    type: "asset",
                    fileName: "excalidraw/fonts/" + font,
                    source: readFileSync(join(root, font)),
                })
        },
        configureServer(server) {
            server.middlewares.use("/excalidraw/fonts", (request, response, next) => {
                const font = (request.url ?? "").slice(1).split("?")[0]
                if (!fonts.includes(font)) return next()
                response.setHeader("Content-Type", "font/woff2")
                response.end(readFileSync(join(root, font)))
            })
        },
    }
}
