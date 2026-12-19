import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { render, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import type { ReactNode } from "react"
import { describe, expect, it, vi } from "vitest"
import { Steps } from "./PilotSteps"
import { RateAnswer } from "./RateAnswer"
import { PointButtons } from "./usePointing"

const step = (id: string, change = {}) => ({ id, text: "Read " + id, ...change }) as never

const withClient = (node: ReactNode) =>
    render(<QueryClientProvider client={new QueryClient()}>{node}</QueryClientProvider>)

describe("Pilot's steps", () => {
    it("lists a few lookups as they are", () => {
        render(<Steps steps={[step("a"), step("b", { failed: true })]} />)
        expect(screen.getAllByRole("listitem").map((one) => one.textContent)).toEqual([
            "Read a ",
            "Read b ",
        ])
        expect(screen.queryByRole("button")).toBeNull()
    })

    it("folds many finished lookups, and opens them on request", async () => {
        render(<Steps steps={["a", "b", "c", "d"].map((id) => step(id))} />)
        const more = screen.getByRole("button", { name: "Looked up 4 things" })
        expect(screen.queryByRole("listitem")).toBeNull()
        await userEvent.click(more)
        expect(screen.getAllByRole("listitem")).toHaveLength(4)
    })

    it("keeps them open while one is still running", () => {
        render(
            <Steps
                steps={["a", "b", "c"].map((id) => step(id)).concat(step("d", { running: true }))}
            />,
        )
        expect(screen.getAllByRole("listitem")).toHaveLength(4)
        expect(screen.getByLabelText("Working")).toBeTruthy()
    })
})

describe("Rating an answer", () => {
    it("shows the saved choice as pressed", () => {
        withClient(<RateAnswer chat="c1" answer={3} rating={{ good: true } as never} />)
        expect(
            screen.getByRole("button", { name: "Good answer" }).getAttribute("aria-pressed"),
        ).toBe("true")
        expect(
            screen.getByRole("button", { name: "Bad answer" }).getAttribute("aria-pressed"),
        ).toBe("false")
    })
})

describe("The buttons that point to sources", () => {
    it("start a # or an @ in the text", async () => {
        const start = vi.fn()
        render(<PointButtons start={start} />)
        await userEvent.click(screen.getByRole("button", { name: "Point to a work item or page" }))
        await userEvent.click(
            screen.getByRole("button", { name: "Point to a person, who is not told" }),
        )
        expect(start.mock.calls).toEqual([["#"], ["@"]])
    })
})
