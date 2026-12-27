import { playChime, type LiveSettings } from "../board/liveChanges"
import { productName } from "../../shared/lib/product"

export function LiveChangeSettings({
    value: current,
    disabled,
    onChange: change,
}: {
    value: LiveSettings
    disabled: boolean
    onChange: (part: Partial<LiveSettings>) => void
}) {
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
                        disabled={disabled}
                        onChange={(e) => change({ showOnBoard: e.target.checked })}
                    />
                    <span>
                        Show changes on an open board
                        <small className="block text-xs text-muted">
                            A card you have a notification about stays highlighted until you read
                            it, here or on another device, and its project shows how many there are.
                            Anything else someone changed is a small dot that goes by itself.
                        </small>
                    </span>
                </label>
                <div className="flex flex-wrap items-start gap-2">
                    <label className="flex flex-1 items-start gap-2">
                        <input
                            type="checkbox"
                            className="mt-0.5"
                            checked={current.sound}
                            disabled={disabled}
                            onChange={(e) => {
                                if (e.target.checked) playChime()
                                change({ sound: e.target.checked })
                            }}
                        />
                        <span>
                            Play a sound
                            <small className="block text-xs text-muted">
                                One chime for new notifications, only while {productName} is open.
                            </small>
                        </span>
                    </label>
                    <label className="flex items-center gap-2 text-xs text-muted">
                        At most every
                        <select
                            aria-label="Play the sound at most every"
                            value={current.soundMinutes}
                            disabled={disabled || !current.sound}
                            onChange={(e) => change({ soundMinutes: Number(e.target.value) })}
                        >
                            <option value={1}>1 minute</option>
                            <option value={5}>5 minutes</option>
                            <option value={15}>15 minutes</option>
                        </select>
                    </label>
                </div>
            </div>
        </section>
    )
}
