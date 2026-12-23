import { fileURLToPath } from "node:url"
import { defineConfig } from "vite"
import react from "@vitejs/plugin-react"
import tailwind from "@tailwindcss/vite"
import { drawingFonts } from "./src/shared/editor/blocks/drawingFonts.mjs"
import { productName } from "./src/shared/lib/product"

// What a phone or a desktop shows when the web app is installed. The colours are the app's light background and the
// logo's indigo.
const manifest = JSON.stringify(
    {
        name: productName,
        short_name: productName,
        start_url: "/",
        display: "standalone",
        background_color: "#ffffff",
        theme_color: "#4338ca",
        icons: [
            { src: "/icon-192.png", sizes: "192x192", type: "image/png" },
            { src: "/icon-512.png", sizes: "512x512", type: "image/png" },
            {
                src: "/icon-maskable-512.png",
                sizes: "512x512",
                type: "image/png",
                purpose: "maskable",
            },
        ],
    },
    null,
    2,
)

export default defineConfig({
    server: {
        host: "127.0.0.1",
        port: 5180,
        strictPort: true,
        proxy: { "/api": "http://127.0.0.1:8180" },
    },
    plugins: [
        react(),
        tailwind(),
        drawingFonts(),
        // index.html names the product as %PRODUCT_NAME%, and the web manifest is written here, so the name stays in
        // src/shared/lib/product.ts.
        {
            name: "product-name",
            transformIndexHtml: (html: string) => html.replaceAll("%PRODUCT_NAME%", productName),
            configureServer(server) {
                server.middlewares.use("/site.webmanifest", (_request, response) => {
                    response.setHeader("Content-Type", "application/manifest+json")
                    response.end(manifest)
                })
            },
            generateBundle() {
                this.emitFile({ type: "asset", fileName: "site.webmanifest", source: manifest })
            },
        },
    ],
    resolve: {
        alias: [
            {
                find: /^elkjs(\/.*)?$/,
                replacement: fileURLToPath(new URL("./noElk.ts", import.meta.url)),
            },
        ],
    },
    build: {
        outDir: "../internal/platform/web/dist",
        emptyOutDir: true,
        manifest: true,
        // The Content-Security-Policy takes fonts only from files, so a small one is not written into the CSS.
        assetsInlineLimit: (file) => (/\.(woff2?|ttf)$/.test(file) ? false : undefined),
    },
})
