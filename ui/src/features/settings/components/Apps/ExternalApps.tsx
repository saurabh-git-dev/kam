import { ErrorText } from "../../../../shared/components/ErrorText"
import { useRules } from "../../hooks/useSettings"
import { SwitchRow } from "../Kit/Inputs"
import { Section } from "../Kit/Layout"
import { Listed, Switches } from "../Kit/Lists"
import { productName } from "../../../../shared/lib/product"

/** What people may connect to kam themselves. The switches are what is on now. */
export function ExternalApps() {
    const { rules, change, set } = useRules()
    return (
        <Section
            title="External apps"
            about={`What people may connect to ${productName}. Each person connects and changes their own apps under Linked apps in their settings.`}
        >
            <Listed list={rules}>
                {(now) => (
                    <Switches>
                        <SwitchRow
                            name="MCP"
                            about="People can connect AI tools such as Claude Code and Codex. Each person signs in and ticks what the tool may do."
                            checked={now.mcp}
                            disabled={change.isPending}
                            onChange={(mcp) => set({ mcp })}
                        />
                        <SwitchRow
                            name="OAuth apps"
                            about={`People can add apps of their own for the ${productName} API, with an ID and a secret. Only the person who adds one can sign in with it.`}
                            checked={now.ownApps}
                            disabled={change.isPending}
                            onChange={(ownApps) => set({ ownApps })}
                        />
                        <SwitchRow
                            name="Calendar links"
                            about="People can make a secret link that shows their due dates in Google Calendar, Outlook or Apple Calendar. Whoever has such a link can read the titles and dates of that person, without signing in."
                            checked={now.calendarLinks}
                            disabled={change.isPending}
                            onChange={(calendarLinks) => set({ calendarLinks })}
                        />
                    </Switches>
                )}
            </Listed>
            <ErrorText error={change.error} />
            <p className="mt-3 text-sm text-muted">
                Roles decide who may: <strong>Use MCP</strong> and{" "}
                <strong>Create OAuth apps</strong>. Switching something off, or giving someone
                another role, also stops apps that are connected already.
            </p>
        </Section>
    )
}
