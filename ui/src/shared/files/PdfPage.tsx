/// <reference types="vite/client" />
import { useEffect, useRef, useState } from "react"
import type { PDFDocumentProxy, TextLayer } from "pdfjs-dist"
import "./pdf-page.css"

export function Pdf({
    zoom = 100,
    src,
    page = 1,
    thumbnail = false,
    className,
    onCount,
    onError,
}: {
    zoom?: number
    src: string
    page?: number
    thumbnail?: boolean
    /** For the thumbnail's canvas. */
    className?: string
    onCount: (n: number) => void
    onError: () => void
}) {
    const textContainer = useRef<HTMLDivElement>(null)
    const canvas = useRef<HTMLCanvasElement>(null)
    const [doc, setDoc] = useState<PDFDocumentProxy>()
    const callbacks = useRef({ onCount, onError })
    useEffect(() => {
        callbacks.current = { onCount, onError }
    })
    useEffect(() => {
        let stopped = false
        let task: ReturnType<typeof import("pdfjs-dist").getDocument> | undefined
        async function load() {
            const [pdf, worker] = await Promise.all([
                import("pdfjs-dist"),
                import("pdfjs-dist/build/pdf.worker.min.mjs?url"),
            ])
            if (stopped) return
            pdf.GlobalWorkerOptions.workerSrc = worker.default
            task = pdf.getDocument({
                url: src,
                disableRange: true,
                maxImageSize: 32000000,
                enableXfa: false,
            })
            const result = await task.promise
            if (!stopped) {
                setDoc(result)
                callbacks.current.onCount(result.numPages)
            }
        }
        load().catch(() => {
            if (!stopped) callbacks.current.onError()
        })
        return () => {
            stopped = true
            void task?.destroy()
        }
    }, [src])
    useEffect(() => {
        if (!doc) return
        let stopped = false
        let cancel: (() => void) | undefined
        let layer: TextLayer | undefined
        let observer: ResizeObserver | undefined
        const container = textContainer.current
        async function render() {
            const sheet = await doc!.getPage(page)
            const node = canvas.current
            if (!node || stopped) return
            const base = sheet.getViewport({ scale: 1 })
            const viewport = sheet.getViewport({
                scale: (thumbnail ? 440 : 2200) / Math.max(base.width, base.height),
            })
            node.width = viewport.width
            node.height = viewport.height
            const job = sheet.render({ canvas: node, viewport })
            cancel = () => job.cancel()
            if (container) {
                const frame = node.parentElement!
                frame.style.setProperty("--page-ratio", String(base.width / base.height))
                // The canvas bitmap stays at render resolution. Match the text scale
                // to the visible page as zoom, orientation and available space change.
                observer = new ResizeObserver(([entry]) => {
                    container.style.setProperty(
                        "--total-scale-factor",
                        String((entry.contentRect.width / base.width) * base.scale),
                    )
                })
                observer.observe(frame)
                const { TextLayer } = await import("pdfjs-dist")
                if (stopped) return
                layer = new TextLayer({
                    textContentSource: sheet.streamTextContent(),
                    container,
                    viewport,
                })
                // Some PDFs only contain images. Text extraction must not block viewing.
                void layer.render().catch(() => {
                    if (!stopped) container.replaceChildren()
                })
            }
            await job.promise
            if (thumbnail && !stopped) sheet.cleanup()
        }
        render().catch(() => {
            if (!stopped) callbacks.current.onError()
        })
        return () => {
            stopped = true
            observer?.disconnect()
            layer?.cancel()
            container?.replaceChildren()
            cancel?.()
        }
    }, [doc, page, thumbnail])
    if (thumbnail) return <canvas ref={canvas} aria-label="PDF thumbnail" className={className} />
    // As wide as the preview allows at 100%, and as its height allows for the page's shape. The preview is a container.
    return (
        <div
            className="relative aspect-(--page-ratio,1) w-[calc(min(100cqw,100cqh*var(--page-ratio,1))*var(--page-zoom))] flex-none self-start overflow-hidden"
            style={{ "--page-zoom": zoom / 100 } as React.CSSProperties}
            role="group"
            aria-label={"PDF page " + page}
        >
            <canvas
                ref={canvas}
                aria-hidden="true"
                className="pointer-events-none absolute inset-0 size-full"
            />
            <div ref={textContainer} className="pdf-text" dir="ltr" />
        </div>
    )
}
