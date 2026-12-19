import { useState } from "react"
import { useMutation, useQuery } from "@tanstack/react-query"
import { Button } from "@kam/ui"
import {
    logoutOptions,
    showPasswordLinkOptions,
    usePasswordLinkOptions,
} from "../../shared/api/hooks/auth"
import { ErrorText } from "../../shared/components/ErrorText"
import { Refused } from "../../shared/lib/request"
import { AuthForm, AuthPage, bigLink, PasswordField } from "./AuthPage"
import { productName } from "../../shared/lib/product"

// Opened from a link that someone who manages people, or kam, made. The token is in the part after #, which browsers do not send.
export function ChoosePassword() {
    const [token] = useState(() => location.hash.slice(1))
    const link = useQuery({
        ...showPasswordLinkOptions(token),
        enabled: !!token,
        staleTime: Infinity,
    })
    const save = useMutation(usePasswordLinkOptions())
    const signOut = useMutation({
        ...logoutOptions(),
        onSuccess: (answer) => location.assign(answer?.to || "/login"),
    })
    // Changed from their own account, so they stay signed in here.
    if (save.data?.signedIn)
        return (
            <AuthPage
                title="Password saved"
                about="You are still signed in here. Your other sessions were signed out."
            >
                <a className={bigLink()} href="/settings/security">
                    Continue
                </a>
                <Button
                    variant="outline"
                    size="lg"
                    className="w-full"
                    disabled={signOut.isPending}
                    onClick={() => signOut.mutate({})}
                >
                    Sign out
                </Button>
                <ErrorText error={signOut.error} />
            </AuthPage>
        )
    if (save.isSuccess)
        return (
            <AuthPage
                title="Password saved"
                about="Other sessions of this account were signed out."
            >
                <a className={bigLink()} href="/login">
                    Go to sign in
                </a>
            </AuthPage>
        )
    if (!token || link.error) {
        const told = token && (link.error as Refused).status !== 404
        return (
            <AuthPage
                title="This link does not work"
                about={
                    told
                        ? link.error?.message
                        : "It was used already, or it is too old. Ask for a new one."
                }
            >
                <a className={bigLink("outline")} href="/login">
                    Go to sign in
                </a>
            </AuthPage>
        )
    }
    return (
        <AuthPage
            title="Choose a password"
            about={link.data ? "For " + link.data.name : "Checking your link…"}
        >
            {link.data && (
                <AuthForm
                    action="Save password"
                    busy={save.isPending}
                    error={save.error?.message}
                    onSubmit={(fields) =>
                        save.mutate({ token, password: fields.password, code: fields.code })
                    }
                >
                    <PasswordField label="New password" fresh />
                    {link.data.code && (
                        <label>
                            {link.data.app
                                ? "Recovery code, or a code from your app"
                                : "Recovery code"}
                            <input
                                name="code"
                                autoComplete="off"
                                autoCapitalize="none"
                                spellCheck={false}
                                maxLength={24}
                                required
                            />
                            <small className="font-normal text-muted-foreground">
                                Your second step comes by email too, so this link alone is not
                                enough. No code? Ask the person who runs {productName} for a link.
                            </small>
                        </label>
                    )}
                </AuthForm>
            )}
        </AuthPage>
    )
}
