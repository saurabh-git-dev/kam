import { useState } from "react"
import type { ShowEmailAnswer } from "@kam/api"
import { useQuery } from "@tanstack/react-query"
import { Button } from "@kam/ui"
import { showEmailOptions } from "../../shared/api/hooks/email"
import { Advanced, Section, Step, Steps, Summary, type Fact } from "./components/Kit/Layout"
import { Listed } from "./components/Kit/Lists"
import { EmailCard, providerName } from "./components/Email/EmailCard"
import { EmailForm } from "./components/Email/EmailForm"
import { LastError } from "./LastError"

export function Email() {
    const email = useQuery(showEmailOptions())
    return (
        <Section
            title="Email"
            about="Invitations, password links, sign-in codes and notifications go out by email."
        >
            <Listed list={email}>
                {({ transactional, notifications, failure }) => (
                    <>
                        <Summary facts={facts(transactional, notifications, failure)} />
                        <LastError of="email" />
                        {transactional ? (
                            <EmailCard kind="transactional" saved={transactional} />
                        ) : (
                            <SetUp />
                        )}
                        <Advanced title="Separate settings for notifications" className="mt-8">
                            <p className="text-ink-faint">
                                Notifications, digests and reminders can go out another way than
                                account email, such as from another address or provider. Without
                                these, they use the account email settings.
                            </p>
                            {notifications ? (
                                <EmailCard kind="notifications" saved={notifications} />
                            ) : (
                                <NotificationSetUp />
                            )}
                        </Advanced>
                    </>
                )}
            </Listed>
        </Section>
    )
}

function facts(
    transactional: ShowEmailAnswer["transactional"],
    notifications: ShowEmailAnswer["notifications"],
    failure: string,
): Fact[] {
    if (!transactional)
        return [
            { label: "Email", value: "Not set up", tone: "off" },
            {
                label: "Notifications",
                value: notifications
                    ? providerName(notifications) + ", their own settings"
                    : "None",
            },
        ]
    return [
        { label: "Email", value: failure ? "Failing" : "On", tone: failure ? "bad" : "good" },
        { label: "Account email", value: providerName(transactional) },
        {
            label: "Notifications",
            value: notifications
                ? providerName(notifications) + ", their own settings"
                : "Like account email",
        },
    ]
}

function SetUp() {
    return (
        <Steps label="Set up email">
            <Step number={1} title="Choose how to send">
                <EmailForm kind="transactional" />
            </Step>
            <Step number={2} title="Send a test message" />
        </Steps>
    )
}

function NotificationSetUp() {
    const [open, setOpen] = useState(false)
    if (!open)
        return (
            <div>
                <Button variant="outline" onClick={() => setOpen(true)}>
                    Add notification settings
                </Button>
            </div>
        )
    return <EmailForm kind="notifications" onDone={() => setOpen(false)} />
}
