import { confirm } from "../../../../shared/lib/confirm"
import { ErrorText } from "../../../../shared/components/ErrorText"
import type { useSignInRules } from "../../hooks/useSignInRules"
import { SwitchRow } from "../Kit/Inputs"
import { Listed, Switches } from "../Kit/Lists"
import { productName } from "../../../../shared/lib/product"

/** The second steps that exist, and who has to use one. */
export function SecondSteps({ rules, change, set }: ReturnType<typeof useSignInRules>) {
    return (
        // A part of Sign-in methods, so its heading is at the level of Providers and Who has to use one.
        <section aria-label="2FA">
            <h3 className="font-semibold">2FA</h3>
            <p className="mb-3 text-ink-faint">
                What people can use as a second step after their password. Each person chooses one
                or more.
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
            <h3 className="mb-3 font-semibold">Who has to use one</h3>
            <Switches className="mb-5">
                <Listed list={rules}>
                    {(data) => (
                        <>
                            <SwitchRow
                                name="Two-step sign-in for everyone with a password, except Root"
                                about="People set it up at their next sign-in. Those who use a provider are not asked. Root has its own switch below."
                                checked={data.twoStepRequired}
                                disabled={change.isPending}
                                onChange={(twoStepRequired) => set({ twoStepRequired })}
                            />
                            <SwitchRow
                                name="Two-step sign-in for Root"
                                about="Root can do everything. When this is off, a Root’s password alone opens all of it."
                                checked={data.rootTwoStep}
                                disabled={change.isPending}
                                onChange={(rootTwoStep) =>
                                    rootTwoStep
                                        ? set({ rootTwoStep })
                                        : confirm(
                                              {
                                                  title: "Turn off two-step sign-in for Root?",
                                                  about: "Root can do everything. A Root’s password alone will open all of it.",
                                                  action: "Turn off",
                                                  danger: true,
                                              },
                                              () => set({ rootTwoStep }),
                                          )
                                }
                            />
                        </>
                    )}
                </Listed>
            </Switches>
            <ErrorText error={change.error} />
        </section>
    )
}
