import type { RulesInput } from "@kam/api"
import type { UseMutationResult } from "@tanstack/react-query"
import { Picker } from "../PilotSettings/Picker"

const modes = [
    { value: "act", label: "Read, suggest and make clear changes" },
    { value: "propose", label: "Read and suggest changes" },
    { value: "read", label: "Read only" },
]

/** The most that any project may let Pilot do. Each project chooses its own mode under Pilot in its settings. */
export function HighestMode({
    value,
    save,
}: {
    value: string
    save: UseMutationResult<void, Error, RulesInput>
}) {
    return (
        <section className="grid gap-3">
            <h3 className="font-semibold">Projects</h3>
            <p className="text-ink-faint">
                Each project chooses what Pilot may do there, under Project settings → Pilot. A
                project's choice above this one counts as this one.
            </p>
            <Picker
                label="The most a project may allow"
                value={value}
                items={modes}
                disabled={save.isPending}
                onChange={(highestMode) =>
                    save.mutate({ highestMode: highestMode as RulesInput["highestMode"] })
                }
            />
        </section>
    )
}
