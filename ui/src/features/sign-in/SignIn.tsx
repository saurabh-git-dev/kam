import type { NextStep } from "@kam/api"
import { useMutation, useQuery } from "@tanstack/react-query"
import { Skeleton } from "@kam/ui"
import { cancelPendingLinkOptions, pendingLinkOptions } from "../../shared/api/hooks/auth"
import { AuthPage, bigLink } from "./AuthPage"
import { SignInForm } from "./SignInForm"
import { productName } from "../../shared/lib/product"

export { AuthForm, AuthPage, PasswordField } from "./AuthPage"
export { ChoosePassword } from "./ChoosePassword"

export type Next = NextStep | null

export function SignIn({
    title = `Sign in to ${productName}`,
    onProvider,
    onDone,
}: {
    title?: string
    onProvider?: () => void
    onDone: () => void | Promise<unknown>
}) {
    // A provider's sign-in that found an existing account waits until that account signs in. The server sends it to
    // /link-account, so nowhere else can a link be pending.
    const linking = location.pathname === "/link-account"
    const pending = useQuery({ ...pendingLinkOptions(), enabled: linking })
    const back = useMutation({
        ...cancelPendingLinkOptions(),
        onSettled: () => location.assign("/login"),
    })
    if (linking && pending.isPending)
        return (
            <AuthPage title={title}>
                <Skeleton className="h-28" />
            </AuthPage>
        )
    if (pending.data)
        return (
            <SignInForm
                title={"Link " + pending.data.provider}
                about={
                    <>
                        An account for <strong>{pending.data.name}</strong> already exists with this
                        email. To link this {pending.data.provider} sign-in to it, sign in to that
                        account first.
                    </>
                }
                offer={pending.data}
                onBack={() => back.mutate()}
                onDone={() =>
                    location.assign(
                        "/settings/security?link=joined&provider=" + pending.data.providerId,
                    )
                }
            />
        )
    if (linking)
        return (
            <AuthPage
                title="Link a sign-in"
                about="That took longer than 10 minutes, or it was used already. Nothing was linked."
            >
                <a className={bigLink()} href="/login">
                    Back to sign in
                </a>
            </AuthPage>
        )
    return <SignInForm title={title} onProvider={onProvider} onDone={onDone} />
}
