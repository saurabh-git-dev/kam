import { fireEvent, render, screen } from "@testing-library/react"
import { describe, expect, it, vi } from "vitest"
import { FieldInput } from "./FieldInput"
import { fieldMatches, fieldText, type Field } from "./Fields"

const effort: Field = {
    id: "f1",
    name: "Effort",
    kind: "number",
    hint: "",
    position: 0,
    archived: false,
    used: 0,
    options: [],
}
const size: Field = {
    ...effort,
    id: "f2",
    name: "Size",
    kind: "choices",
    options: [
        { id: "s", name: "Small", archived: false },
        { id: "l", name: "Large", archived: false },
    ],
}

describe("The fields of a work item", () => {
    it("says a value in words and matches filters", () => {
        expect(fieldText(size, ["s", "l"], [])).toBe("Small, Large")
        expect(fieldText(effort, [], [])).toBe("")
        expect(fieldMatches([], "none")).toBe(true)
        expect(fieldMatches(["s"], "l")).toBe(false)
    })

    it("saves a number when the box is left, and nothing when it did not change", () => {
        const save = vi.fn()
        render(
            <FieldInput
                field={effort}
                value={["3"]}
                people={[]}
                busy={false}
                canEdit
                save={save}
            />,
        )
        const box = screen.getByRole("spinbutton", { name: "Effort" })
        fireEvent.blur(box)
        expect(save).not.toHaveBeenCalled()
        fireEvent.change(box, { target: { value: "5" } })
        fireEvent.blur(box)
        expect(save).toHaveBeenCalledWith(["5"])
    })

    it("shows the value as text to someone who may only read", () => {
        render(
            <FieldInput
                field={effort}
                value={[]}
                people={[]}
                busy={false}
                canEdit={false}
                save={vi.fn()}
            />,
        )
        expect(screen.getByText("Empty")).toBeTruthy()
        expect(screen.queryByRole("spinbutton")).toBeNull()
    })
})
