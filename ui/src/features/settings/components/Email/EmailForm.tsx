import { useState, type ReactNode } from "react"
import type { EmailSMTPFormTlsEnum, EmailSettings, SaveEmailInput } from "@kam/api"
import { Button, DialogBody, DialogFooter } from "@kam/ui"
import { saveEmailOptions } from "../../../../shared/api/hooks/email"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { useSettingsChange } from "../../hooks/useSettingsChange"
import { More } from "../Kit/Layout"
import { Picker } from "../PilotSettings/Picker"

export type EmailKind = SaveEmailInput["kind"]

const providers = [
    { value: "smtp", label: "SMTP server" },
    { value: "ses", label: "Amazon SES" },
]

const encryptions = [
    { value: "", label: "Automatic: TLS on ports 465 and 2465, else STARTTLS" },
    { value: "tls", label: "TLS" },
    { value: "starttls", label: "STARTTLS" },
    { value: "none", label: "None (only without a password)" },
]

const Body = ({ dialog, children }: { dialog?: boolean; children: ReactNode }) =>
    dialog ? <DialogBody>{children}</DialogBody> : children
const Footer = ({ dialog, children }: { dialog?: boolean; children: ReactNode }) =>
    dialog ? (
        <DialogFooter>{children}</DialogFooter>
    ) : (
        <div className="flex justify-end gap-2">{children}</div>
    )

const savedHint = "Saved. Type to replace it"

/** The settings of one kind of mail. A secret is never shown: an empty field keeps the saved one. */
export function EmailForm({
    kind,
    saved,
    onDone,
    dialog,
}: {
    kind: EmailKind
    saved?: EmailSettings
    onDone?: () => void
    /** It is a dialog's body and footer. */
    dialog?: boolean
}) {
    const [form, setForm] = useState<SaveEmailInput>(() => ({
        kind,
        provider: saved?.provider ?? "smtp",
        from: saved?.from ?? "",
        smtp: {
            addr: saved?.smtp.addr,
            tls: saved?.smtp.tls as EmailSMTPFormTlsEnum,
            user: saved?.smtp.user,
        },
        ses: {
            region: saved?.ses.region,
            endpoint: saved?.ses.endpoint,
            accessKey: saved?.ses.accessKey,
        },
    }))
    const save = useSettingsChange(saveEmailOptions(), onDone)
    const kept = saved && !saved.unreadable && saved.provider === form.provider
    const smtp = (key: keyof NonNullable<SaveEmailInput["smtp"]>) => ({
        value: (form.smtp?.[key] as string) ?? "",
        onChange: (event: { target: { value: string } }) =>
            setForm({ ...form, smtp: { ...form.smtp, [key]: event.target.value } }),
    })
    const ses = (key: keyof NonNullable<SaveEmailInput["ses"]>) => ({
        value: form.ses?.[key] ?? "",
        onChange: (event: { target: { value: string } }) =>
            setForm({ ...form, ses: { ...form.ses, [key]: event.target.value } }),
    })
    const passwordKept = kept && saved.smtp.hasPassword && form.smtp?.user === saved.smtp.user
    const keyKept = kept && saved.ses.hasSecretKey && form.ses?.accessKey === saved.ses.accessKey
    const tokenKept =
        kept && saved.ses.hasSessionToken && form.ses?.accessKey === saved.ses.accessKey
    return (
        <form
            className={dialog ? "contents" : "grid gap-3"}
            onSubmit={(event) => {
                event.preventDefault()
                save.mutate(form)
            }}
        >
            <Body dialog={dialog}>
                {saved?.unreadable && (
                    <p className="text-ink-faint">
                        The saved password or keys were sealed with another KAM_SECRET_KEY. Enter
                        them again.
                    </p>
                )}
                <div className="grid gap-3 sm:grid-cols-2">
                    <div className="grid gap-1">
                        <span>Send with</span>
                        <Picker
                            label="Send with"
                            value={form.provider}
                            items={providers}
                            onChange={(provider) =>
                                setForm({
                                    ...form,
                                    provider: provider as SaveEmailInput["provider"],
                                })
                            }
                        />
                    </div>
                    <label>
                        Sender address
                        <input
                            type="email"
                            required
                            value={form.from}
                            placeholder="mail@example.org"
                            onChange={(event) => setForm({ ...form, from: event.target.value })}
                        />
                    </label>
                </div>
                {form.provider === "smtp" ? (
                    <div className="grid gap-3 sm:grid-cols-2">
                        <label className="sm:col-span-2">
                            Mail server
                            <input
                                {...smtp("addr")}
                                required
                                spellCheck={false}
                                placeholder="smtp.example.org:587"
                            />
                        </label>
                        <label>
                            User
                            <input {...smtp("user")} autoComplete="off" spellCheck={false} />
                        </label>
                        <label>
                            Password
                            <input
                                {...smtp("password")}
                                type="password"
                                autoComplete="new-password"
                                placeholder={passwordKept ? savedHint : ""}
                            />
                        </label>
                        <div className="sm:col-span-2">
                            <More title="Encryption">
                                <Picker
                                    label="Encryption"
                                    value={form.smtp?.tls ?? ""}
                                    items={encryptions}
                                    onChange={(tls) =>
                                        setForm({
                                            ...form,
                                            smtp: {
                                                ...form.smtp,
                                                tls: tls as EmailSMTPFormTlsEnum,
                                            },
                                        })
                                    }
                                />
                            </More>
                        </div>
                    </div>
                ) : (
                    <div className="grid gap-3 sm:grid-cols-2">
                        <label>
                            Region
                            <input
                                {...ses("region")}
                                required
                                spellCheck={false}
                                placeholder="eu-west-1"
                            />
                        </label>
                        <label>
                            Access key
                            <input
                                {...ses("accessKey")}
                                required
                                autoComplete="off"
                                spellCheck={false}
                            />
                        </label>
                        <label className="sm:col-span-2">
                            Secret key
                            <input
                                {...ses("secretKey")}
                                type="password"
                                autoComplete="new-password"
                                required={!keyKept}
                                placeholder={keyKept ? savedHint : ""}
                            />
                        </label>
                        <p className="text-ink-faint sm:col-span-2">
                            Use the keys of a user that may only call ses:SendEmail.
                        </p>
                        <div className="sm:col-span-2">
                            <More title="Temporary keys and a private endpoint">
                                <div className="grid gap-3 sm:grid-cols-2">
                                    <label>
                                        Session token
                                        <input
                                            {...ses("sessionToken")}
                                            type="password"
                                            autoComplete="new-password"
                                            placeholder={
                                                tokenKept ? savedHint : "Only for temporary keys"
                                            }
                                        />
                                    </label>
                                    <label>
                                        Endpoint
                                        <input
                                            {...ses("endpoint")}
                                            type="url"
                                            spellCheck={false}
                                            placeholder="https://email.eu-west-1.amazonaws.com"
                                        />
                                    </label>
                                </div>
                            </More>
                        </div>
                    </div>
                )}
                <ErrorText error={save.error} />
            </Body>
            <Footer dialog={dialog}>
                <Button type="submit" disabled={save.isPending}>
                    {save.isPending ? "Saving…" : "Save"}
                </Button>
            </Footer>
        </form>
    )
}
