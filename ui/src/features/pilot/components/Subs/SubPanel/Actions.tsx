import { Button } from "@kam/ui"
import { RefreshCw, Square } from "@kam/ui/icons"
import { useState } from "react"
import { Input } from "@kam/ui"
import { confirm } from "../../../../../shared/lib/confirm"
import type { SubPanelState } from "../../../hooks/useSubPanel"

/** What a person may do with a sub session now. Each shows only when it applies. */
export function Actions({ panel }: { panel: SubPanelState }) {
    const { stop, again } = panel
    return (
        <>
            {panel.canStop && (
                <Button
                    size="sm"
                    variant="outline"
                    disabled={stop.isPending}
                    onClick={() =>
                        confirm(
                            {
                                title: "Stop this sub session?",
                                about: "It ends now, with what it has so far.",
                                action: "Stop",
                            },
                            () => stop.mutate(),
                        )
                    }
                >
                    <Square />
                    Stop
                </Button>
            )}
            {panel.canRunAgain && (
                <Button
                    size="sm"
                    variant="outline"
                    disabled={again.isPending}
                    onClick={() => again.mutate()}
                >
                    <RefreshCw />
                    Run again
                </Button>
            )}
        </>
    )
}

/** One line of instruction, which a working sub session takes after what it is doing. */
export function Tell({ panel }: { panel: SubPanelState }) {
    const [text, setText] = useState("")
    const { tell } = panel
    if (!panel.canTell) return null
    return (
        <form
            className="flex gap-2"
            onSubmit={(event) => {
                event.preventDefault()
                if (text.trim()) tell.mutate(text.trim(), { onSuccess: () => setText("") })
            }}
        >
            <Input
                aria-label="Add an instruction"
                placeholder="Add an instruction"
                className="mt-0"
                value={text}
                maxLength={4000}
                onChange={(event) => setText(event.target.value)}
            />
            <Button type="submit" size="sm" disabled={!text.trim() || tell.isPending}>
                Send
            </Button>
        </form>
    )
}
