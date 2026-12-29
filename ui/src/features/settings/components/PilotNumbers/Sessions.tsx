import type { PilotCount } from "@kam/api"
import { Counts, Tiles } from "./Tables"

const names: Record<string, string> = {
    chat: "Chat models",
    main: "Main models",
    collector: "Collector models",
    advisor: "Advisor models",
    done: "Finished",
    failed: "Failed",
    stopped: "Stopped",
    interrupted: "Interrupted",
    cut_off: "Cut off",
    empty: "Ended without an answer",
    direct: "Done directly",
    card: "On a card",
    undone: "Undone",
}

/** How Pilot's sessions went, in counts only: where they were, the lookups, how answers ended and what was done. */
export function SessionNumbers({ counts }: { counts: PilotCount[] }) {
    const of = (topic: string) =>
        counts
            .filter((one) => one.topic === topic)
            .map((one): [string, number] => [names[one.name] ?? one.name, one.count])
    const one = (topic: string) => counts.find((row) => row.topic === topic)?.count ?? 0
    if (!counts.length) return null
    return (
        <section className="space-y-4">
            <h3 className="font-semibold">Sessions</h3>
            <Tiles
                rows={[
                    ["Sub sessions", one("session").toLocaleString()],
                    ["Memories saved", one("memory").toLocaleString()],
                    ["Messages waiting now", one("waiting").toLocaleString()],
                ]}
            />
            <Counts title="By place" unit="Sessions" rows={of("place")} />
            <Counts title="Lookups by model list" unit="Answers" rows={of("lookup")} />
            <Counts title="How answers ended" unit="Answers" rows={of("answer")} />
            <Counts title="Changes Pilot made" unit="Actions" rows={of("action")} />
        </section>
    )
}
