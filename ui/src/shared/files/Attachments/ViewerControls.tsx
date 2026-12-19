import { ChevronLeft, ChevronRight, Maximize2, Minus, Plus } from "@kam/ui/icons"
import { Tool } from "./Tool"

/** Under the preview: the other files, the pages of a PDF, and the zoom of a page or a picture. */
export function ViewerControls({
    count,
    move,
    page,
    pages,
    setPage,
    zoom,
    setZoom,
}: {
    count: number
    move: (step: number) => void
    page: number
    pages: number
    setPage: (page: number) => void
    /** Nothing when the file can't be zoomed. */
    zoom?: number
    setZoom: (zoom: number) => void
}) {
    return (
        <footer className="flex items-center justify-center gap-1 px-3.5 py-2.25 text-xs whitespace-nowrap max-[760px]:gap-px max-[760px]:p-1.25 max-[760px]:text-[11px]">
            <span className="mr-auto">
                <Tool name="Previous file" disabled={count === 1} onClick={() => move(-1)}>
                    <ChevronLeft />
                </Tool>
            </span>
            {pages > 0 && (
                <>
                    <Tool
                        name="Previous page"
                        disabled={page === 1}
                        onClick={() => setPage(page - 1)}
                    >
                        <ChevronLeft />
                    </Tool>
                    {page} / {pages}
                    <Tool
                        name="Next page"
                        disabled={page === pages}
                        onClick={() => setPage(page + 1)}
                    >
                        <ChevronRight />
                    </Tool>
                </>
            )}
            {zoom !== undefined && (
                <>
                    <Tool name="Zoom out" disabled={zoom <= 50} onClick={() => setZoom(zoom - 25)}>
                        <Minus />
                    </Tool>
                    {zoom}%
                    <Tool name="Zoom in" disabled={zoom >= 300} onClick={() => setZoom(zoom + 25)}>
                        <Plus />
                    </Tool>
                    <Tool name="Fit" onClick={() => setZoom(100)}>
                        <Maximize2 />
                    </Tool>
                </>
            )}
            <span className="ml-auto">
                <Tool name="Next file" disabled={count === 1} onClick={() => move(1)}>
                    <ChevronRight />
                </Tool>
            </span>
        </footer>
    )
}
