import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { fireEvent, render, screen, waitFor } from "@testing-library/react"
import type { ReactNode } from "react"
import { describe, expect, it } from "vitest"
import { TextEditor } from "./LazyTextEditor"

// The first load reads the whole editor.
const loading = { timeout: 15_000 }
const inForm = (children: ReactNode) =>
    render(
        <QueryClientProvider client={new QueryClient()}>
            <form>{children}</form>
        </QueryClientProvider>,
    )

const editorOf = (box: HTMLElement) => (box as HTMLElement & { editor?: unknown }).editor

describe("The editor loaded when writing starts", { timeout: 20_000 }, () => {
    it("waits in an empty box that keeps its name, and opens the editor when the box is focused", async () => {
        const { container } = inForm(<TextEditor label="Comment" name="body" />)
        const waiting = screen.getByRole("textbox", { name: "Comment" })
        expect(editorOf(waiting)).toBeUndefined()
        expect(container.querySelector<HTMLInputElement>("input[name=body]")!.value).toBe("")
        fireEvent.focus(waiting)
        await waitFor(
            () => expect(editorOf(screen.getByRole("textbox", { name: "Comment" }))).toBeDefined(),
            loading,
        )
    })

    it("opens the editor at once for a text that is already there, and sends it before then", async () => {
        const { container } = inForm(
            <TextEditor label="Comment" name="body" defaultValue="Old text" />,
        )
        expect(container.querySelector<HTMLInputElement>("input[name=body]")!.value).toBe(
            "Old text",
        )
        await waitFor(
            () => expect(editorOf(screen.getByRole("textbox", { name: "Comment" }))).toBeDefined(),
            loading,
        )
    })
})
