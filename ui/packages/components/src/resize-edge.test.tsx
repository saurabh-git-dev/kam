import { fireEvent, render, screen } from "@testing-library/react"
import { useState } from "react"
import { describe, expect, it } from "vitest"
import { ResizeEdge } from "./resize-edge"

function Panel() {
    const [width, setWidth] = useState(300)
    return <ResizeEdge label="Width" width={width} min={220} max={480} onWidthChange={setWidth} />
}

describe("a resize edge", () => {
    it("changes the width with the arrow keys, within its limits", () => {
        render(<Panel />)
        const edge = screen.getByRole("separator", { name: "Width" })
        fireEvent.keyDown(edge, { key: "ArrowRight" })
        expect(edge.getAttribute("aria-valuenow")).toBe("316")
        fireEvent.keyDown(edge, { key: "ArrowLeft", shiftKey: true })
        expect(edge.getAttribute("aria-valuenow")).toBe("268")
        fireEvent.keyDown(edge, { key: "Home" })
        expect(edge.getAttribute("aria-valuenow")).toBe("220")
        fireEvent.keyDown(edge, { key: "ArrowLeft" })
        expect(edge.getAttribute("aria-valuenow")).toBe("220")
        fireEvent.keyDown(edge, { key: "End" })
        expect(edge.getAttribute("aria-valuenow")).toBe("480")
    })
})
