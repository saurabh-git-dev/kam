import type { SetupRootInput } from "@kam/api"
import { Suspense, useState } from "react"
import { useMutation } from "@tanstack/react-query"
import { Button, Skeleton } from "@kam/ui"
import { setupRootOptions } from "../../shared/api/hooks/auth"
import { AuthForm, AuthPage, PasswordField } from "./AuthPage"
import { SecondStep, SetupRestore } from "./lazySteps"
import { productName } from "../../shared/lib/product"

// The first account. Only someone who can read the server log has the code.
export function SetUp() {
    const [restoring, setRestoring] = useState(false)
    const start = useMutation(setupRootOptions())
    if (start.data)
        return (
            <Suspense fallback={null}>
                <SecondStep
                    next={start.data}
                    onBack={() => location.assign("/login")}
                    onDone={() => location.assign("/")}
                />
            </Suspense>
        )
    if (restoring)
        return (
            <AuthPage
                title="Restore from a backup"
                about={`${productName} reads the database backups in your S3 storage. Files aren't copied back: ${productName} uses the storage in its KAM_S3_ settings.`}
            >
                <Suspense fallback={<Skeleton className="h-40" />}>
                    <SetupRestore onEmpty={() => setRestoring(false)} />
                </Suspense>
            </AuthPage>
        )
    return (
        <AuthPage
            title={`Set up this ${productName}`}
            about="Create the first account. It gets the role Root, which may do everything."
        >
            <Button
                variant="outline"
                size="lg"
                className="w-full"
                onClick={() => setRestoring(true)}
            >
                Restore from a backup instead
            </Button>
            <AuthForm
                action="Create account"
                busy={start.isPending}
                error={start.error?.message}
                onSubmit={(fields) =>
                    start.mutate({
                        code: fields.code,
                        name: fields.name,
                        email: fields.email,
                        password: fields.password,
                    } satisfies SetupRootInput)
                }
            >
                <label>
                    Setup code
                    <input
                        name="code"
                        autoComplete="off"
                        spellCheck={false}
                        aria-describedby="code-help"
                        required
                        autoFocus
                    />
                    <small id="code-help" className="font-normal text-muted-foreground">
                        {productName} writes it to the server log at every start.
                    </small>
                </label>
                <label>
                    Name
                    <input name="name" autoComplete="name" maxLength={120} required />
                </label>
                <label>
                    Email
                    <input name="email" type="email" autoComplete="username" required />
                </label>
                <PasswordField fresh />
            </AuthForm>
        </AuthPage>
    )
}
