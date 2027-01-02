import { ErrorText } from "../../../../shared/components/ErrorText"
import { useSubPanel } from "../../hooks/useSubPanel"
import { Actions, Tell } from "./SubPanel/Actions"

/** On a sub session's own page, in place of the box to write in: it takes one line of instruction while it works,
 * and can be stopped or run again. Its questions come from the session that opened it. */
export function SubFooter({ workspace, sub }: { workspace: string; sub: string }) {
    const panel = useSubPanel(workspace, sub)
    if (!panel.canTell && !panel.canStop && !panel.canRunAgain)
        return (
            <p className="shrink-0 border-t border-line px-4 py-3 text-center text-[13px] text-ink-faint">
                A sub session works on one task. Ask in the session that opened it.
            </p>
        )
    return (
        <footer className="grid shrink-0 gap-1.5 border-t border-line px-4 py-3">
            <div className="mx-auto flex w-full max-w-190 items-center gap-2">
                <div className="min-w-0 flex-1">
                    <Tell panel={panel} />
                </div>
                <Actions panel={panel} />
            </div>
            <ErrorText error={panel.problem} />
        </footer>
    )
}
