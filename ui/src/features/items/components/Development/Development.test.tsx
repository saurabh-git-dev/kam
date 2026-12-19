import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { render, screen, waitFor } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import type { ReactNode } from "react"
import { afterEach, describe, expect, it, vi } from "vitest"
import { codehostsApi } from "../../../../shared/api/hooks/codehosts"
import { DevelopmentLinks, DevelopmentSummary } from "."

const url = "/api/projects/ATL/items/i1"
const pull = {
    kind: "pull_request",
    state: "merged",
    number: 12,
    repository: "acme/web",
    repositoryId: 5,
    title: "Fix the sign-in page",
    url: "https://github.com/acme/web/pull/12",
}

function answer(change: object = {}) {
    return vi.spyOn(codehostsApi, "itemDevelopment").mockResolvedValue({
        status: "ready",
        links: [pull],
        hidden: [],
        hosts: [],
        settingsPath: "/account",
        ...change,
    } as never)
}

function show(node: ReactNode) {
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
    return render(<QueryClientProvider client={client}>{node}</QueryClientProvider>)
}

afterEach(() => vi.restoreAllMocks())

describe("The development links of an item", () => {
    it("shows a merged pull request with its state as an icon that says it", async () => {
        answer()
        show(<DevelopmentLinks itemURL={url} itemKey="ATL-7" canEdit onChange={vi.fn()} />)
        const link = await screen.findByRole("link", { name: /Fix the sign-in page/ })
        expect(link.getAttribute("href")).toBe(pull.url)
        expect(screen.getByRole("img", { name: "Merged" })).toBeTruthy()
    })

    it("links a pull request by its URL and reads the links again", async () => {
        const read = answer({ links: [] })
        const link = vi
            .spyOn(codehostsApi, "linkItemDevelopment")
            .mockResolvedValue(undefined as never)
        const onChange = vi.fn()
        show(<DevelopmentLinks itemURL={url} itemKey="ATL-7" canEdit onChange={onChange} />)
        await userEvent.click(
            await screen.findByRole("button", { name: "Link issue or pull request" }),
        )
        await userEvent.type(screen.getByLabelText(/Issue or pull request URL/), pull.url)
        await userEvent.click(screen.getByRole("button", { name: "Save" }))
        await waitFor(() =>
            expect(link).toHaveBeenCalledWith({ key: "ATL", item: "i1", body: { url: pull.url } }),
        )
        await waitFor(() => expect(onChange).toHaveBeenCalled())
        expect(read).toHaveBeenCalledTimes(2)
    })

    it("offers no link or unlink to someone who may only read", async () => {
        answer()
        show(<DevelopmentLinks itemURL={url} itemKey="ATL-7" canEdit={false} onChange={vi.fn()} />)
        await screen.findByRole("link", { name: /Fix the sign-in page/ })
        expect(screen.queryByRole("button", { name: /Link issue/ })).toBeNull()
        expect(screen.queryByRole("button", { name: "Remove acme/web#12" })).toBeNull()
    })

    it("says what is hidden and how to see it", async () => {
        answer({ status: "unlinked", links: [], hidden: [{ kind: "issue", why: "unlinked" }] })
        show(<DevelopmentLinks itemURL={url} itemKey="ATL-7" canEdit onChange={vi.fn()} />)
        expect(await screen.findByText("Details hidden")).toBeTruthy()
        const how = screen.getByRole("link", { name: /Link your GitHub account/ })
        expect(how.getAttribute("href")).toBe("/account#github-account")
    })
})

describe("The development summary", () => {
    it("shows chips when compact and opens the tab from its button", async () => {
        answer()
        const open = vi.fn()
        show(<DevelopmentSummary itemURL={url} open={open} compact />)
        const chip = await screen.findByRole("link", { name: /web#12/ })
        expect(chip.getAttribute("title")).toContain("Merged")
        await userEvent.click(screen.getByRole("button", { name: "Manage development links" }))
        expect(open).toHaveBeenCalled()
    })
})
