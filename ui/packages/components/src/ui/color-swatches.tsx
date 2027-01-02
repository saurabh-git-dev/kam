import * as React from "react"
import { Plus } from "../icons"
import { cn } from "../lib/utils"

const swatch =
    "size-6 shrink-0 rounded-full focus-ring aria-pressed:ring-2 aria-pressed:ring-primary aria-pressed:ring-offset-2 aria-pressed:ring-offset-panel"

/** A row of colours to choose from, and with `custom` the browser's colour field for any other, round like the rest. */
function ColorSwatches({
    colors,
    value,
    onChange,
    custom = false,
    className,
}: {
    colors: readonly string[]
    value: string | undefined
    onChange: (color: string) => void
    custom?: boolean
    className?: string
}) {
    const chosen = value?.toLowerCase()
    return (
        <div
            role="group"
            aria-label="Colour"
            data-slot="color-swatches"
            className={cn("flex flex-wrap items-center gap-2", className)}
        >
            {colors.map((color) => (
                <button
                    type="button"
                    key={color}
                    className={swatch}
                    style={{ background: color }}
                    aria-label={"Colour " + color}
                    aria-pressed={chosen === color.toLowerCase()}
                    onClick={() => onChange(color)}
                />
            ))}
            {custom && (
                // The browser's colour field, invisible over a round "+" so it sits with the swatches.
                <label
                    title="Another colour"
                    className="relative flex size-6 shrink-0 cursor-pointer items-center justify-center rounded-full border border-dashed border-line-strong text-ink-faint hover:text-ink has-focus-visible:shadow-(--k-ring)"
                >
                    <Plus size={14} aria-hidden />
                    <input
                        type="color"
                        className="absolute inset-0 m-0 size-full cursor-pointer opacity-0"
                        aria-label="Another colour"
                        value={value || colors[0]}
                        onChange={(event) => onChange(event.target.value)}
                    />
                </label>
            )}
        </div>
    )
}

export { ColorSwatches }
