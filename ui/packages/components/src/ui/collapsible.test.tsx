import { render, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { describe, expect, it } from "vitest"

import { Collapsible, CollapsibleContent, CollapsibleTrigger } from "./collapsible"

describe("Collapsible", () => {
    it("shows its content only when open, and says so on the trigger", async () => {
        render(
            <Collapsible>
                <CollapsibleTrigger>Advanced</CollapsibleTrigger>
                <CollapsibleContent>Hidden settings</CollapsibleContent>
            </Collapsible>,
        )
        const trigger = screen.getByRole("button", { name: "Advanced" })
        expect(trigger.getAttribute("aria-expanded")).toBe("false")
        expect(screen.queryByText("Hidden settings")).toBeNull()
        await userEvent.click(trigger)
        expect(trigger.getAttribute("aria-expanded")).toBe("true")
        expect(screen.getByText("Hidden settings")).toBeTruthy()
    })

    it("starts open when asked", () => {
        render(
            <Collapsible defaultOpen>
                <CollapsibleTrigger>Advanced</CollapsibleTrigger>
                <CollapsibleContent>Hidden settings</CollapsibleContent>
            </Collapsible>,
        )
        expect(screen.getByText("Hidden settings")).toBeTruthy()
    })
})
