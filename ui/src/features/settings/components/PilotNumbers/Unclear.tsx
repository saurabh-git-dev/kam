import type { NumbersAnswer } from "@kam/api"
import { useQuery } from "@tanstack/react-query"
import { Button } from "@kam/ui"
import { fullText } from "../../../../shared/lib/dates"
import {
    aISettingsOptions,
    forgetUnclearOptions,
    pilotSettingsKeys,
    saveAISettingsOptions,
} from "../../../../shared/api/hooks/pilot"
import { useAction } from "../../../../shared/api/useAction"
import { confirm } from "../../../../shared/lib/confirm"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { Advanced, SwitchRow, useChanges } from "../../SettingsParts"

export function Unclear({ messages }: { messages: NumbersAnswer["unclear"] }) {
    const settings = useQuery(aISettingsOptions())
    const keep = useAction(saveAISettingsOptions(), [pilotSettingsKeys.all])
    const forget = useAction(forgetUnclearOptions(), [pilotSettingsKeys.all])
    const save = useChanges([keep, forget])
    const d = settings.data
    return (
        <Advanced
            className=""
            title={
                "Messages that Pilot did not understand" +
                (messages.length ? " (" + messages.length + ")" : "")
            }
        >
            <div className="overflow-hidden rounded-xl border border-line bg-panel">
                <SwitchRow
                    name="Keep the messages that Pilot did not understand"
                    about="For 30 days, without the name of the sender. Messages with something like a password are never kept. These are words of your team, so check whether you have to tell them."
                    checked={!!d?.keepUnclear}
                    disabled={!d || save.isPending}
                    onChange={(keepUnclear) =>
                        d &&
                        save.run(keep, {
                            enabled: d.enabled,
                            personDailyAllowance: d.personDailyAllowance ?? undefined,
                            personMonthlyAllowance: d.personMonthlyAllowance ?? undefined,
                            teamMonthlyAllowance: d.teamMonthlyAllowance ?? undefined,
                            keepUnclear,
                        })
                    }
                />
            </div>
            {messages.length > 0 && (
                <>
                    <ul className="max-h-80 divide-y divide-line overflow-y-auto rounded-xl border border-line bg-panel">
                        {messages.map((one, i) => (
                            <li key={i} className="px-4 py-2">
                                {one.body}
                                <small className="block text-xs text-muted">
                                    {fullText(one.createdAt)}
                                </small>
                            </li>
                        ))}
                    </ul>
                    <Button
                        variant="outline"
                        className="justify-self-start"
                        disabled={save.isPending}
                        onClick={() =>
                            confirm(
                                {
                                    title: "Delete all " + messages.length + " kept messages?",
                                    about: "The counts stay.",
                                    action: "Delete",
                                    danger: true,
                                },
                                () => save.run(forget, undefined),
                            )
                        }
                    >
                        Delete these messages
                    </Button>
                </>
            )}
            <ErrorText error={save.error} />
        </Advanced>
    )
}
