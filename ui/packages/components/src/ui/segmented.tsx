import type * as React from "react"

import { ToggleGroup, ToggleGroupItem } from "./toggle-group"

/** A choice of one out of a few, shown side by side on a grey track. */
function Segmented(props: Omit<React.ComponentProps<typeof ToggleGroup>, "variant" | "size">) {
    return <ToggleGroup data-slot="segmented" variant="segmented" size="xs" {...props} />
}

function SegmentedItem(
    props: Omit<React.ComponentProps<typeof ToggleGroupItem>, "variant" | "size">,
) {
    return <ToggleGroupItem variant="segmented" size="xs" {...props} />
}

export { Segmented, SegmentedItem }
