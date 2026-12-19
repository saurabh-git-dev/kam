import { useEffect, useRef, useState } from "react"
import { useMutation } from "@tanstack/react-query"
import {
    authKeys,
    myPasswordLinkOptions,
    unlinkMyProviderOptions,
} from "../../../shared/api/hooks/auth"
import { useAction } from "../../../shared/api/useAction"
import { pendingKey, proveResult, useLink, useLinked, type Pending } from "../linking"
import { useProof } from "./useProof"

/**
 * The ways someone signs in, and linking, unlinking and choosing a password. Linking and choosing a password need a
 * recent sign-in or confirmation, as adding a second step does: `proof` asks for it, and what they did goes on after.
 */
export function useMyProviders() {
    const linked = useLinked()
    const link = useLink()
    const unlink = useAction(unlinkMyProviderOptions(), [authKeys.myProviders()])
    // The answer is the page where the person chooses the password.
    const password = useMutation({
        ...myPasswordLinkOptions(),
        onSuccess: (answer) => location.assign(answer.link),
    })
    const proof = useProof()
    const [pending, setPending] = useState<Pending | null>(null)
    const startLink = (id: string) => {
        setPending({ link: id })
        link.mutate(id, { onError: proof.orAsk(() => startLink(id)) })
    }
    const startPassword = () => {
        setPending({ password: true })
        password.mutate(undefined, { onError: proof.orAsk(startPassword) })
    }
    // Back from signing in again: what they were doing goes on, once.
    const resumed = useRef(false)
    useEffect(() => {
        if (resumed.current) return
        resumed.current = true
        const saved = sessionStorage.getItem(pendingKey)
        sessionStorage.removeItem(pendingKey)
        if (!saved || proveResult() !== "done") return
        const doing = JSON.parse(saved) as Pending
        if ("link" in doing) startLink(doing.link)
        else startPassword()
    })
    // Before the browser goes to sign in again at a provider, which sends it back here.
    const remember = () => pending && sessionStorage.setItem(pendingKey, JSON.stringify(pending))
    return {
        linked,
        link,
        unlink,
        password,
        proof,
        startLink,
        startPassword,
        remember,
        /** Why the proof is asked for, from what the person is doing. */
        why:
            pending && "password" in pending
                ? "Setting your password needs it."
                : "Linking an account needs it.",
    }
}
