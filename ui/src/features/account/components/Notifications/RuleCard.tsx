import { NativeSelect, NativeSelectOption, Switch } from "@kam/ui"
import { CopyPlus, Trash2 } from "@kam/ui/icons"
import {
    eventGroups,
    eventSummary,
    everyLabel,
    priorities,
    relations,
    ruleFilter,
    timings,
    toggle,
    type ChannelInfo,
    type Rule,
} from "../../notificationRules"
import { Choices } from "./Choices"
import { ProjectScope } from "./ProjectScope"
import { Advanced, IconAction } from "../../../settings/SettingsParts"

function timingName(summary: boolean, minutes: number) {
    if (summary) return "Summary " + everyLabel(minutes)
    return minutes ? "Bundle " + everyLabel(minutes) : "Right away"
}

export function RuleCard({
    index,
    rule,
    channel,
    projects,
    onChange,
    onRemove,
    onDuplicate,
    disabled,
}: {
    index: number
    rule: Rule
    channel: ChannelInfo
    projects: [string, string][]
    onChange: (rule: Rule) => void
    onRemove: () => void
    onDuplicate?: () => void
    disabled: boolean
}) {
    const summary = channel.leastMinutes > 0
    const name = "Rule " + (index + 1)
    const active = rule.enabled !== false
    return (
        <section
            aria-label={name}
            className={
                "grid gap-3 rounded-xl border bg-panel px-4 py-3" + (active ? "" : " opacity-70")
            }
        >
            <div className="flex flex-wrap items-center justify-between gap-2">
                <div className="flex items-center gap-2 font-semibold">
                    <Switch
                        aria-label={"Use rule " + (index + 1)}
                        checked={active}
                        disabled={disabled}
                        onCheckedChange={(enabled) => onChange({ ...rule, enabled })}
                    />
                    {name}
                    <NativeSelect
                        aria-label={"When rule " + (index + 1) + " sends"}
                        value={String(rule.everyMinutes)}
                        disabled={disabled}
                        onChange={(event) =>
                            onChange({ ...rule, everyMinutes: Number(event.target.value) })
                        }
                    >
                        {timings(channel).map((m) => (
                            <NativeSelectOption key={m} value={String(m)}>
                                {timingName(summary, m)}
                            </NativeSelectOption>
                        ))}
                    </NativeSelect>
                </div>
                <div className="flex gap-1">
                    {onDuplicate && (
                        <IconAction
                            label="Duplicate rule"
                            disabled={disabled}
                            onClick={onDuplicate}
                        >
                            <CopyPlus />
                        </IconAction>
                    )}
                    <IconAction label="Remove rule" disabled={disabled} onClick={onRemove}>
                        <Trash2 />
                    </IconAction>
                </div>
            </div>
            <ProjectScope rule={rule} projects={projects} onChange={onChange} disabled={disabled} />
            {/* A rule needs at least one event, so the last one can't be turned off. */}
            <Advanced
                className=""
                title={"Events: " + eventSummary(rule.events) + " (" + rule.events.length + " on)"}
            >
                <div className="grid gap-3 sm:grid-cols-3">
                    {eventGroups.map(([group, list]) => (
                        <fieldset key={group}>
                            <legend className="mb-1 text-xs font-semibold text-muted uppercase">
                                {group}
                            </legend>
                            {list.map(([id, label]) => {
                                const on = rule.events.includes(id)
                                return (
                                    <label key={id} className="flex items-center gap-2 py-0.5">
                                        <input
                                            type="checkbox"
                                            checked={on}
                                            disabled={disabled || (on && rule.events.length === 1)}
                                            onChange={() =>
                                                onChange({
                                                    ...rule,
                                                    events: toggle(rule.events, id),
                                                })
                                            }
                                        />
                                        {label}
                                    </label>
                                )
                            })}
                        </fieldset>
                    ))}
                </div>
            </Advanced>
            <Advanced
                className=""
                title={"Filters: " + (ruleFilter({ ...rule, events: [], scope: "all" }) || "none")}
            >
                <Choices
                    label="Priority"
                    any="Any"
                    list={rule.priorities}
                    choices={priorities}
                    onChange={(list) => onChange({ ...rule, priorities: list })}
                    disabled={disabled}
                />
                <Choices
                    label="Whose work"
                    any="Any"
                    list={rule.relations}
                    choices={relations}
                    onChange={(list) => onChange({ ...rule, relations: list })}
                    disabled={disabled}
                />
            </Advanced>
        </section>
    )
}
