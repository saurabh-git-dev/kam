import { useQuery } from "@tanstack/react-query"
import { Button, Skeleton } from "@kam/ui"
import { showEmailOptions } from "../../../shared/api/hooks/settings"
import { ErrorText } from "../../../shared/components/ErrorText"
import type { Me } from "../../../shared/lib/me"
import { productName } from "../../../shared/lib/product"
import { AuthPage } from "../../sign-in/AuthPage"
import { SendTest } from "../../settings/components/Email/SendTest"
import type { StepProps } from "../hooks/useSetupStep"
import { Next, Skip } from "./Skip"

export function EmailCheck({ me, steps }: StepProps & { me: Me }) {
    const email = useQuery(showEmailOptions())
    if (!email.data)
        return (
            <AuthPage title="Email">
                {email.error ? <ErrorText error={email.error} /> : <Skeleton className="h-24" />}
                <Skip steps={steps} />
            </AuthPage>
        )
    if (email.data.on)
        return (
            <AuthPage
                title="Email"
                about={`${productName} sends from ${email.data.about?.from}. See if a message reaches you.`}
            >
                <SendTest to={me.email} next={<Next steps={steps}>Continue</Next>} />
                <Skip steps={steps} />
            </AuthPage>
        )
    return (
        <AuthPage title="Email" about="Email is not set up on this server. You can add it later.">
            <div className="grid gap-3">
                <p>Without it, {productName} can’t send:</p>
                <ul className="grid list-disc gap-1 pl-4.5">
                    <li>invitations, so you give people a link yourself</li>
                    <li>links to reset a forgotten password</li>
                    <li>notifications by email</li>
                </ul>
                <p>
                    To add it, set <code className="wrap-anywhere">KAM_EMAIL_PROVIDER</code> and{" "}
                    <code className="wrap-anywhere">KAM_EMAIL_FROM</code> on the server and restart{" "}
                    {productName}.
                </p>
            </div>
            <Button
                size="lg"
                className="w-full"
                disabled={email.isFetching}
                onClick={() => email.refetch()}
            >
                Check again
            </Button>
            <Skip steps={steps} />
        </AuthPage>
    )
}
