import type { SignInProvider } from "@kam/api"
import { useState } from "react"
import { useQuery } from "@tanstack/react-query"
import {
    Badge,
    buttonVariants,
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuTrigger,
} from "@kam/ui"
import { Plus } from "@kam/ui/icons"
import { listProvidersOptions } from "../../../../shared/api/hooks/settings"
import { count, useRules } from "../../hooks/useSettings"
import { LastErrorNote } from "../../LastError"
import { PausedSignIn } from "../../PausedSignIn"
import { Popup } from "../Kit/Dialog"
import { Section, Steps, Summary } from "../Kit/Layout"
import { Aside, List, Listed, RowButton, RowText } from "../Kit/Lists"
import { EditProvider } from "./EditProvider"
import { signIn, signIns } from "../../../../providers/registry"
import { newProvider } from "./providerKinds"
import { SecondSteps } from "./SecondSteps"
import { productName } from "../../../../shared/lib/product"

/** How people get in: the password, the second steps, and the sign-in providers. */
export function SignInMethods() {
    const rulesState = useRules()
    const { rules } = rulesState
    const list = useQuery(listProvidersOptions())
    const [open, setOpen] = useState<SignInProvider | null>(null)
    const providers = list.data?.providers
    const steps = rules.data
        ? [
              rules.data.stepApp && "Authenticator app",
              rules.data.stepPasskey && "Passkey",
              rules.data.stepEmail && "Email",
          ].filter(Boolean)
        : []
    return (
        <Section
            title="Sign-in methods"
            about="How people get in: with a password, or through a provider such as Google, GitHub or Keycloak. One way has to stay on."
            action={
                <DropdownMenu>
                    <DropdownMenuTrigger className={buttonVariants()}>
                        <Plus size={15} /> Add provider
                    </DropdownMenuTrigger>
                    <DropdownMenuContent align="end" className="w-52">
                        {signIns.map(({ kind, name, Mark }) => (
                            <DropdownMenuItem key={kind} onClick={() => setOpen(newProvider(kind))}>
                                <Mark size={16} />
                                {name}
                            </DropdownMenuItem>
                        ))}
                    </DropdownMenuContent>
                </DropdownMenu>
            }
        >
            {rules.data && providers && (
                <Summary
                    facts={[
                        {
                            label: "Password",
                            value: rules.data.passwordLogin ? "On" : "Off",
                            tone: rules.data.passwordLogin ? "good" : "off",
                        },
                        { label: "Second steps", value: steps.join(", ") || "None" },
                        {
                            label: "Providers",
                            value: providers.length
                                ? providers.filter((one) => one.enabled).length +
                                  " of " +
                                  providers.length +
                                  " on"
                                : "None",
                            tone: providers.some((one) => one.enabled) ? "good" : "off",
                        },
                    ]}
                />
            )}
            <PausedSignIn />
            <SecondSteps {...rulesState} />
            <h3 className="mb-3 font-semibold">Providers</h3>
            <Listed list={list}>
                {(data) =>
                    data.providers.length ? (
                        <List label="Providers">
                            {data.providers.map((one) => (
                                <RowButton key={one.id} onClick={() => setOpen(one)}>
                                    <RowText
                                        title={one.name}
                                        about={
                                            signIn(one.kind)?.open
                                                ? one.issuer
                                                : one.onlyFrom ||
                                                  `Only people who are in ${productName} already`
                                        }
                                    />
                                    <LastErrorNote of={["sign-in:" + one.id]} />
                                    <Aside>{count(one.people, "person", "people")}</Aside>
                                    <Badge variant={one.enabled ? "secondary" : "outline"}>
                                        {one.enabled ? "On" : "Off"}
                                    </Badge>
                                </RowButton>
                            ))}
                        </List>
                    ) : (
                        <Steps
                            label="Add single sign-on"
                            steps={[
                                {
                                    title: "Choose Add provider",
                                    about: "Google, GitHub, or any provider with OpenID Connect such as Keycloak.",
                                },
                                {
                                    title: "Create an app there",
                                    about: "The dialog shows where, and the addresses to give it.",
                                },
                                {
                                    title: `Copy its client ID and secret into ${productName}`,
                                    about: `${productName} tests them when it saves.`,
                                },
                            ]}
                        />
                    )
                }
            </Listed>
            <Popup wide value={open} onClose={() => setOpen(null)}>
                {(one) => (
                    <EditProvider
                        key={one.id + one.kind}
                        provider={one}
                        redirectUrl={list.data?.redirectUrls[one.kind] ?? ""}
                        onClose={() => setOpen(null)}
                    />
                )}
            </Popup>
        </Section>
    )
}
