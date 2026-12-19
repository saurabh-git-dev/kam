// Helpers for the tests of the pages of integrations and of Pilot: a fresh query cache around what is tested.
import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { render } from "@testing-library/react"
import type { ReactNode } from "react"

export function renderPage(page: ReactNode) {
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
    return {
        client,
        ...render(<QueryClientProvider client={client}>{page}</QueryClientProvider>),
    }
}
