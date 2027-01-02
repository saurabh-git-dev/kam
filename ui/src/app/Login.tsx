import { lazy, Suspense } from "react"
import { useNavigate } from "@tanstack/react-router"
import { useMe } from "../shared/lib/me"
import { authKeys } from "../shared/api/hooks/auth"
import { LoadingApp } from "../shared/components/Loading"
import { Refused } from "../shared/lib/request"
import { client } from "./client"
import { productName } from "../shared/lib/product"

// Signing in and linking Slack load when they show, not with the first screen.
const SignIn = lazy(() => import("../features/sign-in/SignIn").then((m) => ({ default: m.SignIn })))
const SlackPersonalAccount = lazy(() =>
    import("../features/integrations/SlackPersonalAccount").then((m) => ({
        default: m.SlackPersonalAccount,
    })),
)

// Where to go on after a sign-in with a provider, which always comes back to the start page.
export const returnKey = "kam.signInReturn"

export function Login({ slackConnect = false }: { slackConnect?: boolean }) {
    const navigate = useNavigate()
    return (
        <Suspense fallback={<LoadingApp />}>
            <SignIn
                title={slackConnect ? "Sign in to link Slack" : undefined}
                onProvider={() => {
                    if (slackConnect || location.pathname === "/authorize")
                        sessionStorage.setItem(
                            returnKey,
                            location.pathname + location.search + location.hash,
                        )
                }}
                onDone={async () => {
                    await client.invalidateQueries({ queryKey: authKeys.me() })
                    if (!slackConnect && location.pathname === `${import.meta.env.BASE_URL}login`)
                        await navigate({ to: "/", replace: true })
                }}
            />
        </Suspense>
    )
}

export function SlackConnect({ workspace }: { workspace: string }) {
    const person = useMe()
    const token = new URLSearchParams(location.hash.slice(1)).get("slack-connect")
    if (!token || !/^[A-Za-z0-9_-]{32,1024}$/.test(token))
        return (
            <main className="p-8" role="alert">
                Send <code>connect</code> to the {productName} app in Slack for a new link.
            </main>
        )
    if (person.isPending)
        return (
            <main className="p-8" role="status">
                Checking your {productName} account...
            </main>
        )
    if (person.isError)
        return (person.error as Refused).status === 401 ? (
            <Login slackConnect />
        ) : (
            <main className="p-8" role="alert">
                {productName} is temporarily unavailable.
            </main>
        )
    return (
        <main className="mx-auto max-w-lg p-6">
            <p className="mb-4 text-sm text-ink-faint">
                Signed in to {productName} as {person.data.email}
            </p>
            <Suspense>
                <SlackPersonalAccount workspace={workspace} connectToken={token} />
            </Suspense>
        </main>
    )
}
