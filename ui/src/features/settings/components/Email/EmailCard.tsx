import { useState } from "react"
import type { EmailSettings } from "@kam/api"
import { Button, DialogDescription, DialogHeader, DialogTitle } from "@kam/ui"
import { removeEmailOptions } from "../../../../shared/api/hooks/email"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { confirm } from "../../../../shared/lib/confirm"
import { useSettingsChange } from "../../hooks/useSettingsChange"
import { Popup } from "../Kit/Dialog"
import { Summary } from "../Kit/Layout"
import { EmailForm, type EmailKind } from "./EmailForm"
import { SendTest } from "./SendTest"

const titles: Record<EmailKind, string> = {
    transactional: "Account email",
    notifications: "Notification email",
}

const removals: Record<EmailKind, { title: string; about: string; action: string }> = {
    transactional: {
        title: "Turn email off?",
        about: "No more invitations, password links or codes by email. Notifications by email stop too, unless they have settings of their own.",
        action: "Turn email off",
    },
    notifications: {
        title: "Send notifications like account email?",
        about: "The separate settings for notifications are removed, and notifications go out with the account email settings.",
        action: "Remove these settings",
    },
}

export const providerName = (one: EmailSettings) => (one.provider === "ses" ? "Amazon SES" : "SMTP")

function secretState(saved: EmailSettings) {
    if (saved.unreadable) return "Enter again"
    const secret = saved.provider === "ses" ? saved.ses.hasSecretKey : saved.smtp.hasPassword
    return secret ? "Saved" : "None"
}

/** The saved settings of one kind of mail, with a way to change, test and remove them. */
export function EmailCard({ kind, saved }: { kind: EmailKind; saved: EmailSettings }) {
    const [editing, setEditing] = useState(false)
    const remove = useSettingsChange(removeEmailOptions())
    return (
        <div className="grid gap-3">
            <Summary
                label={titles[kind]}
                className="mb-0"
                facts={[
                    { label: "Sends with", value: providerName(saved) },
                    {
                        label: saved.provider === "ses" ? "Region" : "Mail server",
                        value: saved.provider === "ses" ? saved.ses.region : saved.smtp.addr,
                    },
                    { label: "From", value: saved.from },
                    {
                        label: saved.provider === "ses" ? "Secret key" : "Password",
                        value: secretState(saved),
                        tone: saved.unreadable ? "bad" : undefined,
                    },
                ]}
            />
            <div className="flex flex-wrap gap-2">
                <Button variant="outline" onClick={() => setEditing(true)}>
                    Change
                </Button>
                <Button
                    variant="ghost"
                    disabled={remove.isPending}
                    onClick={() =>
                        confirm({ ...removals[kind], danger: kind === "transactional" }, () =>
                            remove.mutate({ kind }),
                        )
                    }
                >
                    {removals[kind].action}
                </Button>
            </div>
            <ErrorText error={remove.error} />
            <SendTest kind={kind} />
            <Popup value={editing || null} onClose={() => setEditing(false)}>
                {() => (
                    <>
                        <DialogHeader>
                            <DialogTitle>{titles[kind]}</DialogTitle>
                            <DialogDescription>
                                Leave a password or key empty to keep the saved one.
                            </DialogDescription>
                        </DialogHeader>
                        <EmailForm
                            dialog
                            kind={kind}
                            saved={saved}
                            onDone={() => setEditing(false)}
                        />
                    </>
                )}
            </Popup>
        </div>
    )
}
