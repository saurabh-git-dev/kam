import { NativeSelect, NativeSelectOption } from "@kam/ui"
import { CopyPlus, Trash2 } from "@kam/ui/icons"
import {
    bundleMinutes,
    emailMinutes,
    eventGroups,
    eventSummary,
    everyLabel,
    priorities,
    relations,
    ruleFilter,
    toggle,
    type Provider,
    type Rule,
} from "../../notificationRules"
import { Choices } from "./Choices"
import { Advanced, IconAction } from "../../../settings/SettingsParts"

function timingName(email: boolean, minutes: number) {
    if (email) return "Summary " + everyLabel(minutes)
    return minutes ? "Bundle " + everyLabel(minutes) : "Right away"
}

/** One rule of a place: how soon it sends, its events, and its filters folded away. */
export function RuleCard({
    index,
    rule,
    provider,
    projects,
    onChange,
    onRemove,
    onDuplicate,
    disabled,
}: {
    index: number
    rule: Rule
    provider: Provider
    projects: [string, string][]
    onChange: (rule: Rule) => void
    onRemove: () => void
    onDuplicate?: () => void
    disabled: boolean
}) {
    const email = provider === "email"
    const timing = email ? emailMinutes : [0, ...bundleMinutes]
    const name = "Rule " + (index + 1)
    return (
        <section aria-label={name} className="grid gap-3 rounded-xl border bg-panel px-4 py-3">
            <div className="flex flex-wrap items-center justify-between gap-2">
                <div className="flex items-center gap-2 font-semibold">
                    {name}
                    <NativeSelect
                        aria-label={"When rule " + (index + 1) + " sends"}
                        value={String(rule.everyMinutes)}
                        disabled={disabled}
                        onChange={(event) =>
                            onChange({ ...rule, everyMinutes: Number(event.target.value) })
                        }
                    >
                        {timing.map((m) => (
                            <NativeSelectOption key={m} value={String(m)}>
                                {timingName(email, m)}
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
            {/* The events of this rule alone. A rule needs at least one, so the last one can't be turned off. */}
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
                title={"Filters: " + (ruleFilter({ ...rule, events: [] }) || "none")}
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
                {projects.length > 1 && (
                    <Choices
                        label="Projects"
                        any="All"
                        list={rule.projects}
                        choices={projects}
                        onChange={(list) => onChange({ ...rule, projects: list })}
                        disabled={disabled}
                    />
                )}
            </Advanced>
        </section>
    )
}
