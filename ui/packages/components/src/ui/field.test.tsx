import { render, screen } from "@testing-library/react"
import { describe, expect, it } from "vitest"

import { Field, FieldError, FieldLabel } from "./field"

describe("Field", () => {
    it("labels its input", () => {
        render(
            <Field>
                <FieldLabel htmlFor="name">Name</FieldLabel>
                <input id="name" />
            </Field>,
        )
        expect(screen.getByLabelText("Name").id).toBe("name")
    })

    it("shows nothing without errors", () => {
        render(<FieldError errors={[]} />)
        expect(screen.queryByRole("alert")).toBeNull()
    })

    it("shows one error as text and several as a list, each once", () => {
        const { rerender } = render(<FieldError errors={[{ message: "Enter a name." }]} />)
        expect(screen.getByRole("alert").textContent).toBe("Enter a name.")
        rerender(
            <FieldError
                errors={[
                    { message: "Too long." },
                    { message: "Too long." },
                    { message: "Use letters." },
                ]}
            />,
        )
        expect(screen.getAllByRole("listitem").map((item) => item.textContent)).toEqual([
            "Too long.",
            "Use letters.",
        ])
    })
})
