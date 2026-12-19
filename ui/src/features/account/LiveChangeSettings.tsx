import { useMutation, useQueryClient } from "@tanstack/react-query"
import { LoadingRows } from "../../shared/components/Loading"
import { liveDefaults, playChime, type LiveSettings } from "../board/liveChanges"
import { useLiveSettings } from "../board/useLiveChanges"
import { inboxKeys, setLiveChangesOptions } from "../../shared/api/hooks/inbox"
import { productName } from "../../shared/lib/product"

/** Changes on an open board and the chime: each person's own choice, saved as it changes. */
export function LiveChangeSettings({ workspace }: { workspace: string }) {
    const settings = useLiveSettings(workspace)
    const client = useQueryClient()
    const save = useMutation({
        ...setLiveChangesOptions(),
        onSuccess: (_, next) =>
            client.setQueryData(inboxKeys.liveChanges(workspace), next as LiveSettings),
    })
    if (settings.error) return <p role="alert">{settings.error.message}</p>
    if (!settings.data) return <LoadingRows label="Loading settings for open boards" rows={2} />
    const current = { ...liveDefaults, ...settings.data }
    const change = (part: Partial<LiveSettings>) => save.mutate({ ...current, ...part })
    return (
        <section aria-labelledby="live-changes">
            <h3 id="live-changes" className="mb-2 font-semibold">
                While {productName} is open
            </h3>
            <div className="grid gap-3 rounded-lg border bg-panel px-4 py-3">
                <label className="flex items-start gap-2">
                    <input
                        type="checkbox"
                        className="mt-0.5"
                        checked={current.showOnBoard}
                        disabled={save.isPending}
                        onChange={(e) => change({ showOnBoard: e.target.checked })}
                    />
                    <span>
                        Show changes on an open board
                        <small className="block text-xs text-muted">
                            A card someone else changed stays highlighted until you open it, here or
                            on another device, and the open item says what changed. New comments
                            stay highlighted until you point at them or scroll past them.
                        </small>
                    </span>
                </label>
                <div className="flex flex-wrap items-start gap-2">
                    <label className="flex flex-1 items-start gap-2">
                        <input
                            type="checkbox"
                            className="mt-0.5"
                            checked={current.sound}
                            disabled={save.isPending}
                            onChange={(e) => {
                                if (e.target.checked) playChime()
                                change({ sound: e.target.checked })
                            }}
                        />
                        <span>
                            Play a sound
                            <small className="block text-xs text-muted">
                                One chime for everything that changed, only while {productName} is
                                open, never for your own changes.
                            </small>
                        </span>
                    </label>
                    <label className="flex items-center gap-2 text-xs text-muted">
                        At most every
                        <select
                            aria-label="Play the sound at most every"
                            value={current.soundMinutes}
                            disabled={save.isPending || !current.sound}
                            onChange={(e) => change({ soundMinutes: Number(e.target.value) })}
                        >
                            <option value={1}>1 minute</option>
                            <option value={5}>5 minutes</option>
                            <option value={15}>15 minutes</option>
                        </select>
                    </label>
                </div>
                {save.error && (
                    <p role="alert" className="text-xs text-red-500">
                        {save.error.message}
                    </p>
                )}
            </div>
        </section>
    )
}
