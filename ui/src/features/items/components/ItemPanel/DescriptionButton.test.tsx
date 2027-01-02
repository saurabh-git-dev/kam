import { screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { createRef } from "react"
import { describe, expect, it, vi } from "vitest"
import { DescriptionButton } from "./DescriptionButton"
import { detailOf, renderPanel } from "./testing"

vi.mock("./DescriptionPost", () => ({
    DescriptionPost: ({ writing }: { writing?: boolean }) => (
        <p>{writing ? "Writing the description" : "Reading the description"}</p>
    ),
}))

const button = (description: string, shown = true, canEdit = true) =>
    renderPanel(<DescriptionButton shown={shown} row={null} feed={createRef()} />, {
        canEdit,
        detail: detailOf({}, { description }),
    })

describe("The description button of the tabs row", () => {
    it("is not there while the description is in sight", () => {
        button("Steps", false)
        expect(screen.queryByRole("button")).toBeNull()
    })

    it("opens the description over the feed", async () => {
        button("Steps")
        await userEvent.click(screen.getByRole("button", { name: "Details" }))
        expect(await screen.findByText("Reading the description")).toBeTruthy()
    })

    it("offers to write an empty one, and only to those who may", async () => {
        const { unmount } = button("")
        const details = screen.getByRole("button", { name: "Details" })
        expect(details.title).toBe("Add a description")
        await userEvent.click(details)
        expect(await screen.findByText("Writing the description")).toBeTruthy()
        unmount()
        button("", true, false)
        expect(screen.queryByRole("button")).toBeNull()
    })
})
