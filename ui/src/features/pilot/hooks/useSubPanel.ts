import { useQuery } from "@tanstack/react-query"
import { showSessionOptions, stopAnswer, waitSession } from "../../../shared/api/hooks/pilot"
import { pilotKeys } from "../../../shared/api/hooks/pilotKeys"
import { runSubAgain } from "../../../shared/api/hooks/pilotSubs"
import { useAction } from "../../../shared/api/useAction"

/** One sub session as its panel and its own page show it, read again while it works, with what a person may do. */
export function useSubPanel(workspace: string, sub: string, sent?: () => void) {
    const chat = useQuery({
        ...showSessionOptions(workspace, sub),
        refetchInterval: ({ state: { data } }) => (data?.about.state === "working" ? 3000 : false),
    })
    const parent = chat.data?.parent?.id
    // The card in the parent and the row in the list show the same state.
    const refresh = [
        pilotKeys.session(workspace, sub),
        pilotKeys.sessions(workspace),
        ...(parent ? [pilotKeys.subs(workspace, parent)] : []),
    ]
    const stop = useAction({ mutationFn: () => stopAnswer(sub) }, refresh)
    const again = useAction({ mutationFn: () => runSubAgain(sub) }, refresh)
    const tell = useAction({ mutationFn: (text: string) => waitSession(sub, text) }, refresh, sent)
    const about = chat.data?.about
    const ended =
        about?.state === "failed" ||
        about?.state === "empty" ||
        about?.state === "interrupted" ||
        about?.state === "timed_out"
    return {
        chat,
        about,
        stop,
        again,
        tell,
        /** Only a sub session takes an instruction or runs again: a collector belongs to an answer that is over. */
        canStop: about?.state === "working",
        canTell: about?.state === "working" && about.kind === "sub" && !chat.data?.locked,
        canRunAgain: !!ended && about?.kind === "sub" && !chat.data?.locked,
        problem: stop.error ?? again.error ?? tell.error,
    }
}

export type SubPanelState = ReturnType<typeof useSubPanel>
