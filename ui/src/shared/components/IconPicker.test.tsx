import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { render, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { expect, it, vi } from "vitest"
import { projectsApi } from "../api/hooks/projects"
import { IconPicker } from "./IconPicker"

it("groups icons and finds them by everyday words", async () => {
    vi.spyOn(projectsApi, "icons").mockResolvedValue({
        icons: [
            { name: "circle", emoji: "⚪", group: "States", words: "todo open" },
            { name: "flask", emoji: "🧪", group: "Review and testing", words: "test experiment" },
        ],
    })
    const choose = vi.fn()
    render(
        <QueryClientProvider client={new QueryClient()}>
            <IconPicker value="circle" choose={choose} />
        </QueryClientProvider>,
    )
    expect(await screen.findByRole("region", { name: "States" })).toBeTruthy()
    expect(screen.getByRole("button", { name: "Icon circle" }).getAttribute("aria-pressed")).toBe(
        "true",
    )
    await userEvent.type(screen.getByRole("searchbox", { name: "Search icons" }), "test")
    expect(screen.queryByRole("button", { name: "Icon circle" })).toBeNull()
    await userEvent.click(screen.getByRole("button", { name: "Icon flask" }))
    expect(choose).toHaveBeenCalledWith("flask")
})
