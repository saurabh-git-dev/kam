import { PilotNumbers } from "./PilotNumbers"
import { Section } from "./SettingsParts"

/** What Pilot was asked and what it cost, with the ratings of its answers and the suggestions it made. */
export function PilotUsage() {
    return (
        <Section
            title="Pilot usage"
            about="What people asked Pilot, what it used and cost, and how its answers were rated."
        >
            <PilotNumbers />
        </Section>
    )
}
