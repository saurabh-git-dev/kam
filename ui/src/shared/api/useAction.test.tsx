import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { act, renderHook, waitFor } from "@testing-library/react"
import type { ReactNode } from "react"
import { describe, expect, it, vi } from "vitest"
import { useAction } from "./useAction"

function setup() {
    const client = new QueryClient()
    const refreshed = vi.spyOn(client, "invalidateQueries")
    const wrapper = ({ children }: { children: ReactNode }) => (
        <QueryClientProvider client={client}>{children}</QueryClientProvider>
    )
    return { refreshed, wrapper }
}

describe("useAction", () => {
    it("reads the given queries again, then calls onDone with the answer", async () => {
        const { refreshed, wrapper } = setup()
        const done = vi.fn()
        const { result } = renderHook(
            () =>
                useAction({ mutationFn: async (n: number) => n * 2 }, [["items"], ["board"]], done),
            { wrapper },
        )
        act(() => result.current.mutate(21))
        await waitFor(() => expect(done).toHaveBeenCalledWith(42, 21))
        expect(refreshed.mock.calls.map(([filters]) => filters?.queryKey)).toEqual([
            ["items"],
            ["board"],
        ])
    })

    it("reads nothing again when the change fails", async () => {
        const { refreshed, wrapper } = setup()
        const { result } = renderHook(
            () =>
                useAction(
                    {
                        mutationFn: async () => {
                            throw new Error("Refused")
                        },
                    },
                    [["items"]],
                ),
            { wrapper },
        )
        act(() => result.current.mutate(undefined))
        await waitFor(() => expect(result.current.error?.message).toBe("Refused"))
        expect(refreshed).not.toHaveBeenCalled()
    })
})
