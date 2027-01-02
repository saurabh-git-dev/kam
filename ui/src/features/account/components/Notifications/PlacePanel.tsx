import type { ChannelInfo, PlaceSettings } from "@kam/api"
import type { ReactNode } from "react"
import { Button } from "@kam/ui"
import { Bell, Inbox, Plus } from "@kam/ui/icons"
import { SlackMark } from "../../../../shared/components/PlatformMarks"
import {
    inboxKeys,
    savePlaceOptions,
    setNotificationPlaceOptions,
} from "../../../../shared/api/hooks/inbox"
import { useAction } from "../../../../shared/api/useAction"
import { confirm } from "../../../../shared/lib/confirm"
import { differs, type PlaceDraft } from "../../hooks/useNotificationDrafts"
import type { NotificationsState } from "../../hooks/useNotifications"
import { newRule } from "../../notificationRules"
import { EmailSetup, SlackSetup, WebSetup } from "./PlaceSetup"
import { ReminderDefault } from "./ReminderDefault"
import { RuleCard } from "./RuleCard"
import { SaveBar } from "./SaveBar"
import { Advanced } from "../../../settings/SettingsParts"
import { productName } from "../../../../shared/lib/product"

const whenItArrives: Record<string, string> = {
    inbox: `In ${productName}'s inbox, about 20 seconds after a change, so quick edits come as one. A bundle shows everything it collected at once.`,
    slack: `A direct message from ${productName}. Each work item gets one message that is updated as more happens, for up to a week; then a new one starts. Mentions and new comments also reply in its thread, so Slack still notifies you. Rules decide how soon: right away is about 20 seconds after a change, and a bundle sends at fixed times.`,
    email: `An email that sums up what you haven't seen in ${productName} yet. Nothing is sent when everything is seen. Email is never right away: each rule is a summary, at least 15 minutes apart, and a change that matches several rules comes once, in the earliest.`,
    web: `A notification from your browser or phone, even when ${productName} isn't open. Only on devices where you turned it on.`,
}

const marks: Record<string, ReactNode> = {
    inbox: <Inbox size={16} className="text-primary-text" />,
    slack: <SlackMark />,
    email: <Inbox size={16} />,
    web: <Bell size={16} />,
}

export function PlacePanel({
    place,
    channel,
    workspace,
    email,
    state,
}: {
    place: PlaceSettings
    channel: ChannelInfo
    workspace: string
    email: string
    state: NotificationsState
}) {
    const { provider } = place
    const { setup, drafts } = state
    const name = channel.name
    const refresh = [inboxKeys.notificationPreferences(workspace)]
    const clear = () => drafts.setPlace(provider, undefined)
    const save = useAction(savePlaceOptions(), refresh, clear)
    const reset = useAction(setNotificationPlaceOptions(), refresh, clear)
    const disabled = save.isPending || reset.isPending
    const saved: PlaceDraft = { rules: place.rules, reminders: place.reminders }
    const draft = drafts.places[provider] ?? saved
    const { rules } = draft
    const rulesChanged = differs(rules, saved.rules)
    const remindersChanged = draft.reminders !== saved.reminders
    const change = (next: Partial<PlaceDraft>) => drafts.setPlace(provider, { ...draft, ...next })
    let example = ""
    if (rules.length && channel.leastMinutes) example = " (for example, urgent work every 15 min)"
    else if (rules.length) example = " (for example, bundle low-priority changes every hour)"
    return (
        <div className="grid grid-cols-[minmax(0,1fr)] gap-3">
            <div className="flex gap-2 rounded-xl bg-hover px-4 py-3">
                <span className="mt-0.5 shrink-0">{marks[provider] ?? <Bell size={16} />}</span>
                {whenItArrives[provider] && (
                    <p>
                        <strong>When it arrives:</strong> {whenItArrives[provider]}
                    </p>
                )}
            </div>
            {provider === "slack" && <SlackSetup state={state} />}
            {provider === "email" && <EmailSetup problem={setup.email} email={email} />}
            {provider === "web" && <WebSetup workspace={workspace} />}
            <ReminderDefault
                place={place}
                channel={channel}
                checked={draft.reminders}
                disabled={disabled}
                onChange={(reminders) => change({ reminders })}
            />
            {rules.map((rule, i) => (
                <RuleCard
                    key={i}
                    index={i}
                    rule={rule}
                    channel={channel}
                    projects={state.projects}
                    disabled={disabled}
                    onChange={(next) =>
                        change({ rules: rules.map((r, j) => (j === i ? next : r)) })
                    }
                    onRemove={() => change({ rules: rules.filter((_, j) => j !== i) })}
                    onDuplicate={
                        rules.length < 10
                            ? () =>
                                  change({
                                      rules: [
                                          ...rules.slice(0, i + 1),
                                          rule,
                                          ...rules.slice(i + 1),
                                      ],
                                  })
                            : undefined
                    }
                />
            ))}
            {rules.length < 10 && (
                <Button
                    variant="outline"
                    className="h-auto justify-start border-dashed py-2 text-left whitespace-normal text-ink-faint"
                    disabled={disabled}
                    onClick={() => change({ rules: [...rules, newRule(channel, place)] })}
                >
                    <Plus />
                    Add a rule{example}
                </Button>
            )}
            {!rules.length && (
                <p className="text-xs text-ink-faint">
                    {channel.leastMinutes
                        ? "No rules, so nothing is sent."
                        : "No rules, so " + name + " tells you nothing."}
                </p>
            )}
            <SaveBar
                dirty={rulesChanged || remindersChanged}
                busy={save.isPending}
                saved={save.isSuccess}
                error={save.error ?? reset.error}
                onSave={() =>
                    save.mutate({
                        provider,
                        place: rulesChanged ? { rules } : undefined,
                        reminders: remindersChanged ? draft.reminders : undefined,
                    })
                }
            />
            {place.customized && (
                <Advanced className="" title="Defaults">
                    <p className="text-ink-faint">
                        Your rules for {name} differ from the defaults of this {productName}.
                    </p>
                    <div>
                        <Button
                            variant="outline"
                            disabled={disabled}
                            onClick={() =>
                                confirm(
                                    {
                                        title: "Restore the defaults for " + name + "?",
                                        about:
                                            "Your rules for " +
                                            name +
                                            " are replaced by the defaults.",
                                        action: "Restore defaults",
                                    },
                                    () => reset.mutate({ provider, place: null }),
                                )
                            }
                        >
                            Restore defaults
                        </Button>
                    </div>
                </Advanced>
            )}
        </div>
    )
}
