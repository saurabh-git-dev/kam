import { useMutation } from "@tanstack/react-query"
import { useNavigate } from "@tanstack/react-router"
import { useState } from "react"
import { logoutOptions } from "../shared/api/hooks/auth"
import { confirm } from "../shared/lib/confirm"
import { forgetDrafts } from "../shared/lib/drafts"
import { productName } from "../shared/lib/product"
import { client } from "./client"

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
            forgetDrafts()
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
