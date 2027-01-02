import { Segmented, SegmentedItem } from "@kam/ui"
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
                        <small className="block text-xs text-ink-faint">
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
                            <small className="block text-xs text-ink-faint">
                                One chime for new notifications, only while {productName} is open.
                            </small>
                        </span>
                    </label>
                    <div className="flex items-center gap-2 text-xs text-ink-faint">
                        At most every
                        <Segmented
                            aria-label="Play the sound at most every"
                            value={[String(current.soundMinutes)]}
                            disabled={disabled || !current.sound}
                            onValueChange={([minutes]) =>
                                minutes && change({ soundMinutes: Number(minutes) })
                            }
                        >
                            <SegmentedItem value="1">1 minute</SegmentedItem>
                            <SegmentedItem value="5">5 minutes</SegmentedItem>
                            <SegmentedItem value="15">15 minutes</SegmentedItem>
                        </Segmented>
                    </div>
                </div>
            </div>
        </section>
    )
}
