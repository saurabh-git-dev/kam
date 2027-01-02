import { screen, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { describe, expect, it, vi } from "vitest"
import { meOf, renderSettings } from "../../testing"
import { Advanced, Steps, Summary } from "./Layout"
import { IconAction, Listed } from "./Lists"
import { RoleSelect, SwitchRow } from "./Inputs"

const list = (change = {}) => ({
    data: undefined as string[] | undefined,
    isPending: false,
    error: null as Error | null,
    refetch: vi.fn(),
    ...change,
})

describe("The kit of the settings pages", () => {
    it("says what is true now, each fact with its name", () => {
        renderSettings(
            <Summary
                facts={[
                    { label: "Password sign-in", value: "On", tone: "good" },
                    { label: "Providers", value: "2 of 3 on" },
                ]}
            />,
        )
        const now = screen.getByLabelText("Now")
        expect(within(now).getByText("Password sign-in")).toBeTruthy()
        expect(within(now).getByText("2 of 3 on")).toBeTruthy()
    })

    it("numbers the steps and ticks those that are done", () => {
        renderSettings(
            <Steps
                label="Set up"
                steps={[
                    { title: "Create a bucket", done: true },
                    { title: "Choose what goes there" },
                ]}
            />,
        )
        const steps = within(screen.getByRole("list", { name: "Set up" })).getAllByRole("listitem")
        expect(within(steps[0]).getByLabelText("Done")).toBeTruthy()
        expect(steps[1].textContent).toContain("2Choose what goes there")
    })

    it("keeps the advanced parts closed until someone opens them", async () => {
        renderSettings(
            <Advanced title="More options">
                <p>Folder and addressing</p>
            </Advanced>,
        )
        expect(screen.queryByText("Folder and addressing")).toBeNull()
        await userEvent.click(screen.getByRole("button", { name: "More options" }))
        expect(screen.getByText("Folder and addressing")).toBeTruthy()
    })

    it("shows loading, then an error with a way to try again, then the empty text", async () => {
        const { rerender } = renderSettings(
            <Listed list={list({ isPending: true })}>{() => null}</Listed>,
        )
        expect(screen.getByRole("status", { name: "Loading" })).toBeTruthy()
        const failed = list({ error: new Error("kam is not reachable") })
        rerender(<Listed list={failed}>{() => null}</Listed>)
        expect(screen.getByRole("alert").textContent).toBe("kam is not reachable")
        await userEvent.click(screen.getByRole("button", { name: "Try again" }))
        expect(failed.refetch).toHaveBeenCalled()
        rerender(
            <Listed list={list({ data: [] })} empty="No webhooks yet.">
                {() => null}
            </Listed>,
        )
        expect(screen.getByText("No webhooks yet.")).toBeTruthy()
    })

    it("names an icon action for screen readers", async () => {
        const remove = vi.fn()
        renderSettings(
            <IconAction label="Remove this row" onClick={remove}>
                <span>x</span>
            </IconAction>,
        )
        await userEvent.click(screen.getByRole("button", { name: "Remove this row" }))
        expect(remove).toHaveBeenCalled()
    })

    it("switches with its name", async () => {
        const change = vi.fn()
        renderSettings(<SwitchRow name="MCP" about="AI tools" checked={false} onChange={change} />)
        await userEvent.click(screen.getByRole("switch", { name: /MCP/ }))
        expect(change).toHaveBeenCalledWith(true, expect.anything())
    })

    it("offers only the roles that someone may give", async () => {
        renderSettings(<RoleSelect label="Role" value="member" onChange={vi.fn()} />, {
            me: meOf(["people.manage", "roles.manage"]),
        })
        await userEvent.click(screen.getByRole("button", { name: "Role" }))
        const options = screen
            .getAllByRole("option", { hidden: true })
            .map((one) => one.textContent)
        expect(options).toEqual(["Admin", "Member"])
    })
})
