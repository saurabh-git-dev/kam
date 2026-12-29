import { cn } from "@kam/ui"
import type { Piece } from "../../pilotAnswer"
import { PilotFold, StepList } from "../../PilotSteps"
import { stepsTitle, type Step } from "./answerBlocks"
import { noteClass } from "./classes"
import { plain } from "./Thoughts"

/** Every lookup and thought of a finished answer behind one line, so the answer reads as text with its cards. */
export function Lookups({ steps, thoughts }: { steps: Step[]; thoughts: Piece[] }) {
    const thought = thoughts.length
        ? ` · thought ${thoughts.length === 1 ? "once" : thoughts.length + " times"}`
        : ""
    return (
        <PilotFold title={stepsTitle(steps) + thought}>
            <div className="grid gap-2.5">
                <StepList steps={steps} />
                {thoughts.length > 0 && (
                    <p className={cn(noteClass, "wrap-anywhere whitespace-pre-wrap")}>
                        {thoughts.map((piece) => plain(piece.thought ?? "")).join("\n\n")}
                    </p>
                )}
            </div>
        </PilotFold>
    )
}
