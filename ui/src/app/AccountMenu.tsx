import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuSeparator,
    DropdownMenuTrigger,
} from "@kam/ui"
import { Keyboard, LogOut, Settings2 } from "@kam/ui/icons"
import { useRouter } from "@tanstack/react-router"
import { useRef, type ReactElement } from "react"
import { KeyCaps } from "../shared/components/KeyCaps"
import { useShortcutKeys } from "../shared/keyboard/keyMap"
import { openShortcutSheet } from "./WorkspaceKeys"

// Shortcuts are for a big screen with a real pointer: a keyboard is likely there.
const keyboardLikely = "(hover: hover) and (pointer: fine) and (min-width: 1024px)"

/**
 * The person's menu at the sidebar's foot: the shortcuts, Settings and signing out. It opens beside the sidebar, level
 * with the row's foot, and moves within the window when there is no room.
 */
export function AccountMenu({ trigger, logout }: { trigger: ReactElement; logout: () => void }) {
    const router = useRouter()
    const sheetKeys = useShortcutKeys("shortcuts")
    // What was chosen runs once the menu has closed, so a dialog it opens keeps the focus.
    const chosen = useRef<() => void>(undefined)
    const choose = (run: () => void) => () => void (chosen.current = run)
    return (
        <DropdownMenu
            onOpenChangeComplete={(open) => {
                if (open) return
                chosen.current?.()
                chosen.current = undefined
            }}
        >
            <DropdownMenuTrigger render={trigger} />
            <DropdownMenuContent side="right" align="end" className="w-auto min-w-44">
                {matchMedia(keyboardLikely).matches && (
                    <DropdownMenuItem onClick={choose(openShortcutSheet)}>
                        <Keyboard />
                        <span className="flex-1">Shortcuts</span>
                        <KeyCaps keys={sheetKeys} />
                    </DropdownMenuItem>
                )}
                <DropdownMenuItem onClick={choose(() => router.history.push("/settings/profile"))}>
                    <Settings2 />
                    Settings
                </DropdownMenuItem>
                <DropdownMenuSeparator />
                <DropdownMenuItem onClick={choose(logout)}>
                    <LogOut />
                    Sign out
                </DropdownMenuItem>
            </DropdownMenuContent>
        </DropdownMenu>
    )
}
