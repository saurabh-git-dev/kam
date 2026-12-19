/** A part of the picture, in pixels of the picture as it was opened. */
export type Box = { x: number; y: number; w: number; h: number }
export type Size = { width: number; height: number }
export type Point = { x: number; y: number }
/** A corner or side of the crop box, or `move` for the box as a whole. */
export type Handle = "nw" | "n" | "ne" | "e" | "se" | "s" | "sw" | "w" | "move"

/** The smallest crop, in pixels. */
export const smallest = 8
/** The largest side a browser saves without trouble. */
export const largest = 8000

const within = (value: number, low: number, high: number) => Math.min(Math.max(value, low), high)

export const whole = (image: Size): Box => ({ x: 0, y: 0, w: image.width, h: image.height })

/** The box drawn from one point to another, kept inside the picture. */
export function boxBetween(a: Point, b: Point, image: Size): Box {
    const x1 = within(Math.min(a.x, b.x), 0, image.width)
    const y1 = within(Math.min(a.y, b.y), 0, image.height)
    const x2 = within(Math.max(a.x, b.x), 0, image.width)
    const y2 = within(Math.max(a.y, b.y), 0, image.height)
    return { x: x1, y: y1, w: x2 - x1, h: y2 - y1 }
}

/** The crop box after a handle was dragged by (dx, dy). It stays inside the picture and never gets too small. */
export function dragBox(start: Box, handle: Handle, dx: number, dy: number, image: Size): Box {
    if (handle === "move")
        return {
            ...start,
            x: within(start.x + dx, 0, image.width - start.w),
            y: within(start.y + dy, 0, image.height - start.h),
        }
    let left = start.x
    let top = start.y
    let right = start.x + start.w
    let bottom = start.y + start.h
    if (handle.includes("w")) left = within(left + dx, 0, right - smallest)
    if (handle.includes("e")) right = within(right + dx, left + smallest, image.width)
    if (handle.includes("n")) top = within(top + dy, 0, bottom - smallest)
    if (handle.includes("s")) bottom = within(bottom + dy, top + smallest, image.height)
    return { x: left, y: top, w: right - left, h: bottom - top }
}

/** The handle under a point, `reach` pixels around each. Inside the box is `move`. */
export function handleAt(box: Box, at: Point, reach: number): Handle | undefined {
    const near = (a: number, b: number) => Math.abs(a - b) <= reach
    const inX = at.x >= box.x - reach && at.x <= box.x + box.w + reach
    const inY = at.y >= box.y - reach && at.y <= box.y + box.h + reach
    if (!inX || !inY) return undefined
    let handle = ""
    if (near(at.y, box.y)) handle = "n"
    else if (near(at.y, box.y + box.h)) handle = "s"
    if (near(at.x, box.x)) handle += "w"
    else if (near(at.x, box.x + box.w)) handle += "e"
    return (handle || "move") as Handle
}

/** The size after one side was typed in. With `ratio` (width / height) the other side follows. */
export function resized(
    size: Size,
    change: { width?: number; height?: number },
    ratio?: number,
): Size {
    let { width, height } = { ...size, ...change }
    if (ratio && change.width !== undefined) height = width / ratio
    else if (ratio && change.height !== undefined) width = height * ratio
    return {
        width: within(Math.round(width), 1, largest),
        height: within(Math.round(height), 1, largest),
    }
}

/** A share of a size, in percent, rounded to whole pixels. */
export const scaled = (base: Size, percent: number): Size => ({
    width: within(Math.round((base.width * percent) / 100), 1, largest),
    height: within(Math.round((base.height * percent) / 100), 1, largest),
})

/** How large one side is next to the same side of `base`, in whole percent. */
export const percentOf = (part: number, base: number) => Math.round((part / base) * 100)

/** The size of a crop, as whole pixels. */
export const sizeOf = (box: Box): Size => ({
    width: Math.max(1, Math.round(box.w)),
    height: Math.max(1, Math.round(box.h)),
})
