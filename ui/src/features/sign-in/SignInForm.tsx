import type { PendingLinkAnswer } from "@kam/api"
import { Suspense, useState, type ReactNode } from "react"
import { useMutation, useQuery } from "@tanstack/react-query"
import { Navigate } from "@tanstack/react-router"
import { Button, Skeleton } from "@kam/ui"
import { loginOptions, showSetupOptions, signInOptionsOptions } from "../../shared/api/hooks/auth"
import { signIns } from "../../providers/registry"
import { Refused } from "../../shared/lib/request"
import { AuthForm, AuthPage, bigLink, PasswordField, quiet } from "./AuthPage"
import { ForgotPassword } from "./ForgotPassword"
import { SecondStep } from "./lazySteps"
import { productName } from "../../shared/lib/product"

const reasons: Record<string, string> = {
    provider: "That sign-in provider is not available now. Try again later, or use another way.",
    account: `There is no active ${productName} account for you. Ask the person who runs ${productName} to add you.`,
    role: `Your account has no access. Ask the person who runs ${productName}.`,
    from: `This account is not from a company or an organization that may sign in here. Use another account, or ask the person who runs ${productName}.`,
    email: "The provider did not confirm your email address. Confirm it there, then try again.",
}

export function SignInForm({
    title,
    about,
    offer,
    onBack,
    onProvider,
    onDone,
}: {
    title: string
    about?: ReactNode
    offer?: PendingLinkAnswer
    onBack?: () => void
    onProvider?: () => void
    onDone: () => void | Promise<unknown>
}) {
    const everyone = useQuery({ ...signInOptionsOptions(), enabled: !offer })
    // The account found has its own ways in: only those show, and nothing to reset or set up.
    const options = offer
        ? { providers: offer.providers, password: offer.password, reset: false, setup: false }
        : everyone.data
    const setup = useQuery({ ...showSetupOptions(), enabled: !!options?.setup })
    const [reason] = useState(() => new URLSearchParams(location.search).get("error"))
    const [forgot, setForgot] = useState(false)
    const signIn = useMutation({
        ...loginOptions(),
        onSuccess: (answer) => {
            if (!answer) return onDone()
        },
    })
    const wrong = (signIn.error as Refused | null)?.status === 401
    const failure = wrong ? "The username, email or password is not right." : signIn.error?.message
    const providers = options?.providers ?? []
    if (signIn.data)
        return (
            <Suspense fallback={null}>
                <SecondStep next={signIn.data} onBack={signIn.reset} onDone={onDone} />
            </Suspense>
        )
    // Nobody has an account on a new kam yet, unless a provider makes them one.
    if (setup.data?.fresh && !providers.length) return <Navigate to="/setup" replace />
    if (forgot) return <ForgotPassword onBack={() => setForgot(false)} />
    return (
        <AuthPage title={title} about={about}>
            {reason && !signIn.isError && (
                <p
                    role="alert"
                    className="rounded-lg bg-[color-mix(in_srgb,#df5966_12%,transparent)] px-3! py-2.5!"
                >
                    {reasons[reason] ?? "Sign-in with the provider did not work. Try again."}
                </p>
            )}
            {everyone.isPending && !offer && (
                <div role="status" aria-label="Loading sign-in options" className="grid gap-4">
                    <Skeleton className="h-9" />
                    <Skeleton className="h-9" />
                    <Skeleton className="h-9" />
                </div>
            )}
            {everyone.isError && !offer && (
                <p role="alert">
                    {everyone.error.message}{" "}
                    <button className="underline" onClick={() => everyone.refetch()}>
                        Try again
                    </button>
                </p>
            )}
            {providers.length > 0 && (
                <div className="grid gap-2">
                    {providers.map((provider) => {
                        const Mark = signIns.find((one) => one.kind === provider.kind)?.Mark
                        return (
                            <a
                                key={provider.id}
                                className={bigLink("outline")}
                                href={"/api/auth/" + provider.kind + "/start/" + provider.id}
                                onClick={onProvider}
                            >
                                {Mark && <Mark />}
                                Continue with {provider.name}
                            </a>
                        )
                    })}
                </div>
            )}
            {providers.length > 0 && options?.password && (
                <p className="flex items-center gap-2.5 text-xs text-muted-foreground before:flex-1 before:border-t before:content-[''] after:flex-1 after:border-t after:content-['']">
                    or
                </p>
            )}
            {options?.password && (
                <AuthForm
                    action="Sign in"
                    busy={signIn.isPending}
                    error={failure}
                    onSubmit={signIn.mutate}
                >
                    <label>
                        Username or email
                        <input
                            name="login"
                            autoComplete="username"
                            autoCapitalize="none"
                            spellCheck={false}
                            autoFocus={providers.length === 0}
                            required
                        />
                    </label>
                    <PasswordField />
                </AuthForm>
            )}
            {options?.reset && (
                <button type="button" className={quiet} onClick={() => setForgot(true)}>
                    Forgot your password?
                </button>
            )}
            {options?.setup && (
                <a className={quiet} href="/setup">
                    Set up this {productName}
                </a>
            )}
            {offer && !offer.password && !offer.providers.length && (
                <p role="alert">
                    That account has no way to sign in here. Ask the person who runs {productName}.
                </p>
            )}
            {onBack && (
                <Button variant="outline" size="lg" className="w-full" onClick={onBack}>
                    Back
                </Button>
            )}
        </AuthPage>
    )
}
