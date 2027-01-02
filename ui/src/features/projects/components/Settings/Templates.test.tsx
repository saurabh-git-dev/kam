import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { fireEvent, render, screen, waitFor } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { describe, expect, it, vi } from "vitest"
import { Templates } from "./Templates"

const labels = [{ id: "bug", name: "Bug", color: "#d33" }]

describe("Templates", () => {
    it("adds a template in a New template dialog, with its labels from the label picker", async () => {
        const save = vi.fn()
        render(
            <QueryClientProvider client={new QueryClient()}>
                <Templates templates={[]} labels={labels} pending={false} save={save} />
            </QueryClientProvider>,
        )
        expect(screen.getByText("No templates yet.")).toBeTruthy()
        await userEvent.click(screen.getByRole("button", { name: "New template" }))
        const name = await screen.findByLabelText("Template name")
        fireEvent.change(name, { target: { value: "Bug report" } })
        fireEvent.click(screen.getByRole("button", { name: "Labels", hidden: true }))
        fireEvent.click(await screen.findByRole("option", { name: /Bug/, hidden: true }))
        fireEvent.submit(name.closest("form")!)
        await waitFor(() => expect(save).toHaveBeenCalled())
        expect(save.mock.calls[0][0].body).toMatchObject({ name: "Bug report", labelIds: ["bug"] })
    })
})
