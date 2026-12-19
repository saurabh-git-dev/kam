import { forwardRef, type ComponentPropsWithoutRef } from "react"
import { useRouter } from "@tanstack/react-router"

// Keep ordinary hrefs for copy, new tabs, and modifier clicks.
export const AppLink = forwardRef<HTMLAnchorElement, ComponentPropsWithoutRef<"a">>(
    function AppLink({ onClick, ...props }, ref) {
        const router = useRouter()
        return (
            // oxlint-disable-next-line jsx-a11y/anchor-has-content, jsx-a11y/click-events-have-key-events, jsx-a11y/no-static-element-interactions -- content and href come in props; Enter on a link clicks it too
            <a
                {...props}
                ref={ref}
                onClick={(event) => {
                    onClick?.(event)
                    const link = event.currentTarget
                    if (
                        event.defaultPrevented ||
                        event.button !== 0 ||
                        event.metaKey ||
                        event.ctrlKey ||
                        event.altKey ||
                        event.shiftKey ||
                        link.target ||
                        link.hasAttribute("download") ||
                        link.origin !== location.origin
                    )
                        return
                    event.preventDefault()
                    router.history.push(link.pathname + link.search + link.hash)
                }}
            />
        )
    },
)
