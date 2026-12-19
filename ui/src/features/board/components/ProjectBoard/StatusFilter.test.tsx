import { fireEvent, screen } from "@testing-library/react"
import { expect, it, vi } from "vitest"
import type { Board } from "../../hooks/useBoardData"
import { StatusFilter } from "./StatusFilter"
import { fakeBoard, fakeData, renderBoard } from "./boardFake"

const states = [
    { id: "todo", name: "Todo", stateGroup: "unstarted" },
    { id: "doing", name: "In Progress", stateGroup: "started" },
    { id: "review", name: "In Review", stateGroup: "started" },
] as unknown as Board["states"]
const columns = [
    { id: "t", name: "Todo", states: ["todo"] },
    { id: "p", name: "Working", states: ["doing", "review"] },
]

it("picks a whole column, or some of its statuses, which leaves it half ticked", () => {
    const arrange = vi.fn()
    renderBoard(
        <StatusFilter />,
        fakeBoard({ data: fakeData({ states }), arrange }, { columns, states: ["review"] }),
    )
    const column = screen.getByRole("checkbox", { name: /Working/ }) as HTMLInputElement
    expect(column.indeterminate).toBe(true)
    fireEvent.click(column)
    expect(arrange).toHaveBeenCalledWith({ states: ["doing", "review"], state: "" })
    fireEvent.click(screen.getByRole("checkbox", { name: "Todo" }))
    expect(arrange).toHaveBeenLastCalledWith({ states: ["todo", "review"], state: "" })
})
