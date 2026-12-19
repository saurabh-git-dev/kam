import { useMutation, useQuery } from "@tanstack/react-query"
import { linkMyProviderOptions, myProvidersOptions } from "../../shared/api/hooks/auth"
import { productName } from "../../shared/lib/product"

// What linking a provider and confirming at one share: how it ended, and the calls.

// How linking ended, from the address the provider sent the person back to.
export const linkResults: Record<string, string> = {
    done: "Linked. You can sign in with it now.",
    taken: `That account belongs to another person in ${productName} already.`,
    from: "That account is not from a company or an organization that may sign in here.",
    session: "Your session ended while you were away. Sign in again, then link it.",
    prove: "That took longer than 10 minutes. Link it again, and confirm that it is you.",
    failed: "Linking failed. Try again later.",
}

// How signing in again at a provider to confirm that it is them ended.
export const proveResults: Record<string, string> = {
    done: "Confirmed. For 10 minutes you can add a way to sign in without confirming again.",
    stale: "The provider did not ask you to sign in again. Try again, or confirm another way.",
    other: "That was another account at the provider. Sign in with the one linked here.",
    session: "Your session ended while you were away. Sign in again.",
    failed: "Confirming failed. Try again later.",
}
export const proveResult = () => new URLSearchParams(location.search).get("prove") ?? ""

// What someone was doing when they left to sign in again at a provider. It goes on when they come back confirmed.
export type Pending = { link: string } | { password: true }
export const pendingKey = "kam-after-confirming"

export const useLinked = () => useQuery(myProvidersOptions())
// Linking goes to the provider, which sends the person back here.
export const useLink = () =>
    useMutation({ ...linkMyProviderOptions(), onSuccess: ({ to }) => location.assign(to) })
export const linkResult = () => linkResults[new URLSearchParams(location.search).get("link") ?? ""]

// After signing in to link a provider's sign-in to this account (ATL-238): whether it is linked now.
export function joinedResult(providers: { id: string; name: string }[]) {
    const query = new URLSearchParams(location.search)
    if (query.get("link") !== "joined") return undefined
    const joined = providers.find((one) => one.id === query.get("provider"))
    return joined
        ? joined.name + " is linked to your account. You can sign in with it from now on."
        : "It was not linked: that took longer than 10 minutes. Link it below."
}
