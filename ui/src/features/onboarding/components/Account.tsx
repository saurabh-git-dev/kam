import type { SetupRootInput } from "@kam/api"
import { AuthForm, AuthPage, PasswordField, quiet } from "../../sign-in/AuthPage"
import { CodeField } from "./CodeField"

export function Account({
    needsCode,
    busy,
    error,
    onBack,
    onSubmit,
}: {
    needsCode: boolean
    busy: boolean
    error?: string
    onBack: () => void
    onSubmit: (account: SetupRootInput) => void
}) {
    return (
        <AuthPage title="Your account" about="It gets the role Root, which may do everything.">
            <AuthForm
                action="Create account"
                busy={busy}
                error={error}
                onSubmit={({ code, name, email, password }) =>
                    onSubmit({ code, name, email, password })
                }
            >
                {needsCode && <CodeField />}
                <label>
                    Name
                    <input
                        name="name"
                        autoComplete="name"
                        maxLength={120}
                        required
                        autoFocus={!needsCode}
                    />
                </label>
                <label>
                    Email
                    <input name="email" type="email" autoComplete="username" required />
                </label>
                <PasswordField fresh />
            </AuthForm>
            <button type="button" className={quiet} onClick={onBack}>
                Back
            </button>
        </AuthPage>
    )
}
