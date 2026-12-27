import { inboxKeys, saveQuietOptions } from "../../../../shared/api/hooks/inbox"
import { useAction } from "../../../../shared/api/useAction"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { LoadingRows } from "../../../../shared/components/Loading"
import { liveDefaults } from "../../../board/liveChanges"
import { useLiveSettings } from "../../../board/useLiveChanges"
import { differs, type OpenDraft } from "../../hooks/useNotificationDrafts"
import type { NotificationsState } from "../../hooks/useNotifications"
import { LiveChangeSettings } from "../../LiveChangeSettings"
import type { Quiet } from "../../notificationRules"
import { QuietHours } from "../../QuietHours"
import { SaveBar } from "./SaveBar"

// OpenPanel is the tab of quiet hours and what happens while the app is open, saved together.
export function OpenPanel({
    workspace,
    quiet,
    state,
}: {
    workspace: string
    quiet: Quiet
    state: NotificationsState
}) {
    const live = useLiveSettings(workspace)
    const { open, setOpen } = state.drafts
    const save = useAction(
        saveQuietOptions(),
        [inboxKeys.notificationPreferences(workspace), inboxKeys.liveChanges(workspace)],
        () => setOpen(undefined),
    )
    if (live.error) return <ErrorText error={live.error} />
    if (!live.data) return <LoadingRows label="Loading settings for open boards" />
    const { enabled, start, end, days, urgentThrough } = quiet
    const saved: OpenDraft = {
        quiet: { enabled, start, end, days, urgentThrough },
        live: { ...liveDefaults, ...live.data },
    }
    const draft = open ?? saved
    const quietChanged = differs(draft.quiet, saved.quiet)
    const liveChanged = differs(draft.live, saved.live)
    return (
        <>
            <QuietHours
                workspace={workspace}
                quiet={quiet}
                value={draft.quiet}
                disabled={save.isPending}
                onChange={(part) => setOpen({ ...draft, quiet: { ...draft.quiet, ...part } })}
            />
            <LiveChangeSettings
                value={draft.live}
                disabled={save.isPending}
                onChange={(part) => setOpen({ ...draft, live: { ...draft.live, ...part } })}
            />
            <SaveBar
                dirty={quietChanged || liveChanged}
                busy={save.isPending}
                saved={save.isSuccess}
                error={save.error}
                onSave={() =>
                    save.mutate({
                        quiet: quietChanged ? { ...quiet, ...draft.quiet } : undefined,
                        live: liveChanged ? draft.live : undefined,
                    })
                }
            />
        </>
    )
}
