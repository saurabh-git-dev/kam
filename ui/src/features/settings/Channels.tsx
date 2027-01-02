import type { ChannelInfo } from "@kam/api"
import { Switch } from "@kam/ui"
import { useQuery } from "@tanstack/react-query"
import { channelsOptions, inboxKeys, setDeliveryOptions } from "../../shared/api/hooks/inbox"
import { useAction } from "../../shared/api/useAction"
import { AppLink } from "../../shared/components/AppLink"
import { ErrorText } from "../../shared/components/ErrorText"
import { currentWorkspace } from "../../shared/lib/batch"
import { productName } from "../../shared/lib/product"
import { List, Listed, Row, RowText, Section, StatusIcon } from "./SettingsParts"

// Where each channel is set up; a channel not listed needs nothing set up.
const setUpAt: Record<string, [string, string]> = {
    email: ["/settings/delivery?tab=email", "Email is not configured."],
    web: ["/settings/delivery?tab=push", "Web push is not set up."],
    slack: ["/settings/integrations/slack", "Slack is not connected."],
}

/** Every channel of the workspace: the inbox is always on, the others Root turns on or off for everyone. */
export function Channels() {
    const workspace = currentWorkspace()
    const query = useQuery(channelsOptions(workspace))
    const save = useAction(setDeliveryOptions(), [
        inboxKeys.channels(workspace),
        inboxKeys.delivery(workspace),
        inboxKeys.notificationPreferences(workspace),
    ])
    return (
        <Section
            title="Channels"
            about={`Where ${productName} sends notifications. Each person picks what comes on the channels that are on and set up.`}
        >
            <Listed list={query}>
                {(channels) => (
                    <List label="Channels">
                        {channels.map((one) => (
                            <Row key={one.key}>
                                <StatusIcon {...status(one)} />
                                <RowText title={one.name} about={<About channel={one} />} />
                                {!one.alwaysOn && (
                                    <Switch
                                        aria-label={"Use " + one.name}
                                        checked={one.enabled}
                                        disabled={save.isPending}
                                        onCheckedChange={(enabled) =>
                                            save.mutate({ provider: one.key, enabled })
                                        }
                                    />
                                )}
                            </Row>
                        ))}
                    </List>
                )}
            </Listed>
            <ErrorText error={save.error} />
        </Section>
    )
}

function status(one: ChannelInfo) {
    if (!one.ready) return { tone: "waiting", label: "Not set up" } as const
    if (one.alwaysOn || one.enabled) return { tone: "ok", label: "On" } as const
    return { tone: "off", label: "Off" } as const
}

function About({ channel }: { channel: ChannelInfo }) {
    if (channel.alwaysOn) return <>Always on. Every notification is kept here.</>
    const [href, problem] = setUpAt[channel.key] ?? ["", channel.name + " is not set up."]
    if (!channel.ready)
        return (
            <>
                {problem}{" "}
                {href && (
                    <AppLink className="text-primary-text hover:underline" href={href}>
                        Set it up
                    </AppLink>
                )}
            </>
        )
    return <>{channel.enabled ? "On for everyone." : "Off: nothing is sent on it."}</>
}
