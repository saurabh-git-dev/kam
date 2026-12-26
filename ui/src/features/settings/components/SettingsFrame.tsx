import type { ReactNode } from "react"
import { AppMark } from "../../../shared/components/AppMark"
import type { Me } from "../../../shared/lib/me"
import { settingsMenu } from "../settingsMenu"
import { SectionsFrame } from "./SectionsFrame"

/** The workspace's Settings, its sections beside the page. */
export function SettingsFrame({
    me,
    current,
    children,
}: {
    me: Me
    current: string
    children: ReactNode
}) {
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
            groups={settingsMenu(me)}
            current={current}
        >
            {children}
        </SectionsFrame>
    )
}
