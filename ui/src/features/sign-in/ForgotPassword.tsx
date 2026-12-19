import { useMutation } from "@tanstack/react-query"
import { forgotPasswordOptions } from "../../shared/api/hooks/auth"
import { AuthForm, AuthPage, quiet } from "./AuthPage"
import { productName } from "../../shared/lib/product"

/** Asks for a link to choose a new password. It never says whether the account exists. */
export function ForgotPassword({ onBack }: { onBack: () => void }) {
    const ask = useMutation(forgotPasswordOptions())
    const back = (
        <button type="button" className={quiet} onClick={onBack}>
            Back to sign in
        </button>
    )
    if (ask.isSuccess)
        return (
            <AuthPage
                title="Check your email"
                about={`If that account exists, a link to choose a new password is on its way. It works for 30 minutes. Nothing there? Ask the person who runs ${productName}.`}
            >
                {back}
            </AuthPage>
        )
    return (
        <AuthPage
            title="Forgot your password?"
            about={`${productName} sends you a link to choose a new one.`}
        >
            <AuthForm
                action="Send link"
                busy={ask.isPending}
                error={ask.error?.message}
                onSubmit={ask.mutate}
            >
                <label>
                    Username or email
                    <input
                        name="login"
                        autoComplete="username"
                        autoCapitalize="none"
                        spellCheck={false}
                        required
                        autoFocus
                    />
                </label>
            </AuthForm>
            {back}
        </AuthPage>
    )
}
