import { screen, waitFor } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, describe, expect, it, vi } from "vitest"
import { itemsApi } from "../../../../shared/api/hooks/items"
import { detailOf, renderPanel } from "./testing"
import { Title } from "./Title"

afterEach(() => vi.restoreAllMocks())

const heading = () => screen.getByRole("heading", { name: "Fix the sign-in page" })
const field = () => screen.getByRole("textbox", { name: "Title" }) as HTMLTextAreaElement

describe("The title of an open item", () => {
    it("is edited in place and saved with Enter, with the dates the item has", async () => {
        const edit = vi.spyOn(itemsApi, "editItem").mockResolvedValue(undefined as never)
        renderPanel(<Title />, {
            detail: detailOf({}, { priority: "high", dueDate: "2026-12-24" }),
        })
        await userEvent.click(heading())
        expect(field().selectionStart).toBe("Fix the sign-in page".length)
        expect(field().selectionEnd).toBe("Fix the sign-in page".length)
        await userEvent.clear(field())
        await userEvent.type(field(), "  Fix the{Shift>}{Enter}{/Shift} sign-up page {Enter}")
        await waitFor(() =>
            expect(edit).toHaveBeenCalledWith({
                key: "ATL",
                item: "i1",
                body: {
                    title: "Fix the sign-up page",
                    priority: "high",
                    startDate: "",
                    dueDate: "2026-12-24",
                },
            }),
        )
        expect(screen.queryByRole("textbox", { name: "Title" })).toBeNull()
    })

    it("opens with F2 and puts the old title back with Escape, leaving the panel open", async () => {
        const edit = vi.spyOn(itemsApi, "editItem")
        const close = vi.fn()
        renderPanel(<Title />, { close })
        heading().focus()
        await userEvent.keyboard("{F2}")
        await userEvent.type(field(), " now")
        await userEvent.keyboard("{Escape}")
        expect(heading()).toBeTruthy()
        expect(edit).not.toHaveBeenCalled()
        expect(close).not.toHaveBeenCalled()
    })

    it("turns pasted lines into spaces", async () => {
        renderPanel(<Title />)
        heading().focus()
        await userEvent.keyboard("{Enter}")
        await userEvent.clear(field())
        await userEvent.paste("One\nTwo\r\nThree")
        expect(field().value).toBe("One Two Three")
    })

    it("refuses a blank title", async () => {
        const edit = vi.spyOn(itemsApi, "editItem")
        renderPanel(<Title />)
        await userEvent.click(heading())
        await userEvent.clear(field())
        await userEvent.type(field(), "   {Enter}")
        expect(screen.getByRole("alert").textContent).toBe(
            "A work item needs a title. Esc puts the old one back.",
        )
        expect(field().getAttribute("aria-invalid")).toBe("true")
        expect(edit).not.toHaveBeenCalled()
    })

    it("stays in the field with the text and the error when saving fails", async () => {
        vi.spyOn(itemsApi, "editItem").mockRejectedValue(new Error("The server is away"))
        renderPanel(<Title />)
        await userEvent.click(heading())
        await userEvent.type(field(), " now{Enter}")
        expect((await screen.findByRole("alert")).textContent).toBe("The server is away")
        expect(field().value).toBe("Fix the sign-in page now")
    })

    it("cannot be edited by someone who may only read", async () => {
        renderPanel(<Title />, { canEdit: false })
        expect(heading().getAttribute("tabindex")).toBeNull()
        await userEvent.click(heading())
        expect(screen.queryByRole("textbox", { name: "Title" })).toBeNull()
    })
})
