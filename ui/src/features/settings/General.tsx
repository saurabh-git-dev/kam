import { Button } from "@kam/ui"
import { renameKamOptions } from "../../shared/api/hooks/settings"
import { ErrorText } from "../../shared/components/ErrorText"
import { confirm } from "../../shared/lib/confirm"
import { useMe } from "../../shared/lib/me"
import { fieldsOf, useChange, useRules, type Rules } from "./hooks/useSettings"
import { SwitchRow } from "./components/Kit/Inputs"
import { Section, Summary } from "./components/Kit/Layout"
import { Listed, Switches } from "./components/Kit/Lists"
import { productName } from "../../shared/lib/product"
import { Logo } from "./components/General/Logo"

const twoStep = (rules: Rules) => {
    if (rules.twoStepRequired)
        return rules.rootTwoStep ? "Everyone with a password" : "Everyone but Root"
    return rules.rootTwoStep ? "Root only" : "Nobody has to"
}

/** The name and logo of this workspace, and the rules for everyone. Only for Root. */
export function General() {
    const { rules, change, set } = useRules()
    const me = useMe()
    const rename = useChange(renameKamOptions())
    return (
        <Section
            title="General"
            about={`The name and logo of this ${productName}, and rules for everyone.`}
        >
            {me.data && rules.data && (
                <Summary
                    facts={[
                        { label: "Name", value: me.data.instance },
                        {
                            label: "Two-step sign-in",
                            value: twoStep(rules.data),
                            tone:
                                rules.data.twoStepRequired || rules.data.rootTwoStep
                                    ? "good"
                                    : "off",
                        },
                    ]}
                />
            )}
            <form
                className="mb-5 flex max-w-md items-end gap-2"
                onSubmit={(event) => rename.mutate({ name: fieldsOf(event).name })}
            >
                <label className="flex-1">
                    Name
                    <input name="name" maxLength={120} defaultValue={me.data?.instance} required />
                </label>
                <Button type="submit" variant="outline" className="h-9" disabled={rename.isPending}>
                    Save
                </Button>
            </form>
            <ErrorText error={rename.error} />
            <Logo />
            <Switches>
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
        </Section>
    )
}
