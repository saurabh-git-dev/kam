import { Button } from "@kam/ui"
import { cloneElement, lazy, Suspense, type ComponentProps, type ReactNode } from "react"

const ButtonTip = lazy(() => import("./ButtonTip").then((m) => ({ default: m.ButtonTip })))

/** An icon button of the app's frame. Its tooltip's code loads after the first screen, which stays small. */
export function FrameButton({
    label,
    keys,
    children,
    ...props
}: Omit<ComponentProps<typeof Button>, "children" | "aria-label"> & {
    label: string
    /** The shortcut's keys, shown in the tooltip. */
    keys?: string
    children: ReactNode
}) {
    const button = <Button variant="ghost" size="icon-sm" aria-label={label} {...props} />
    return (
        <Suspense fallback={cloneElement(button, {}, children)}>
            <ButtonTip label={label} keys={keys} button={button}>
                {children}
            </ButtonTip>
        </Suspense>
    )
}
