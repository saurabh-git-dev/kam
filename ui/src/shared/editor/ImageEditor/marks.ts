import type { Box, Point, Size } from "./geometry"

export type Tool = "crop" | "pen" | "rectangle" | "arrow" | "text"
/** Something drawn on the picture. Points and widths are in pixels of the picture as it was opened. */
export type Mark = { color: string; width: number } & (
    | { tool: "pen"; points: Point[] }
    | { tool: "rectangle" | "arrow"; from: Point; to: Point }
    | { tool: "text"; at: Point; text: string }
)
/** All the changes to one picture, together, so undo takes back one step of any kind. */
export type Edit = { crop: Box; size: Size; marks: Mark[] }

export const colors = [
    { name: "Red", value: "#e03131" },
    { name: "Yellow", value: "#f8c51c" },
    { name: "Green", value: "#2f9e44" },
    { name: "Blue", value: "#1c7ed6" },
    { name: "Black", value: "#1b1b1f" },
    { name: "White", value: "#ffffff" },
]
/** Line widths as they look on the screen while drawing. */
export const thicknesses = [
    { name: "Thin", value: 3 },
    { name: "Thick", value: 8 },
]
/** Text is this many times as tall as the line width it was written with. */
const textScale = 6

/** The two short lines at the tip of an arrow. */
export function arrowHead(from: Point, to: Point, length: number): [Point, Point] {
    const angle = Math.atan2(to.y - from.y, to.x - from.x)
    const side = (turn: number) => ({
        x: to.x - length * Math.cos(angle + turn),
        y: to.y - length * Math.sin(angle + turn),
    })
    return [side(Math.PI / 7), side(-Math.PI / 7)]
}

export const fontOf = (mark: { width: number }) =>
    "600 " + Math.round(mark.width * textScale) + "px system-ui, sans-serif"

export function drawMark(draw: CanvasRenderingContext2D, mark: Mark) {
    draw.strokeStyle = draw.fillStyle = mark.color
    draw.lineWidth = mark.width
    draw.lineCap = draw.lineJoin = "round"
    if (mark.tool === "text") {
        draw.font = fontOf(mark)
        draw.textBaseline = "top"
        mark.text.split("\n").forEach((line, i) => {
            draw.fillText(line, mark.at.x, mark.at.y + i * mark.width * textScale * 1.2)
        })
        return
    }
    draw.beginPath()
    if (mark.tool === "pen") {
        const [first, ...rest] = mark.points
        draw.moveTo(first.x, first.y)
        // A single tap still leaves a dot.
        for (const point of rest.length ? rest : [first]) draw.lineTo(point.x, point.y)
    } else if (mark.tool === "rectangle") {
        draw.rect(mark.from.x, mark.from.y, mark.to.x - mark.from.x, mark.to.y - mark.from.y)
    } else {
        const [left, right] = arrowHead(mark.from, mark.to, mark.width * 4 + 8)
        draw.moveTo(mark.from.x, mark.from.y)
        draw.lineTo(mark.to.x, mark.to.y)
        draw.moveTo(left.x, left.y)
        draw.lineTo(mark.to.x, mark.to.y)
        draw.lineTo(right.x, right.y)
    }
    draw.stroke()
}

/** Draws the edited picture: the crop, at its new size, with its marks. */
export function drawEdit(draw: CanvasRenderingContext2D, image: CanvasImageSource, edit: Edit) {
    const { crop, size } = edit
    draw.save()
    draw.scale(size.width / crop.w, size.height / crop.h)
    draw.translate(-crop.x, -crop.y)
    draw.drawImage(image, 0, 0)
    for (const mark of edit.marks) drawMark(draw, mark)
    draw.restore()
}

/** The type a picture is saved as: its own where a browser can write it, PNG otherwise. */
export function savedType(name: string): { type: string; name: string } {
    if (/\.jpe?g$/i.test(name)) return { type: "image/jpeg", name }
    if (/\.webp$/i.test(name)) return { type: "image/webp", name }
    return { type: "image/png", name: name.replace(/\.[a-z0-9]+$/i, "") + ".png" }
}

/** The edited picture as a file, ready to upload. */
export async function exportEdit(image: CanvasImageSource, edit: Edit, name: string) {
    const canvas = document.createElement("canvas")
    canvas.width = edit.size.width
    canvas.height = edit.size.height
    const draw = canvas.getContext("2d")
    if (!draw) throw Error("This browser can’t draw the picture.")
    const saved = savedType(name)
    // A JPEG has no transparency: white is what it would look like on the page.
    if (saved.type === "image/jpeg") {
        draw.fillStyle = "#fff"
        draw.fillRect(0, 0, canvas.width, canvas.height)
    }
    drawEdit(draw, image, edit)
    const blob = await new Promise<Blob | null>((done) => canvas.toBlob(done, saved.type, 0.92))
    if (!blob) throw Error("Could not save the picture.")
    return new File([blob], saved.name, { type: saved.type })
}
