import { Suspense } from "react"
import { Button } from "@kam/ui"
import { LoadingWorkspace } from "../shared/components/Loading"
import { AuthPage, LinkRequired } from "./pages"
import { productName } from "../shared/lib/product"

/** What someone signed in sees before the workspace: no role yet, or accounts they must link first. */
export function Gate({
    email,
    mustLink,
    failed,
    retry,
    logout,
}: {
    email: string
    mustLink: boolean
    failed: boolean
    retry: () => void
    logout: () => void
}) {
    const error = failed && <p role="alert">Sign-out failed. Try again.</p>
    return (
        <Suspense fallback={<LoadingWorkspace />}>
            {mustLink ? (
                <AuthPage
                    title="Link your accounts"
                    about={
                        "You are signed in as " +
                        email +
                        ". Link these accounts to continue. You sign in at each one once."
                    }
                >
                    <LinkRequired />
                    {error}
                    <button className="mt-2 text-sm text-muted underline" onClick={logout}>
                        Sign out
                    </button>
                </AuthPage>
            ) : (
                <AuthPage
                    title="No access yet"
                    about={
                        "You are signed in as " +
                        email +
                        `. Ask the person who runs ${productName} to give you a role.`
                    }
                >
                    {error}
                    <Button size="lg" className="w-full" onClick={retry}>
                        Check again
                    </Button>
                    <Button variant="outline" size="lg" className="w-full" onClick={logout}>
                        Sign out
                    </Button>
                </AuthPage>
            )}
        </Suspense>
    )
}
