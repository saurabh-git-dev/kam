import { Button } from "@kam/ui"
import { inboxKeys, setPushOptions } from "../../../shared/api/hooks/inbox"
import { useAction } from "../../../shared/api/useAction"
import { AppLink } from "../../../shared/components/AppLink"
import { ErrorText } from "../../../shared/components/ErrorText"
import { currentWorkspace } from "../../../shared/lib/batch"
import { LastError } from "../../settings/LastError"
import { Listed, Section } from "../../settings/SettingsParts"
import { useDelivery } from "../hooks/usePushDevice"
import { productName } from "../../../shared/lib/product"

export function WebPush() {
    const workspace = currentWorkspace()
    const query = useDelivery(workspace)
    const save = useAction(setPushOptions(), [
        inboxKeys.delivery(workspace),
        inboxKeys.channels(workspace),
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
                            save.mutate({ contact: String(form.get("contact") ?? "") })
                        }}
                    >
                        <label className="w-full">
                            Contact email
                            <input
                                name="contact"
                                type="email"
                                required
                                defaultValue={settings.contact}
                                placeholder="admin@example.com"
                            />
                            <small className="text-xs text-ink-faint">
                                The browsers' push services get this address, to reach you about
                                problems.
                            </small>
                        </label>
                        <Button type="submit" disabled={save.isPending}>
                            {settings.publicKey ? "Save changes" : "Set up web push"}
                        </Button>
                        <ErrorText error={save.error} />
                        {save.isSuccess && <p role="status">Saved</p>}
                        <p className="text-ink-faint">
                            Turn it on or off for everyone in{" "}
                            <AppLink
                                className="text-primary-text hover:underline"
                                href="/settings/delivery?tab=channels"
                            >
                                Channels
                            </AppLink>
                            . Each person then turns it on for their own browser in{" "}
                            <AppLink
                                className="text-primary-text hover:underline"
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
