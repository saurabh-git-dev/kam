import { render, screen } from "@testing-library/react"
import { describe, expect, it } from "vitest"
import { ErrorText } from "./ErrorText"

describe("ErrorText", () => {
    it("reads out the message of an error", () => {
        render(<ErrorText error={new Error("The title is too long.")} />)
        expect(screen.getByRole("alert").textContent).toBe("The title is too long.")
    })

    it("shows nothing without an error", () => {
        const { container } = render(<ErrorText error={null} />)
        expect(container.innerHTML).toBe("")
    })
})
