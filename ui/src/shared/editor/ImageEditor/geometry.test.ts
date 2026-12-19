import { describe, expect, it } from "vitest"
import {
    boxBetween,
    dragBox,
    handleAt,
    largest,
    percentOf,
    resized,
    scaled,
    smallest,
} from "./geometry"
import { arrowHead, savedType } from "./marks"

const image = { width: 400, height: 200 }
const box = { x: 100, y: 50, w: 200, h: 100 }

describe("crop", () => {
    it("draws a box between two points in any direction, inside the picture", () => {
        expect(boxBetween({ x: 300, y: 150 }, { x: 100, y: 50 }, image)).toEqual(box)
        expect(boxBetween({ x: -20, y: 10 }, { x: 500, y: 300 }, image)).toEqual({
            x: 0,
            y: 10,
            w: 400,
            h: 190,
        })
    })
    it("moves the whole box without leaving the picture", () => {
        expect(dragBox(box, "move", 30, -20, image)).toEqual({ ...box, x: 130, y: 30 })
        expect(dragBox(box, "move", 500, -500, image)).toEqual({ ...box, x: 200, y: 0 })
    })
    it("drags a corner or a side, and never below the smallest crop", () => {
        expect(dragBox(box, "se", 50, 20, image)).toEqual({ x: 100, y: 50, w: 250, h: 120 })
        expect(dragBox(box, "nw", -40, 10, image)).toEqual({ x: 60, y: 60, w: 240, h: 90 })
        expect(dragBox(box, "e", 1000, 0, image).w).toBe(300)
        expect(dragBox(box, "w", 1000, 0, image)).toEqual({
            ...box,
            x: 300 - smallest,
            w: smallest,
        })
    })
    it("finds the handle under a point", () => {
        expect(handleAt(box, { x: 102, y: 49 }, 6)).toBe("nw")
        expect(handleAt(box, { x: 200, y: 151 }, 6)).toBe("s")
        expect(handleAt(box, { x: 299, y: 100 }, 6)).toBe("e")
        expect(handleAt(box, { x: 200, y: 100 }, 6)).toBe("move")
        expect(handleAt(box, { x: 20, y: 20 }, 6)).toBeUndefined()
    })
})

describe("resize", () => {
    it("keeps the ratio when it is locked", () => {
        expect(resized({ width: 400, height: 200 }, { width: 100 }, 2)).toEqual({
            width: 100,
            height: 50,
        })
        expect(resized({ width: 400, height: 200 }, { height: 50 }, 2)).toEqual({
            width: 100,
            height: 50,
        })
    })
    it("changes one side alone when the ratio is free, within the limits", () => {
        expect(resized({ width: 400, height: 200 }, { width: 120 })).toEqual({
            width: 120,
            height: 200,
        })
        expect(resized({ width: 400, height: 200 }, { width: 99_999 }).width).toBe(largest)
    })
    it("turns a percentage into pixels and back", () => {
        expect(scaled({ width: 333, height: 101 }, 50)).toEqual({ width: 167, height: 51 })
        expect(percentOf(167, 333)).toBe(50)
    })
})

describe("saving", () => {
    it("keeps JPEG and WebP, and turns other pictures into PNG", () => {
        expect(savedType("photo.JPG")).toEqual({ type: "image/jpeg", name: "photo.JPG" })
        expect(savedType("shot.webp").type).toBe("image/webp")
        expect(savedType("scan.bmp")).toEqual({ type: "image/png", name: "scan.png" })
    })
    it("puts the arrow's head at its tip, on both sides of the line", () => {
        const [left, right] = arrowHead({ x: 0, y: 0 }, { x: 100, y: 0 }, 10)
        expect(left.x).toBeCloseTo(right.x)
        expect(left.x).toBeLessThan(100)
        expect(left.y).toBeCloseTo(-right.y)
    })
})
