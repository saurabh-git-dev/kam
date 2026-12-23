import { render, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { describe, expect, it, vi } from "vitest"
import type { WriterChat } from "../../hooks/usePilotWriterChat"
import { textOf } from "./pageText"
import { WriterText } from "./WriterText"

describe("The text Pilot writes for a page", () => {
    it("is what came after the last lookup, without a code block around all of it", () => {
        expect(
            textOf([
                { text: "Let me look." },
                { step: { id: "s1" } as never },
                { text: "```markdown\n# Plan\n" },
                { text: "Do it.\n```" },
            ]),
        ).toBe("# Plan\nDo it.")
    })

    it("never holds what the model thought", () => {
        expect(textOf([{ thought: "Quotes a private page" }, { text: "The plan." }])).toBe(
            "The plan.",
        )
    })

    it("moves between Pilot's texts and asks again with the first question", async () => {
        const writer = {
            busy: false,
            text: "Second",
            shown: "Second",
            texts: [{}, {}],
            at: 1,
            steps: [],
            current: {},
            wish: "",
            over: false,
            firstQuestion: "Write the intro",
            pointing: { box: { current: null } },
            startEdit: { mutate: vi.fn() },
            choose: vi.fn(),
            setOver: vi.fn(),
            setWish: vi.fn(),
        } as unknown as WriterChat
        render(<WriterText writer={writer} />)
        expect(screen.getByText("Text 2 of 2")).toBeTruthy()
        expect(
            (screen.getByRole("button", { name: "Later text" }) as HTMLButtonElement).disabled,
        ).toBe(true)
        await userEvent.click(screen.getByRole("button", { name: "Earlier text" }))
        expect(writer.choose).toHaveBeenCalledWith(0)
        await userEvent.click(screen.getByRole("button", { name: "Write again" }))
        expect(writer.setOver).toHaveBeenCalledWith(true)
        expect(writer.setWish).toHaveBeenCalledWith("Write the intro")
    })
})
