import { Segmented, SegmentedItem } from "@kam/ui"
import type { Rule } from "../../notificationRules"
import { Pill } from "./Choices"

/** Which projects a rule is about: all of them, or the chosen ones. Chosen with none left, it sends nothing. */
export function ProjectScope({
    rule,
    projects,
    onChange,
    disabled,
}: {
    rule: Rule
    projects: [string, string][]
    onChange: (rule: Rule) => void
    disabled: boolean
}) {
    const chosen = rule.scope === "chosen"
    return (
        <div className="grid gap-1.5">
            <div className="flex flex-wrap items-center gap-1.5">
                <span aria-hidden className="w-24 shrink-0 text-xs text-ink-faint">
                    Projects
                </span>
                <Segmented
                    aria-label="Projects"
                    value={[chosen ? "chosen" : "all"]}
                    disabled={disabled}
                    onValueChange={([scope]) =>
                        scope === "all"
                            ? onChange({ ...rule, scope: "all", projects: [] })
                            : scope === "chosen" && onChange({ ...rule, scope: "chosen" })
                    }
                >
                    <SegmentedItem value="all">All projects</SegmentedItem>
                    <SegmentedItem value="chosen">Chosen projects</SegmentedItem>
                </Segmented>
            </div>
            {chosen && (
                <div
                    role="group"
                    aria-label="Chosen projects"
                    className="flex flex-wrap items-center gap-1.5 pl-25.5"
                >
                    {projects.map(([id, name]) => {
                        const on = rule.projects.includes(id)
                        return (
                            <Pill
                                key={id}
                                on={on}
                                disabled={disabled}
                                onClick={() =>
                                    onChange({
                                        ...rule,
                                        projects: on
                                            ? rule.projects.filter((one) => one !== id)
                                            : [...rule.projects, id],
                                    })
                                }
                            >
                                {name}
                            </Pill>
                        )
                    })}
                    {!rule.projects.length && (
                        <small className="text-xs text-ink-faint">
                            No project chosen, so this rule sends nothing.
                        </small>
                    )}
                </div>
            )}
        </div>
    )
}
