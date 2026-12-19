import { render, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { describe, expect, it, vi } from "vitest"
import { Step, Steps, Summary } from "./Layout"
import { IconAction } from "./Lists"
import { StatusIcon } from "./Status"

describe("The states and card steps of the kit", () => {
    it("names a state icon and an icon button by their words", async () => {
        const clicked = vi.fn()
        render(
            <>
                <StatusIcon tone="failed" label="Failed last time" />
                <IconAction label="Remove host" onClick={clicked}>
                    x
                </IconAction>
            </>,
        )
        expect(screen.getByRole("img", { name: "Failed last time" })).toBeTruthy()
        await userEvent.click(screen.getByRole("button", { name: "Remove host" }))
        expect(clicked).toHaveBeenCalled()
    })

    it("shows the state first and numbers the steps", () => {
        render(
            <>
                <Summary tone="ok" title="Connected">
                    As ada
                </Summary>
                <Steps label="Set up">
                    <Step number={1} title="Create the app" done />
                    <Step number={2} title="Install it" />
                </Steps>
            </>,
        )
        expect(screen.getByRole("region", { name: "Status" }).textContent).toContain("As ada")
        const steps = screen.getAllByRole("listitem")
        expect(steps.map((one) => one.getAttribute("aria-labelledby"))).toEqual([
            "step-1",
            "step-2",
        ])
        expect(screen.getByRole("heading", { name: "Create the app Done" })).toBeTruthy()
    })
})
