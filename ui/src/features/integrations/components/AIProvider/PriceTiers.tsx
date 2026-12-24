import type { PriceTier } from "@kam/api"
import { Button } from "@kam/ui"
import { Trash2 } from "@kam/ui/icons"
import { IconAction } from "../../../settings/SettingsParts"

const number = (text: string) => (text.trim() === "" ? undefined : Number(text))

/** Prices that apply instead when the prompt reaches a size. The highest step reached counts for the whole call. */
export function PriceTiers({
    tiers,
    onChange,
}: {
    tiers: PriceTier[]
    onChange: (next: PriceTier[]) => void
}) {
    const set = (i: number, part: Partial<PriceTier>) =>
        onChange(tiers.map((one, at) => (at === i ? { ...one, ...part } : one)))
    return (
        <fieldset>
            <small>From a prompt of so many tokens, these prices count for the whole call.</small>
            {tiers.map((one, i) => (
                <div
                    key={i}
                    className="grid grid-cols-[repeat(4,minmax(0,1fr))_auto] items-end gap-2"
                >
                    <label>
                        From tokens
                        <input
                            type="number"
                            min={1}
                            required
                            value={one.minPromptTokens}
                            onChange={(event) =>
                                set(i, { minPromptTokens: Number(event.target.value) })
                            }
                        />
                    </label>
                    <label>
                        Input
                        <input
                            type="number"
                            min={0}
                            step="any"
                            required
                            value={one.input}
                            onChange={(event) => set(i, { input: Number(event.target.value) })}
                        />
                    </label>
                    <label>
                        Output
                        <input
                            type="number"
                            min={0}
                            step="any"
                            required
                            value={one.output}
                            onChange={(event) => set(i, { output: Number(event.target.value) })}
                        />
                    </label>
                    <label>
                        Cache read
                        <input
                            type="number"
                            min={0}
                            step="any"
                            value={one.cacheRead ?? ""}
                            onChange={(event) => set(i, { cacheRead: number(event.target.value) })}
                        />
                    </label>
                    <IconAction
                        label="Remove this step"
                        onClick={() => onChange(tiers.filter((_, at) => at !== i))}
                    >
                        <Trash2 />
                    </IconAction>
                </div>
            ))}
            <Button
                type="button"
                variant="outline"
                className="justify-self-start"
                onClick={() =>
                    onChange([...tiers, { minPromptTokens: 200000, input: 0, output: 0 }])
                }
            >
                Add a step
            </Button>
        </fieldset>
    )
}
