import type { Rules } from "@kam/api"
import { useQuery } from "@tanstack/react-query"
import { pilotRulesOptions, savePilotRulesOptions } from "../../../../shared/api/hooks/pilotRules"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { Advanced, Listed, SwitchRow } from "../../SettingsParts"
import { usePilotSettingsSave } from "../../hooks/usePilotSettingsSave"
import { Guide } from "./Guide"
import { Numbers } from "./Numbers"
import { HighestMode } from "./HighestMode"

/** Where Pilot answers, how far projects may let it go, and the limits that keep it in check. */
export function PilotRules() {
    const rules = useQuery(pilotRulesOptions())
    const save = usePilotSettingsSave(savePilotRulesOptions())
    return (
        <Listed list={rules}>
            {(d: Rules) => (
                <div className="grid gap-8">
                    <section className="grid gap-3">
                        <div className="flex items-center justify-between gap-3">
                            <h3 className="font-semibold">Places</h3>
                            <Guide />
                        </div>
                        <p className="text-ink-faint">Where people can ask Pilot.</p>
                        <div className="overflow-hidden rounded-xl border border-line bg-panel">
                            {d.places.map((place) => (
                                <SwitchRow
                                    key={place.surface}
                                    name={place.place}
                                    about={
                                        place.off
                                            ? "Pilot does not answer here."
                                            : "Pilot answers here."
                                    }
                                    checked={!place.off}
                                    disabled={save.isPending}
                                    onChange={(on) =>
                                        save.mutate({
                                            setPlaces: true,
                                            placesOff: d.places
                                                .filter((one) =>
                                                    one.surface === place.surface ? !on : one.off,
                                                )
                                                .map((one) => one.surface),
                                        })
                                    }
                                />
                            ))}
                        </div>
                    </section>
                    <HighestMode value={d.highestMode} save={save} />
                    <Numbers
                        title="Limits"
                        rules={d}
                        save={save}
                        fields={[
                            ["sessionsAtOnce", "Answers at once, for the team", 1, 100],
                            ["subSessions", "Sub sessions at once, per person (0 is none)", 0, 20],
                            ["advisorAtOnce", "Advisor questions at once, per person", 0, 20],
                            ["answerMinutes", "Minutes an answer may take", 1, 60],
                            ["answerLookups", "Lookups an answer may make", 1, 200],
                            [
                                "answerTokens",
                                "Tokens an answer may use, without what the provider had cached",
                                100000,
                                100000000,
                            ],
                            ["subSessionMinutes", "Minutes a sub session may take", 1, 240],
                            [
                                "subSessionLookups",
                                "Lookups a sub session or a collector may make",
                                1,
                                1000,
                            ],
                            ["collectorMinutes", "Minutes a collector may take", 1, 120],
                            [
                                "helperTokens",
                                "Tokens the collectors and the advisor may use for one question (0 is none)",
                                0,
                                100000000,
                            ],
                            [
                                "progressMinutes",
                                "Minutes between progress lines (0 is none)",
                                0,
                                60,
                            ],
                        ]}
                    />
                    <section className="grid gap-3">
                        <h3 className="font-semibold">Memory and sessions</h3>
                        <div className="overflow-hidden rounded-xl border border-line bg-panel">
                            <SwitchRow
                                name="Pilot remembers"
                                about="What each person asks it to remember. Off stops saving and using memories; they stay until each person deletes them."
                                checked={d.memory}
                                disabled={save.isPending}
                                onChange={(memory) => save.mutate({ memory })}
                            />
                        </div>
                    </section>
                    <Advanced className="" title="Advanced">
                        <Numbers
                            rules={d}
                            save={save}
                            fields={[
                                ["memoryLimit", "Memories per person", 1, 2000],
                                [
                                    "waitingMessages",
                                    "Messages that wait for a busy session",
                                    1,
                                    100,
                                ],
                                [
                                    "sessionGapHours",
                                    "Hours of quiet before a new session starts",
                                    1,
                                    720,
                                ],
                                [
                                    "postRetryMinutes",
                                    "Minutes to retry an answer that could not be posted",
                                    0,
                                    60,
                                ],
                                [
                                    "restartResumeMinutes",
                                    "Minutes after a restart within which answers go on",
                                    0,
                                    60,
                                ],
                                [
                                    "createCardHours",
                                    "Hours a card that creates work stays open",
                                    1,
                                    720,
                                ],
                                ["cardHours", "Hours other cards stay open", 1, 720],
                                [
                                    "cardRefreshMinutes",
                                    "Minutes between checks of an open card",
                                    1,
                                    1440,
                                ],
                                [
                                    "nearbyExchanges",
                                    "Recent exchanges nearby that come with a question",
                                    0,
                                    10,
                                ],
                                ["nearbyHours", "Hours those exchanges reach back", 1, 720],
                            ]}
                        />
                    </Advanced>
                    <ErrorText error={save.error} />
                </div>
            )}
        </Listed>
    )
}
