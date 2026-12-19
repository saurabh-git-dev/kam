import { useEffect, useRef, type ReactNode } from "react"
import { useMutation } from "@tanstack/react-query"
import type { SecondSteps } from "../../../../shared/api/hooks/auth"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { quiet } from "../../../sign-in/AuthPage"

/** Sends a code by email once when it opens, and again when asked; the form for the code is its child. */
export function EmailCode({
    paths,
    address,
    children,
}: {
    paths: SecondSteps
    address: string
    children: ReactNode
}) {
    const ask = useMutation({ mutationFn: paths.mail })
    const { mutate } = ask
    // Once, also when React runs the effect twice in development.
    const asked = useRef(false)
    useEffect(() => {
        if (!asked.current) mutate()
        asked.current = true
    }, [mutate])
    let status = "We sent a code to " + address + ". It works for 10 minutes."
    if (ask.isPending) status = "Sending a code…"
    if (ask.isError) status = ""
    return (
        <>
            <p role="status" className="text-center text-sm text-muted">
                {status}
            </p>
            <ErrorText error={ask.error} />
            {children}
            <button
                type="button"
                className={quiet}
                disabled={ask.isPending}
                onClick={() => ask.mutate()}
            >
                Send a new code
            </button>
        </>
    )
}
