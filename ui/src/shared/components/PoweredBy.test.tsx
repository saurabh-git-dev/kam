import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { render, screen } from "@testing-library/react"
import { describe, expect, it } from "vitest"
import { signInOptionsOptions } from "../api/hooks/auth"
import { PoweredBy } from "./PoweredBy"

function show(version?: string) {
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
    client.setQueryData(signInOptionsOptions().queryKey, {
        password: true,
        providers: [],
        reset: false,
        setup: false,
        version: version ?? "",
    })
    render(
        <QueryClientProvider client={client}>
            <PoweredBy />
        </QueryClientProvider>,
    )
}

describe("PoweredBy", () => {
    it("shows the version of a release after the name", () => {
        show("0.4.0")
        expect(screen.getByRole("link", { name: "kam" })).toBeTruthy()
        expect(screen.getByText(/Powered by/).textContent).toBe("Powered by  v0.4.0")
    })

    it("shows only the name for a build that is no release", () => {
        show("dev")
        expect(screen.getByRole("link", { name: "kam" })).toBeTruthy()
        expect(screen.getByText(/Powered by/).textContent).toBe("Powered by ")
    })
})
