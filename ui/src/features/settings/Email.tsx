import { useQuery } from "@tanstack/react-query"
import { Button } from "@kam/ui"
import { showEmailOptions, testEmailOptions } from "../../shared/api/hooks/settings"
import { ErrorText } from "../../shared/components/ErrorText"
import { fieldsOf, useChange } from "./hooks/useSettings"
import { Section, Steps, Summary } from "./components/Kit/Layout"
import { Listed } from "./components/Kit/Lists"
import { LastError } from "./LastError"
import { productName } from "../../shared/lib/product"

/** Email for notifications and passwords. It is set up on the server; here it is shown and tested. */
export function Email() {
    const email = useQuery(showEmailOptions())
    const test = useChange(testEmailOptions())
    return (
        <Section
            title="Email"
            about="Used for notifications and for new passwords. It is set up on the server."
        >
            <Listed list={email}>
                {({ on, about, failure }) =>
                    on && about ? (
                        <>
                            <Summary
                                facts={[
                                    {
                                        label: "Email",
                                        value: failure ? "Failing" : "On",
                                        tone: failure ? "bad" : "good",
                                    },
                                    { label: "Provider", value: about.provider },
                                    { label: "Server", value: about.server },
                                    { label: "From", value: about.from },
                                ]}
                            />
                            <LastError of="email" />
                            <form
                                className="flex max-w-md items-end gap-2"
                                onSubmit={(event) => test.mutate({ to: fieldsOf(event).to })}
                            >
                                <label className="flex-1">
                                    Send a test message to
                                    <input name="to" type="email" required />
                                </label>
                                <Button
                                    type="submit"
                                    variant="outline"
                                    className="h-9"
                                    disabled={test.isPending}
                                >
                                    {test.isPending ? "Sending…" : "Send"}
                                </Button>
                            </form>
                            <ErrorText error={test.error} />
                            {test.isSuccess && (
                                <p role="status" className="mt-2 text-muted">
                                    Sent. Check that inbox.
                                </p>
                            )}
                        </>
                    ) : (
                        <>
                            <Summary
                                facts={[{ label: "Email", value: "Not set up", tone: "off" }]}
                            />
                            <Steps
                                label="Set up email"
                                steps={[
                                    {
                                        title: "Set KAM_EMAIL_PROVIDER and KAM_EMAIL_FROM on the server",
                                        about: "The README lists the rest, such as the address and the password of the mail server.",
                                    },
                                    { title: `Restart ${productName}` },
                                    { title: "Come back here and send a test message" },
                                ]}
                            />
                        </>
                    )
                }
            </Listed>
        </Section>
    )
}
