import { lazy, Suspense, useState } from "react"
import { useNavigate } from "@tanstack/react-router"
import { useShortcuts } from "../shared/keyboard/useShortcuts"

const ShortcutSheet = lazy(() =>
    import("../shared/components/ShortcutSheet").then((m) => ({ default: m.ShortcutSheet })),
)

/** The shortcuts that work on every page of the workspace, and the "?" list. */
export function WorkspaceKeys() {
    const navigate = useNavigate()
    const [sheet, setSheet] = useState(false)
    useShortcuts({
        shortcuts: () => setSheet(true),
        "go-inbox": () => void navigate({ to: "/inbox" }),
        "go-my-work": () => void navigate({ to: "/my-work" }),
        "go-search": () => void navigate({ to: "/search" }),
    })
    return (
        sheet && (
            <Suspense>
                <ShortcutSheet onDismiss={() => setSheet(false)} />
            </Suspense>
        )
    )
}
