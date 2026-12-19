import { useLayoutEffect, useRef, useState, type PointerEvent } from "react"
import {
    boxBetween,
    dragBox,
    handleAt,
    smallest,
    type Box,
    type Handle,
    type Point,
} from "./geometry"
import { drawMark, fontOf, type Edit, type Mark, type Tool } from "./marks"

type Drag =
    | { crop: Handle | "new"; start: Box; from: Point; box: Box }
    | { mark: Mark; crop?: undefined }
const cursors: Record<Handle, string> = {
    nw: "nwse-resize",
    se: "nwse-resize",
    ne: "nesw-resize",
    sw: "nesw-resize",
    n: "ns-resize",
    s: "ns-resize",
    e: "ew-resize",
    w: "ew-resize",
    move: "move",
}

// A click without a drag draws no rectangle or arrow.
const tiny = (mark: Mark, unit: number) =>
    (mark.tool === "rectangle" || mark.tool === "arrow") &&
    Math.hypot(mark.to.x - mark.from.x, mark.to.y - mark.from.y) < 4 * unit

function paint(
    canvas: HTMLCanvasElement,
    image: ImageBitmap,
    edit: Edit,
    drag?: Drag,
    tool?: Tool,
) {
    const draw = canvas.getContext("2d")
    if (!draw) return
    const unit = canvas.clientWidth ? image.width / canvas.clientWidth : 1
    // Cleared first: a picture with see-through parts would otherwise keep the last frame's crop lines.
    draw.clearRect(0, 0, canvas.width, canvas.height)
    draw.drawImage(image, 0, 0)
    for (const mark of edit.marks) drawMark(draw, mark)
    if (drag && !drag.crop) drawMark(draw, drag.mark)
    const crop = drag?.crop ? drag.box : edit.crop
    // Outside the crop is dimmed, so the picture as it will be saved stands out.
    draw.fillStyle = "#0009"
    draw.beginPath()
    draw.rect(0, 0, image.width, image.height)
    draw.rect(crop.x, crop.y, crop.w, crop.h)
    draw.fill("evenodd")
    if (tool !== "crop") return
    draw.strokeStyle = "#fff"
    draw.lineWidth = 1.5 * unit
    draw.strokeRect(crop.x, crop.y, crop.w, crop.h)
    draw.fillStyle = "#fff"
    const side = 10 * unit
    for (const x of [crop.x, crop.x + crop.w / 2, crop.x + crop.w])
        for (const y of [crop.y, crop.y + crop.h / 2, crop.y + crop.h])
            if (x !== crop.x + crop.w / 2 || y !== crop.y + crop.h / 2)
                draw.fillRect(x - side / 2, y - side / 2, side, side)
}

/** The picture being edited, where crops and marks are drawn with the mouse, a pen or a finger. */
export function EditCanvas({
    image,
    edit,
    tool,
    color,
    thickness,
    change,
}: {
    image: ImageBitmap
    edit: Edit
    tool: Tool
    color: string
    thickness: number
    change: (next: Partial<Edit>) => void
}) {
    const canvas = useRef<HTMLCanvasElement>(null)
    const [drag, setDrag] = useState<Drag>()
    const [writing, setWriting] = useState<{
        at: Point
        text: string
        width: number
        scale: number
    }>()
    useLayoutEffect(
        () => paint(canvas.current!, image, edit, drag, tool),
        [image, edit, drag, tool],
    )

    // Pixels of the picture in one pixel of the screen.
    const unit = () => {
        const shown = canvas.current!.getBoundingClientRect().width
        return shown ? image.width / shown : 1
    }
    function pointAt(event: PointerEvent) {
        const box = canvas.current!.getBoundingClientRect()
        const scale = unit()
        return { x: (event.clientX - box.left) * scale, y: (event.clientY - box.top) * scale }
    }
    function start(event: PointerEvent<HTMLCanvasElement>) {
        if (event.button !== 0 || writing) return
        const from = pointAt(event)
        const scale = unit()
        const width = thickness * scale
        if (tool === "text") {
            event.preventDefault()
            return setWriting({ at: from, text: "", width, scale })
        }
        event.currentTarget.setPointerCapture(event.pointerId)
        if (tool === "crop") {
            const handle = handleAt(edit.crop, from, 12 * unit()) ?? "new"
            return setDrag({ crop: handle, start: edit.crop, from, box: edit.crop })
        }
        const mark: Mark =
            tool === "pen"
                ? { tool, points: [from], color, width }
                : { tool, from, to: from, color, width }
        setDrag({ mark })
    }
    function move(event: PointerEvent<HTMLCanvasElement>) {
        const at = pointAt(event)
        if (!drag) {
            const handle = tool === "crop" && handleAt(edit.crop, at, 12 * unit())
            event.currentTarget.style.cursor = handle ? cursors[handle] : "crosshair"
            return
        }
        if (drag.crop) {
            const dx = at.x - drag.from.x
            const dy = at.y - drag.from.y
            const box =
                drag.crop === "new"
                    ? boxBetween(drag.from, at, image)
                    : dragBox(drag.start, drag.crop, dx, dy, image)
            return setDrag({ ...drag, box })
        }
        const { mark } = drag
        if (mark.tool === "pen") setDrag({ mark: { ...mark, points: [...mark.points, at] } })
        else if (mark.tool !== "text") setDrag({ mark: { ...mark, to: at } })
    }
    function end() {
        if (drag?.crop && drag.box.w >= smallest && drag.box.h >= smallest)
            change({ crop: drag.box })
        else if (drag && !drag.crop && !tiny(drag.mark, unit()))
            change({ marks: [...edit.marks, drag.mark] })
        setDrag(undefined)
    }
    function write() {
        const text = writing?.text.trim()
        if (writing && text)
            change({
                marks: [
                    ...edit.marks,
                    { tool: "text", at: writing.at, text, color, width: writing.width },
                ],
            })
        setWriting(undefined)
    }
    return (
        <div className="relative inline-block max-h-full max-w-full">
            <canvas
                ref={canvas}
                width={image.width}
                height={image.height}
                aria-label="Picture being edited"
                className="block max-h-[calc(100dvh-11rem)] max-w-full touch-none bg-[repeating-conic-gradient(#8882_0_25%,transparent_0_50%)] bg-size-[16px_16px]"
                onPointerDown={start}
                onPointerMove={move}
                onPointerUp={end}
                onPointerCancel={() => setDrag(undefined)}
            />
            {writing && (
                <input
                    aria-label="Text on the picture"
                    autoFocus
                    value={writing.text}
                    className="absolute min-w-24 border border-dashed border-white bg-transparent p-0 outline-none"
                    style={{
                        left: writing.at.x / writing.scale,
                        top: writing.at.y / writing.scale,
                        color,
                        font: fontOf({ width: writing.width / writing.scale }),
                    }}
                    onChange={(event) => setWriting({ ...writing, text: event.target.value })}
                    onBlur={write}
                    onKeyDown={(event) => {
                        event.stopPropagation()
                        if (event.key === "Enter") {
                            event.preventDefault()
                            write()
                        }
                        if (event.key === "Escape") setWriting(undefined)
                    }}
                />
            )}
        </div>
    )
}
