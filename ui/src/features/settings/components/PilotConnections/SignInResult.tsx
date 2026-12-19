import { useState } from "react"

/** After a sign-in at another service, kam comes back with ?connection=done or with what failed. */
export function SignInResult() {
    const [shown] = useState(() => new URLSearchParams(location.search).get("connection"))
    if (!shown) return null
    if (shown === "done")
        return (
            <p role="status" className="mb-3">
                You are signed in.
            </p>
        )
    return (
        <p role="alert" className="mb-3">
            The sign-in did not finish. Try again.
        </p>
    )
}
