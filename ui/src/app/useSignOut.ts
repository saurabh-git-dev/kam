import { useMutation } from "@tanstack/react-query"
import { useNavigate } from "@tanstack/react-router"
import { useState } from "react"
import { logoutOptions } from "../shared/api/hooks/auth"
import { confirm } from "../shared/lib/confirm"
import { removeDrafts } from "../shared/lib/drafts"
import { productName } from "../shared/lib/product"
import { client } from "./client"
import { forgetCopy } from "./localCopy"

/** Stops and removes comments on their way, before the page may leave for the provider's. */
async function forgetComments() {
    try {
        const { commentOutbox } = await import("../features/items/commentOutbox")
        await commentOutbox.clear()
    } catch {
        // They only show to who wrote them, and go after two days.
    }
}

/** Signing out. Signed in through a provider that kam can sign out at as well, the person chooses. */
export function useSignOut(at: string | undefined) {
    const navigate = useNavigate()
    const [failed, setFailed] = useState(false)
    const logoutCall = useMutation(logoutOptions())
    async function signOut(atProvider: boolean) {
        setFailed(false)
        try {
            const answer = await logoutCall.mutateAsync({ provider: atProvider })
            client.clear()
            forgetCopy()
            removeDrafts()
            await forgetComments()
            void import("../features/pilot/pilotAnswer").then((m) => m.leaveAnswers())
            if (answer?.to) location.assign(answer.to)
            else await navigate({ to: "/login", replace: true })
        } catch {
            setFailed(true)
        }
    }
    function logout() {
        if (!at) return signOut(false)
        confirm(
            {
                title: "Sign out of " + at + " too?",
                about: `You signed in with ${at}. ${productName} can sign you out there as well.`,
                action: "Sign out of both",
                other: { action: `${productName} only`, go: () => signOut(false) },
            },
            () => signOut(true),
        )
    }
    return { logout, failed }
}
