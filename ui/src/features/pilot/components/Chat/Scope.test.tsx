import { render, screen, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { describe, expect, it, vi } from "vitest"
import { Scope } from "./Scope"

/** The projects a menu lists, as their name and key read. */
const names = (place: HTMLElement) =>
    within(place)
        .getAllByRole("menuitemcheckbox", { hidden: true })
        .map((one) => one.textContent)

describe("Where Pilot may look", () => {
    it("names the projects a chat may use on its button", () => {
        const projects = [
            { key: "ATL", name: "kam", archived: false },
            { key: "WEB", name: "Website", archived: false },
        ]
        const { rerender } = render(
            <Scope
                value={null}
                projects={projects}
                readOnly={false}
                setReadOnly={vi.fn()}
                change={vi.fn()}
            />,
        )
        expect(
            screen.getByRole("button", { name: "Projects Pilot may use: all" }).textContent,
        ).toBe("All projects")
        rerender(
            <Scope
                value={["ATL", "WEB"]}
                projects={projects}
                readOnly
                setReadOnly={vi.fn()}
                change={vi.fn()}
            />,
        )
        expect(
            screen.getByRole("button", { name: "Projects Pilot may use: kam, Website" })
                .textContent,
        ).toBe("2 projects · read only")
    })

    it("lists archived projects under their own heading, each with its key", async () => {
        const projects = [
            { key: "SF", name: "Storefront", archived: false },
            { key: "OLD", name: "Storefront", archived: true },
        ]
        render(
            <Scope
                value={null}
                projects={projects}
                readOnly={false}
                setReadOnly={vi.fn()}
                change={vi.fn()}
            />,
        )
        await userEvent.click(screen.getByRole("button", { name: "Projects Pilot may use: all" }))
        const archived = (await screen.findByText("Archived")).closest<HTMLElement>("[role=group]")!
        expect(names(archived)).toEqual(["StorefrontOLD"])
        expect(names(document.body)).toEqual([
            "All projects I can open",
            "StorefrontSF",
            "StorefrontOLD",
            "May suggest changes",
        ])
    })
})
