import type { Bot } from "@kam/api"
import { useQuery } from "@tanstack/react-query"
import { Sparkles } from "@kam/ui/icons"
import { botKeys, listBotsOptions, setBotOptions } from "../../../../shared/api/hooks/bots"
import { useAction } from "../../../../shared/api/useAction"
import { AppLink } from "../../../../shared/components/AppLink"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { CodeHostMark } from "../../../../shared/components/CodeHostMark"
import { can, useMe } from "../../../../shared/lib/me"
import { Advanced, Notes, Section } from "../Kit/Layout"
import { List } from "../Kit/Lists"
import { BotRow } from "./BotRow"
import { productName } from "../../../../shared/lib/product"

const access = {
    delegated: "Acts for whoever asks",
    own: "Has its own role in projects",
}

/** The bots that come with kam. What each is and does comes with it; an admin only turns it on or off. */
export function Bots() {
    const me = useMe()
    const manages = can(me.data, "integrations.manage")
    const bots = useQuery({ ...listBotsOptions(), enabled: manages })
    const set = useAction(setBotOptions(), [botKeys.list])
    const rights = (bot: Bot) => [
        {
            name: "On",
            about:
                bot.access === "delegated"
                    ? "While it’s on, it’s in every project and can be asked there."
                    : "While it’s on, it acts in the projects that added it, with the role they gave it.",
            on: bot.enabled,
            change: set.isPending
                ? undefined
                : (on: boolean) => set.mutate({ bot: bot.id, body: { enabled: on } }),
        },
        {
            name: bot.mentionable ? "Can be mentioned" : "Can’t be mentioned",
            about: bot.mentionable
                ? "People pick it after @ in a comment, and it hears of it."
                : "It isn’t offered after @.",
            on: bot.mentionable,
        },
    ]
    return (
        <Section
            title="Bots"
            about={`Helpers that come with ${productName}. Each says what it does and where its rights come from.`}
        >
            <List label="Bots">
                {bots.data?.map((bot) => (
                    <BotRow
                        key={bot.id}
                        logo={
                            bot.access === "delegated" ? (
                                <Sparkles size={18} />
                            ) : (
                                <CodeHostMark kind={bot.kind} size={18} />
                            )
                        }
                        name={bot.name}
                        tag={access[bot.access]}
                        about={bot.description}
                        state={bot.enabled ? "On" : "Off"}
                        rights={rights(bot)}
                    />
                ))}
            </List>
            <ErrorText error={bots.error ?? set.error} />
            {manages && bots.data && bots.data.length < 2 && (
                <p className="mt-3 text-sm text-muted">
                    Each code host gets a bot of its own when it’s connected in{" "}
                    <AppLink className="underline" href="/settings/integrations">
                        Integrations
                    </AppLink>
                    .
                </p>
            )}
            <Advanced title="About bots">
                <Notes
                    rows={[
                        [
                            access.delegated,
                            "Like Pilot: it uses the rights of the person who asked, and sees only what they may open. It’s in every project while it’s on.",
                        ],
                        [
                            access.own,
                            "Like a code host’s bot: a project adds it in Members with a role, usually Bot. It completes items when their pull requests are merged.",
                        ],
                        [
                            "Adding",
                            `Bots come with ${productName}. You can’t add bots of your own yet.`,
                        ],
                        ["Not for", "Integrations that use the API. Those are Machine accounts."],
                    ]}
                />
            </Advanced>
        </Section>
    )
}
