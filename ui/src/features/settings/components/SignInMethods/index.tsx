import type { SignInProvider } from "@kam/api"
import { useState } from "react"
import { useQuery } from "@tanstack/react-query"
import {
    buttonVariants,
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuTrigger,
} from "@kam/ui"
import { Plus } from "@kam/ui/icons"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { listProvidersOptions } from "../../../../shared/api/hooks/settings"
import { count } from "../../count"
import { useSignInRules } from "../../hooks/useSignInRules"
import { LastErrorNote } from "../../LastError"
import { PausedSignIn } from "../../PausedSignIn"
import { Popup } from "../Kit/Dialog"
import { Section } from "../Kit/Layout"
import { SwitchRow } from "../Kit/Inputs"
import { Aside, List, Listed, RowButton, RowText, Switches } from "../Kit/Lists"
import { EditProvider } from "./EditProvider"
import { signIn, signIns } from "../../../../providers/registry"
import { newProvider } from "./providerKinds"
import { SecondSteps } from "./SecondSteps"
import { StatusWord } from "../Kit/Status"
import { productName } from "../../../../shared/lib/product"

export function SignInMethods() {
    const rulesState = useSignInRules()
    const list = useQuery(listProvidersOptions())
    const [open, setOpen] = useState<SignInProvider | null>(null)
    const { rules, change, set } = rulesState
    return (
        <>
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
                                <DropdownMenuItem
                                    key={kind}
                                    onClick={() => setOpen(newProvider(kind))}
                                >
                                    <Mark size={16} />
                                    {name}
                                </DropdownMenuItem>
                            ))}
                        </DropdownMenuContent>
                    </DropdownMenu>
                }
            >
                <PausedSignIn />
                <Switches className="mb-5">
                    <Listed list={rules}>
                        {(data) => (
                            <SwitchRow
                                name="Username and password"
                                about="For accounts that were added here."
                                checked={data.passwordLogin}
                                disabled={change.isPending}
                                onChange={(passwordLogin) => set({ passwordLogin })}
                            />
                        )}
                    </Listed>
                </Switches>
                <ErrorText error={change.error} />
                <Listed list={list}>
                    {(data) =>
                        data.providers.length ? (
                            <>
                                <h3 className="mb-3 font-semibold">Providers</h3>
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
                                            <StatusWord tone={one.enabled ? "ok" : "off"}>
                                                {one.enabled ? "On" : "Off"}
                                            </StatusWord>
                                        </RowButton>
                                    ))}
                                </List>
                            </>
                        ) : null
                    }
                </Listed>
                <Popup
                    size={(one) => (one.id ? "lg" : "md")}
                    value={open}
                    onClose={() => setOpen(null)}
                >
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
            <div className="mt-8">
                <SecondSteps {...rulesState} />
            </div>
        </>
    )
}
