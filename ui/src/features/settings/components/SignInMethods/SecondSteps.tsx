import { ErrorText } from "../../../../shared/components/ErrorText"
import type { useRules } from "../../hooks/useSettings"
import { SwitchRow } from "../Kit/Inputs"
import { Listed, Switches } from "../Kit/Lists"
import { productName } from "../../../../shared/lib/product"

/** The password, and what people can use after it. */
export function SecondSteps({ rules, change, set }: ReturnType<typeof useRules>) {
    return (
        <>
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
            <h3 className="mb-1 font-semibold">Second steps</h3>
            <p className="mb-3 text-muted">
                What people can use after their password. Each person chooses one or more. Who has
                to use one is under General.
            </p>
            <Switches className="mb-5">
                <Listed list={rules}>
                    {(data) => (
                        <>
                            <SwitchRow
                                name="Authenticator app"
                                about="A code from an app on the phone."
                                checked={data.stepApp}
                                disabled={change.isPending}
                                onChange={(stepApp) => set({ stepApp })}
                            />
                            <SwitchRow
                                name="Passkey"
                                about={
                                    data.passkeysWork
                                        ? "Fingerprint, face, PIN or a security key. The safest, because it can’t be typed into a fake page."
                                        : `Needs a name with HTTPS as the address of ${productName}, or localhost. Browsers refuse passkeys for a number such as 127.0.0.1.`
                                }
                                checked={data.stepPasskey}
                                disabled={
                                    change.isPending || (!data.passkeysWork && !data.stepPasskey)
                                }
                                onChange={(stepPasskey) => set({ stepPasskey })}
                            />
                            <SwitchRow
                                name="Email"
                                about={
                                    data.emailWorks
                                        ? "A code to the address of the account. Weaker than the others, because passwords are reset by email too."
                                        : "Set up email on the server first. See Email in these settings."
                                }
                                checked={data.stepEmail}
                                disabled={change.isPending || (!data.emailWorks && !data.stepEmail)}
                                onChange={(stepEmail) => set({ stepEmail })}
                            />
                        </>
                    )}
                </Listed>
            </Switches>
            <ErrorText error={change.error} />
        </>
    )
}
