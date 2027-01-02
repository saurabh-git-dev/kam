import * as React from "react"
import { cn } from "../lib/utils"

const swatch =
    "size-6 shrink-0 rounded-full focus-ring aria-pressed:ring-2 aria-pressed:ring-primary aria-pressed:ring-offset-2 aria-pressed:ring-offset-panel"

/** A row of colours to choose from, and with `custom` the browser's colour field for any other. */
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
                <input
                    type="color"
                    className="m-0 h-6 w-8 cursor-pointer rounded-sm border border-line bg-panel p-0.5 focus-ring"
                    aria-label="Another colour"
                    title="Another colour"
                    value={value || colors[0]}
                    onChange={(event) => onChange(event.target.value)}
                />
            )}
        </div>
    )
}

export { ColorSwatches }
