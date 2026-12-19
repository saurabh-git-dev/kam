import type { SignInWay } from "@kam/api"
import { useState } from "react"
import { useMutation, useQuery } from "@tanstack/react-query"
import { Button } from "@kam/ui"
import {
    settingsSteps,
    signInAgainOptions,
    twoStepOptions,
    twoStepProveOptions,
} from "../../../../shared/api/hooks/auth"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { LoadingRows } from "../../../../shared/components/Loading"
import { AuthForm, PasswordField, quiet } from "../../../sign-in/AuthPage"
import { CodeField } from "./CodeField"
import { EmailCode } from "./EmailCode"
import { Prove } from "./Prove"
import { ways } from "./ways"

/**
 * Asks someone who is signed in to confirm that it is them, as adding a second step does. onLeave runs before the browser
 * goes to sign in again at a provider, which sends it back to the security settings.
 */
export function ConfirmItsYou({ onDone, onLeave }: { onDone: () => void; onLeave?: () => void }) {
    const status = useQuery(twoStepOptions())
    if (status.isError) return <ErrorText error={status.error} />
    if (!status.data) return <LoadingRows label="Loading" rows={2} />
    const { available, on, usable, address, mailToConfirm, signInAgain } = status.data
    if (on)
        return <Prove methods={usable} address={address} paths={settingsSteps} onDone={onDone} />
    // Without a second step: signing in again at a linked provider, the password, or a code by email. With none of them,
    // signing out and in again is the proof.
    if (!available && !mailToConfirm && !signInAgain.length)
        return (
            <p>
                Sign out and sign in again. For a few minutes after signing in, you can do this
                without confirming.
            </p>
        )
    return (
        <div className="grid gap-4">
            {signInAgain.length > 0 && <SignInAgain providers={signInAgain} onLeave={onLeave} />}
            {(available || mailToConfirm) && (
                <ConfirmWithoutSteps
                    password={available}
                    email={mailToConfirm}
                    address={address}
                    onDone={onDone}
                />
            )}
        </div>
    )
}

function SignInAgain({ providers, onLeave }: { providers: SignInWay[]; onLeave?: () => void }) {
    const again = useMutation({
        ...signInAgainOptions(),
        onSuccess: ({ to }) => {
            onLeave?.()
            location.assign(to)
        },
    })
    return (
        <div className="grid gap-2">
            {providers.map((provider) => (
                <Button
                    key={provider.id}
                    variant="outline"
                    size="lg"
                    className="w-full"
                    disabled={again.isPending}
                    onClick={() => again.mutate(provider.id)}
                >
                    Sign in again with {provider.name}
                </Button>
            ))}
            <ErrorText error={again.error} />
        </div>
    )
}

function ConfirmWithoutSteps({
    password,
    email,
    address,
    onDone,
}: {
    password: boolean
    email: boolean
    address: string
    onDone: () => void
}) {
    // Someone without a password gets the code at once.
    const [byEmail, setByEmail] = useState(!password)
    const prove = useMutation({ ...twoStepProveOptions(), onSuccess: onDone })
    const form = byEmail ? (
        <EmailCode paths={settingsSteps} address={address}>
            <AuthForm
                action="Continue"
                busy={prove.isPending}
                error={prove.error?.message}
                onSubmit={({ code }) => prove.mutate({ kind: "email", code })}
            >
                <CodeField way="email" />
            </AuthForm>
        </EmailCode>
    ) : (
        <AuthForm
            action="Continue"
            busy={prove.isPending}
            error={prove.error?.message}
            onSubmit={prove.mutate}
        >
            <PasswordField />
        </AuthForm>
    )
    return (
        <div className="grid gap-4">
            {form}
            {password && email && (
                <button
                    type="button"
                    className={"border-t pt-4 " + quiet}
                    onClick={() => {
                        prove.reset()
                        setByEmail(!byEmail)
                    }}
                >
                    {byEmail ? "Use your password" : ways.email.use}
                </button>
            )}
        </div>
    )
}
