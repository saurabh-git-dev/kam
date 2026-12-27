import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { render, screen, waitFor } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import type { ReactNode } from "react"
import { afterEach, describe, expect, it, vi } from "vitest"
import { codehostsApi } from "../../../../shared/api/hooks/codehosts"
import { Refused } from "../../../../shared/lib/request"
import { DevelopmentLinks, DevelopmentSummary } from "."

const url = "/api/projects/ATL/items/i1"
const pull = {
    host: "h1",
    hostKind: "github",
    kind: "pull_request",
    state: "merged",
    number: 12,
    repository: "acme/web",
    repositoryId: 5,
    title: "Fix the sign-in page",
    url: "https://github.com/acme/web/pull/12",
}

/** An answer with one host, changed by change. */
function answer(change: object = {}) {
    return vi.spyOn(codehostsApi, "itemDevelopment").mockResolvedValue({
        activity: [],
        hosts: [
            {
                id: "h1",
                kind: "github",
                name: "GitHub",
                status: "ready",
                unverified: false,
                links: [pull],
                hidden: [],
                ...change,
            },
        ],
        settingsPath: "/account",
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
            await screen.findByRole("button", {
                name: "Link issue, pull request, branch or commit",
            }),
        )
        await userEvent.type(
            screen.getByLabelText(/Issue, pull request, branch or commit URL/),
            pull.url,
        )
        await userEvent.click(screen.getByRole("button", { name: "Save" }))
        await waitFor(() =>
            expect(link).toHaveBeenCalledWith({ key: "ATL", item: "i1", body: { url: pull.url } }),
        )
        await waitFor(() => expect(onChange).toHaveBeenCalled())
        expect(read).toHaveBeenCalledTimes(2)
    })

    it("says why the server refused a URL, and what a refusal without a reason means", async () => {
        answer({ links: [] })
        const detail = "This repository is not linked to the project."
        const link = vi
            .spyOn(codehostsApi, "linkItemDevelopment")
            .mockRejectedValueOnce(
                new Refused(422, "Refused", { errors: [{ pointer: "#/url", detail }] }),
            )
            .mockRejectedValueOnce(new Refused(422, "Refused"))
        show(<DevelopmentLinks itemURL={url} itemKey="ATL-7" canEdit onChange={vi.fn()} />)
        await userEvent.click(await screen.findByRole("button", { name: /^Link issue/ }))
        await userEvent.type(screen.getByLabelText(/branch or commit URL/), pull.url)
        await userEvent.click(screen.getByRole("button", { name: "Save" }))
        expect(await screen.findByText(detail)).toBeTruthy()
        await userEvent.click(screen.getByRole("button", { name: "Save" }))
        expect(
            await screen.findByText("There is nothing at this URL that your account can open."),
        ).toBeTruthy()
        expect(link).toHaveBeenCalledTimes(2)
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
        const how = screen.getByRole("link", { name: /Link your account at GitHub/ })
        expect(how.getAttribute("href")).toBe("/account#github-account")
    })

    it("writes a merge request as the family of its host does", async () => {
        const request = { ...pull, host: "h2", hostKind: "gitlab", number: -4, state: "open" }
        answer({ id: "h2", kind: "gitlab", name: "GitLab", links: [request] })
        show(<DevelopmentLinks itemURL={url} itemKey="ATL-7" canEdit onChange={vi.fn()} />)
        expect(await screen.findByTitle("acme/web!4")).toBeTruthy()
        expect(screen.getAllByLabelText("Merge request").length).toBeGreaterThan(0)
    })
})

describe("The development summary", () => {
    it("shows chips, rows when opened, and opens the tab from its button", async () => {
        answer()
        const open = vi.fn()
        show(<DevelopmentSummary itemURL={url} open={open} />)
        const chip = await screen.findByRole("link", { name: /web#12/ })
        expect(chip.getAttribute("title")).toContain("Merged")
        const toggle = screen.getByRole("button", { name: "Development" })
        expect(toggle.getAttribute("aria-expanded")).toBe("false")
        await userEvent.click(toggle)
        expect(toggle.getAttribute("aria-expanded")).toBe("true")
        expect(screen.getByRole("link", { name: /web#12/ }).getAttribute("title")).not.toContain(
            "Merged",
        )
        expect(open).not.toHaveBeenCalled()
        await userEvent.click(screen.getByRole("button", { name: "Manage development links" }))
        expect(open).toHaveBeenCalled()
    })
})
