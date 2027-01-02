import type { ReactNode } from "react"
import { Segmented, SegmentedItem } from "@kam/ui"
import { useRouter } from "@tanstack/react-router"
import { AppMark } from "../../../shared/components/AppMark"
import type { Me } from "../../../shared/lib/me"
import { seesWorkspace, settingsMenu, type SettingsHalf } from "../settingsMenu"
import { isPersonalSection, openSections } from "../settingsSections"
import { SectionsFrame } from "./SectionsFrame"

/** Settings, in two halves: You for everyone, Workspace for someone with an admin permission. */
export function SettingsFrame({
    me,
    current,
    children,
}: {
    me: Me
    current: string
    children: ReactNode
}) {
    const router = useRouter()
    const half: SettingsHalf = isPersonalSection(current) ? "you" : "workspace"
    const halves = seesWorkspace(me) && (
        <Segmented
            aria-label="Whose settings"
            className="mx-1 mb-3 w-auto flex-nowrap"
            value={[half]}
            onValueChange={([one]) => {
                if (!one || one === half) return
                const first = one === "you" ? "profile" : openSections(me)[0][0]
                router.history.push("/settings/" + first)
            }}
        >
            <SegmentedItem value="you" className="flex-1">
                You
            </SegmentedItem>
            <SegmentedItem value="workspace" className="flex-1">
                Workspace
            </SegmentedItem>
        </Segmented>
    )
    return (
        <SectionsFrame
            label="Settings"
            heading={
                <>
                    <AppMark size={28} className="shrink-0" />
                    <span className="truncate" title={me.instance}>
                        {me.instance}
                    </span>
                </>
            }
            top={halves}
            groups={settingsMenu(me, half)}
            current={current}
        >
            {children}
        </SectionsFrame>
    )
}
