import { QueryClient, QueryClientProvider, useMutation } from "@tanstack/react-query"
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, describe, expect, it, vi } from "vitest"
import type { TwoStepAnswer } from "@kam/api"
import { authApi } from "../../shared/api/hooks/auth"
import { Refused } from "../../shared/lib/request"
import { useProof } from "./hooks/useProof"
import { ProofDialog } from "./ProofDialog"

afterEach(() => vi.restoreAllMocks())

const withPassword: TwoStepAnswer = {
    address: "ada@example.com",
    allowed: [],
    app: false,
    available: true,
    email: false,
    mailToConfirm: false,
    on: false,
    passkeys: [],
    proved: false,
    recoveryLeft: 0,
    required: false,
    signInAgain: [],
    usable: [],
}

function Action({ run }: { run: () => Promise<string> }) {
    const proof = useProof()
    const action = useMutation({ mutationFn: run })
    const start = () => action.mutate(undefined, { onError: proof.orAsk(start) })
    return (
        <>
            <button onClick={start}>Add a way</button>
            {action.isSuccess && <p>Done</p>}
            {action.isError && !proof.asking && <p role="alert">{action.error.message}</p>}
            <ProofDialog proof={proof} why="A new way to sign in needs it." />
        </>
    )
}

function show(run: () => Promise<string>) {
    render(
        <QueryClientProvider
            client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
        >
            <Action run={run} />
        </QueryClientProvider>,
    )
}

const needsProof = () =>
    new Refused(403, "Confirm first that it is you.", { code: "forbidden", prove: true })

describe("The Confirm that it is you dialog", () => {
    it("opens when kam wants a proof, and runs the action again after it", async () => {
        vi.spyOn(authApi, "twoStep").mockResolvedValue(withPassword)
        const prove = vi.spyOn(authApi, "twoStepProve").mockResolvedValue(undefined)
        const run = vi.fn().mockRejectedValueOnce(needsProof()).mockResolvedValue("ok")
        show(run)
        await userEvent.click(screen.getByRole("button", { name: "Add a way" }))
        const dialog = await screen.findByRole("dialog", { hidden: true })
        expect(dialog.hasAttribute("data-open")).toBe(true)
        expect(await within(dialog).findByText("Confirm that it is you")).toBeTruthy()
        expect(within(dialog).getByText(/A new way to sign in needs it\./)).toBeTruthy()
        const password = await within(dialog).findByLabelText("Password")
        fireEvent.change(password, { target: { value: "secret" } })
        fireEvent.submit(password.closest("form")!)
        await waitFor(() => expect(prove).toHaveBeenCalled())
        expect(prove.mock.calls[0][0]).toMatchObject({ body: { password: "secret" } })
        expect(await screen.findByText("Done")).toBeTruthy()
        expect(run).toHaveBeenCalledTimes(2)
        await waitFor(() => expect(dialog.hasAttribute("data-open")).toBe(false))
    })

    it("stays closed for any other refusal", async () => {
        show(() => Promise.reject(new Refused(403, "You may not do that.", { code: "forbidden" })))
        await userEvent.click(screen.getByRole("button", { name: "Add a way" }))
        expect((await screen.findByRole("alert")).textContent).toBe("You may not do that.")
        expect(screen.queryByRole("dialog", { hidden: true })).toBeNull()
    })
})
