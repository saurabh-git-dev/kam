import { screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { describe, expect, it } from "vitest"
import { PhoneSide } from "./PhoneSide"
import { renderPanel } from "./testing"

describe("The properties of an open item on a phone", () => {
    it("are folded until asked for", async () => {
        renderPanel(<PhoneSide />)
        const toggle = screen.getByRole("button", { name: "Properties" })
        expect(toggle.getAttribute("aria-expanded")).toBe("false")
        expect(screen.queryByRole("button", { name: "Priority" })).toBeNull()
        await userEvent.click(toggle)
        expect(toggle.getAttribute("aria-expanded")).toBe("true")
        expect(screen.getByRole("button", { name: "Priority" })).toBeTruthy()
    })
})
