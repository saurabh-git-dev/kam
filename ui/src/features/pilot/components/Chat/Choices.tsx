import { Button } from "@kam/ui"
import type { Piece } from "../../pilotAnswer"

/** The answers Pilot offered to its question. Only under the latest answer can one be pressed: it is sent as the reply. */
export function Choices({
    parts,
    choose,
    busy,
}: {
    parts: Piece[]
    choose?: (choice: string) => void
    busy?: boolean
}) {
    const choices = parts.findLast((part) => part.step?.choices?.length)?.step?.choices
    if (!choices || !choose) return null
    return (
        <div className="flex flex-wrap gap-2" role="group" aria-label="Choose an answer">
            {choices.map((choice) => (
                <Button
                    key={choice}
                    variant="outline"
                    className="h-auto min-h-8 py-1.5 whitespace-normal"
                    disabled={busy}
                    onClick={() => choose(choice)}
                >
                    {choice}
                </Button>
            ))}
        </div>
    )
}
