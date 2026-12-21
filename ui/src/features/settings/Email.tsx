import { useQuery } from "@tanstack/react-query"
import { showEmailOptions } from "../../shared/api/hooks/settings"
import { Section, Steps, Summary } from "./components/Kit/Layout"
import { Listed } from "./components/Kit/Lists"
import { SendTest } from "./components/Email/SendTest"
import { LastError } from "./LastError"
import { productName } from "../../shared/lib/product"

export function Email() {
    const email = useQuery(showEmailOptions())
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
                            <SendTest />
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
