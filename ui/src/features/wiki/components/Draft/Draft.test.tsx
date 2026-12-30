import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { fireEvent, render, screen, waitFor } from "@testing-library/react"
import { afterEach, describe, expect, it, vi } from "vitest"
import { wikiApi } from "../../../../shared/api/hooks/wiki"
import { readDraft } from "../../../../shared/lib/drafts"
import { Refused } from "../../../../shared/lib/request"
import { WikiDraft } from "."

vi.mock("../../../pilot/usePilotWriter", () => ({ usePilotWriter: () => undefined }))
vi.mock("../../../../shared/editor/TextEditor", () => ({
    needsMarkdown: () => false,
    TextEditor: ({
        defaultValue,
        onChange,
    }: {
        defaultValue: string
        onChange: (text: string, uploading: boolean) => void
    }) => (
        <textarea
            aria-label="Page content"
            defaultValue={defaultValue}
            onChange={(event) => onChange(event.target.value, false)}
        />
    ),
}))

const done = vi.fn(async () => {})

function show() {
    const client = new QueryClient()
    render(
        <QueryClientProvider client={client}>
            <WikiDraft
                base="/api/v1/wiki"
                draftKey="k"
                start={{ title: "", body: "" }}
                close={vi.fn()}
                done={done}
            />
        </QueryClientProvider>,
    )
}

afterEach(() => {
    vi.restoreAllMocks()
    localStorage.clear()
})

describe("A page written alone", () => {
    it("keeps the draft in this browser and publishes it", async () => {
        const create = vi.spyOn(wikiApi, "createWikiPage").mockResolvedValue({ id: "p1" } as never)
        show()
        expect(screen.getByRole("status").textContent).toBe("New page")
        fireEvent.change(screen.getByLabelText("Page title"), { target: { value: "Plans" } })
        fireEvent.change(screen.getByLabelText("Page content"), { target: { value: "Text" } })
        expect(screen.getByRole("status").textContent).toBe("Draft, only in this browser")
        expect(readDraft<{ title: string }>("k")?.title).toBe("Plans")
        fireEvent.submit(screen.getByLabelText("Page title").closest("form")!)
        await waitFor(() => expect(done).toHaveBeenCalledWith("p1"))
        expect(create.mock.calls[0][0].body).toMatchObject({ title: "Plans", body: "Text" })
        expect(readDraft("k")).toBeNull()
    })

    it("says when someone else published first and offers both texts", async () => {
        vi.spyOn(wikiApi, "createWikiPage").mockRejectedValue(new Refused(409, "conflict"))
        show()
        fireEvent.change(screen.getByLabelText("Page title"), { target: { value: "Plans" } })
        fireEvent.submit(screen.getByLabelText("Page title").closest("form")!)
        expect((await screen.findByRole("alert")).textContent).toMatch(/Someone else published/)
        expect(screen.getByRole("button", { name: "See both texts" })).toBeTruthy()
    })
})
