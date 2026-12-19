import { fireEvent, render, screen } from "@testing-library/react"
import { describe, expect, it, vi } from "vitest"
import { dayNumber, type Column, type Item } from "../items/boardDisplay"
import { placeWeek } from "./CalendarWeek"
import { ScheduleItem, datesText, type Schedule } from "./ScheduleItem"
import { ROW, timelineLinks, timelineRows } from "./timelineRows"

const item = (number: number, part: Partial<Item> = {}) =>
    ({
        id: "i" + number,
        number,
        title: "Item " + number,
        stateId: "todo",
        startDate: "",
        dueDate: "",
        assigneeIds: [],
        labelIds: [],
        ...part,
    }) as Item

const schedule = (part: Partial<Schedule> = {}): Schedule => ({
    items: [],
    columns: [],
    grouped: false,
    states: [
        { id: "todo", name: "Todo", stateGroup: "unstarted", color: "#60a5fa" },
        { id: "done", name: "Done", stateGroup: "completed" },
    ],
    projectKey: "ATL",
    canMove: true,
    selectItem: () => null,
    details: () => null,
    openItem: () => {},
    setDates: () => true,
    onRange: () => {},
    ...part,
})

describe("ScheduleItem", () => {
    it("names the item, its dates and that it is overdue", () => {
        render(<ScheduleItem item={item(1, { dueDate: "2001-02-03" })} schedule={schedule()} />)
        const button = screen.getByRole("button")
        expect(button.getAttribute("aria-label")).toMatch(/^ATL-1 Item 1\. Due .+\. Overdue$/)
        expect(button.className).toContain("text-(--late)")
    })

    it("strikes out closed work instead of calling it late", () => {
        render(
            <ScheduleItem
                item={item(2, { stateId: "done", dueDate: "2001-02-03" })}
                schedule={schedule()}
            />,
        )
        const button = screen.getByRole("button")
        expect(button.getAttribute("aria-label")).not.toContain("Overdue")
        expect(button.className).toContain("line-through")
    })

    it("opens the item, and offers Alt and the arrows only when it can move", () => {
        const openItem = vi.fn()
        render(
            <ScheduleItem
                item={item(3)}
                schedule={schedule({ openItem, canMove: false })}
                onKeyDown={() => {}}
            />,
        )
        fireEvent.click(screen.getByRole("button", { name: /ATL-3/ }))
        expect(openItem).toHaveBeenCalledWith("i3")
        expect(screen.getByRole("button").getAttribute("aria-keyshortcuts")).toBeNull()
    })

    it("says what dates an item has", () => {
        expect(datesText({ startDate: "", dueDate: "" })).toBe("No dates")
        expect(datesText({ startDate: "2026-01-05", dueDate: "" })).toMatch(/^Starts /)
        expect(datesText({ startDate: "2026-01-05", dueDate: "2026-01-09" })).toContain(" – ")
    })
})

describe("placing bars", () => {
    it("puts bars of a week on the first free line, longer ones first", () => {
        const week = dayNumber("2026-01-05")
        const spans = [
            { item: item(1), from: week, to: week + 1 },
            { item: item(2), from: week, to: week + 4 },
            { item: item(3), from: week + 2, to: week + 3 },
            { item: item(4), from: week + 9, to: week + 9 },
        ]
        const lanes = placeWeek(spans, week).map((one) => [one.item.number, one.lane])
        expect(lanes).toEqual([
            [2, 0],
            [1, 1],
            [3, 1],
        ])
    })

    it("gives the timeline a row per group and item, and an arrow from a blocker", () => {
        const blocker = item(1, { startDate: "2026-01-05", dueDate: "2026-01-09" })
        const waiting = item(2, {
            startDate: "2026-01-07",
            dueDate: "2026-01-12",
            blockerIds: ["i1"],
        })
        const undated = item(3)
        const column = {
            id: "todo",
            name: "Todo",
            value: "todo",
            items: [blocker, waiting, undated],
        }
        const { rows, height } = timelineRows([column as Column], true, false)
        expect(rows.map((row) => row.item?.number ?? "group")).toEqual(["group", 1, 2])
        expect(height).toBe(3 * ROW)
        const { early, links } = timelineLinks({
            rows,
            datesOf: (one) => one,
            states: schedule().states,
            projectKey: "ATL",
            x: (day) => day,
        })
        expect(links).toHaveLength(1)
        expect(links[0].soon).toBe(true)
        expect([...early.get("i2")!]).toEqual(["ATL-1"])
    })
})
