import type { HostBot } from "@kam/api"
import { useQuery } from "@tanstack/react-query"
import { Sparkles } from "@kam/ui/icons"
import {
    hostBotKeys,
    listHostBotsOptions,
    setHostBotOptions,
} from "../../../../shared/api/hooks/hostBots"
import { useAction } from "../../../../shared/api/useAction"
import { AppLink } from "../../../../shared/components/AppLink"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { CodeHostMark } from "../../../../shared/components/CodeHostMark"
import { can, useMe } from "../../../../shared/lib/me"
import { useAI } from "../../../pilot/useAI"
import { Advanced, Notes, Section, Summary } from "../Kit/Layout"
import { List } from "../Kit/Lists"
import { BotRow } from "./BotRow"
import { productName } from "../../../../shared/lib/product"

/** The helpers that come with kam: whether they are on, and what each may do. */
export function Bots() {
    const ai = useAI("default")
    const me = useMe()
    const manages = can(me.data, "integrations.manage")
    const bots = useQuery({ ...listHostBotsOptions(), enabled: manages })
    const set = useAction(setHostBotOptions(), [hostBotKeys.list])
    const pilotOn = !!ai.data?.enabled
    const pilotState = pilotOn ? "On" : "Off"
    const change = (bot: HostBot, mayComment: boolean, mentionable: boolean) =>
        set.mutate({ host: bot.host, body: { mayComment, mentionable: mayComment && mentionable } })
    return (
        <Section
            title="Bots"
            about={`Helpers that come with ${productName}. Each says what it may do.`}
        >
            {ai.data && (
                <Summary
                    facts={[
                        { label: "Pilot", value: pilotState, tone: pilotOn ? "good" : "off" },
                        ...(bots.data
                            ? [{ label: "Code host bots", value: bots.data.length }]
                            : []),
                    ]}
                />
            )}
            <List label="Bots">
                <BotRow
                    logo={<Sparkles size={18} />}
                    name="Pilot"
                    tag="Assistant"
                    about="Answers when someone asks it, in a comment or a private chat."
                    state={ai.data && pilotState}
                    rights={[
                        {
                            name: "Pilot can comment",
                            about: "It answers in the comment thread it was asked in.",
                            on: pilotOn,
                        },
                        {
                            name: "Anyone can mention @Pilot",
                            about: "Write @Pilot in a comment to ask it.",
                            on: pilotOn,
                        },
                        {
                            name: "Pilot acts by itself",
                            about: "Never. It suggests changes, and the person who asked applies them.",
                            on: false,
                        },
                    ]}
                    more={
                        <AppLink className="text-sm text-accent underline" href="/settings/pilot">
                            Pilot settings
                        </AppLink>
                    }
                />
                {bots.data?.map((bot) => (
                    <BotRow
                        key={bot.host}
                        logo={<CodeHostMark kind={bot.kind} size={18} />}
                        name={bot.name}
                        tag="Built in"
                        about={
                            "Does what " +
                            bot.name +
                            " does by itself, such as Done when merged. It never answers."
                        }
                        state="On"
                        rights={[
                            {
                                name: bot.name + " can comment",
                                about: "When a merge moves an item to Done, it says so in a comment. Only people who can open the repository see which pull request.",
                                on: bot.mayComment,
                                change: set.isPending
                                    ? undefined
                                    : (on) => change(bot, on, bot.mentionable),
                            },
                            {
                                name: "Anyone can mention @" + bot.name,
                                about: bot.mayComment
                                    ? "People can pick it after @. It doesn’t answer."
                                    : "Needs " + bot.name + " can comment first.",
                                on: bot.mentionable,
                                change:
                                    set.isPending || !bot.mayComment
                                        ? undefined
                                        : (on) => change(bot, bot.mayComment, on),
                            },
                            {
                                name: bot.name + " acts by itself",
                                about: "Moves an item to Done when its linked pull request is merged and the item asks for it.",
                                on: true,
                            },
                        ]}
                    />
                ))}
            </List>
            <ErrorText error={bots.error ?? set.error} />
            {manages && bots.data && !bots.data.length && (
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
                            "Pilot",
                            "Asking questions and getting help, in words. It sees only what the person who asks may open.",
                        ],
                        [
                            "Code host bots",
                            "One for each connected code host. It does what the host does by itself, such as completing an item when its pull request is merged, with the rights of the person who switched that on.",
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
