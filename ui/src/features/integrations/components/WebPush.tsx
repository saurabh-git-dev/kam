import { Button } from "@kam/ui"
import { inboxKeys, setDeliveryOptions } from "../../../shared/api/hooks/inbox"
import { useAction } from "../../../shared/api/useAction"
import { AppLink } from "../../../shared/components/AppLink"
import { ErrorText } from "../../../shared/components/ErrorText"
import { currentWorkspace } from "../../../shared/lib/batch"
import { LastError } from "../../settings/LastError"
import { Listed, Section } from "../../settings/SettingsParts"
import { useDelivery } from "../hooks/usePushDevice"
import { productName } from "../../../shared/lib/product"

/** The workspace's web push: whether it is on, and the address that the browsers' push services get. */
export function WebPush() {
    const workspace = currentWorkspace()
    const query = useDelivery(workspace)
    const save = useAction(setDeliveryOptions(), [
        inboxKeys.delivery(workspace),
        inboxKeys.notificationPreferences(workspace),
    ])
    return (
        <Section
            title="Web push"
            about={`Grouped alerts in people's browsers, even when ${productName} is closed.`}
        >
            <LastError of="push" />
            <Listed list={query}>
                {({ settings }) => (
                    <form
                        className="grid max-w-lg justify-items-start gap-4"
                        onSubmit={(event) => {
                            event.preventDefault()
                            const form = new FormData(event.currentTarget)
                            save.mutate({
                                provider: "web",
                                enabled: form.has("enabled"),
                                contact: String(form.get("contact") ?? ""),
                            })
                        }}
                    >
                        <label className="flex items-center gap-2">
                            <input type="checkbox" name="enabled" defaultChecked={settings.push} />
                            Use web push in this workspace
                        </label>
                        <label className="w-full">
                            Contact email
                            <input
                                name="contact"
                                type="email"
                                defaultValue={settings.contact}
                                placeholder="admin@example.com"
                            />
                            <small className="text-xs text-muted">
                                The browsers' push services get this address, to reach you about
                                problems.
                            </small>
                        </label>
                        <Button type="submit" disabled={save.isPending}>
                            Save changes
                        </Button>
                        <ErrorText error={save.error} />
                        {save.isSuccess && <p role="status">Saved</p>}
                        <p className="text-muted">
                            Each person then turns it on for their own browser in{" "}
                            <AppLink
                                className="text-accent hover:underline"
                                href="/settings/notifications"
                            >
                                Personal settings
                            </AppLink>
                            .
                        </p>
                    </form>
                )}
            </Listed>
        </Section>
    )
}
