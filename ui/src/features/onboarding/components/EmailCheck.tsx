import { useQuery } from "@tanstack/react-query"
import { Skeleton } from "@kam/ui"
import { showEmailOptions } from "../../../shared/api/hooks/email"
import { ErrorText } from "../../../shared/components/ErrorText"
import type { Me } from "../../../shared/lib/me"
import { productName } from "../../../shared/lib/product"
import { AuthPage } from "../../sign-in/AuthPage"
import { EmailForm } from "../../settings/components/Email/EmailForm"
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
                about={`${productName} sends from ${email.data.transactional?.from}. See if a message reaches you.`}
            >
                <SendTest to={me.email} next={<Next steps={steps}>Continue</Next>} />
                <Skip steps={steps} />
            </AuthPage>
        )
    return (
        <AuthPage
            title="Email"
            about={`Set up how ${productName} sends email. You can also skip it and add it later.`}
        >
            <div className="grid gap-3">
                <p>Without it, {productName} can’t send:</p>
                <ul className="grid list-disc gap-1 pl-4.5">
                    <li>invitations, so you give people a link yourself</li>
                    <li>links to reset a forgotten password</li>
                    <li>notifications by email</li>
                </ul>
            </div>
            <EmailForm kind="transactional" />
            <Skip steps={steps} />
        </AuthPage>
    )
}
