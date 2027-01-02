import { Button } from "@kam/ui"
import { Sparkles } from "@kam/ui/icons"
import { AppLink } from "../../../../shared/components/AppLink"

const ideas = {
    item: [
        "What is the state of this, and what is next?",
        "What was decided here, and why?",
        "What is blocking this?",
    ],
    work: [
        "What is overdue or blocked?",
        "What am I working on?",
        "What changed in the last 7 days?",
    ],
}

/** Opening it asks no AI. */
export function ChatStart({
    item,
    enabled,
    busy,
    ask,
}: {
    item?: string
    /** Unknown while Pilot's status loads. */
    enabled?: boolean
    busy: boolean
    ask: (idea: string) => void
}) {
    return (
        <div className="grid justify-items-center gap-3 pt-[9vh] text-center">
            <Sparkles size={26} className="text-primary-text" aria-hidden />
            <h2 className="text-xl font-semibold">
                {item ? <>Ask about {item}</> : "Ask about your team’s work"}
            </h2>
            {enabled === false ? (
                <p className="max-w-115 leading-normal text-ink-faint">
                    Pilot is turned off. Someone who manages Pilot can turn it on in{" "}
                    <AppLink className="text-primary-text" href="/settings/pilot">
                        Settings
                    </AppLink>
                    .
                </p>
            ) : (
                <>
                    <p className="max-w-115 leading-normal text-ink-faint">
                        Pilot reads work items and wiki pages you can open, and shows where each
                        answer comes from. Ask it to prepare new work or changes too. Nothing is
                        saved until you apply it.
                    </p>
                    <div className="mt-2 flex flex-wrap justify-center gap-2">
                        {ideas[item ? "item" : "work"].map((idea) => (
                            <Button
                                key={idea}
                                variant="outline"
                                className="h-auto min-h-8 py-1.5 whitespace-normal"
                                disabled={!enabled || busy}
                                onClick={() => ask(idea)}
                            >
                                {idea}
                            </Button>
                        ))}
                    </div>
                </>
            )}
        </div>
    )
}
