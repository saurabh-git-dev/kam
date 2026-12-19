import { DoneWhenMerged } from "./DoneWhenMerged"
import { HostLinks, type LinksProps } from "./HostLinks"
import { useDevelopment } from "./useDevelopment"

export type { DevelopmentLink } from "@kam/api"
export { DevelopmentActivity, DevelopmentEventRef, MergedBy } from "./Activity"
export { HostMark, HostStack, useHostCounts } from "./Marks"
export { DevelopmentSummary } from "./Summary"
export { useDevelopment } from "./useDevelopment"
export { kindIcons, stateTones } from "./words"

/** The Development tab: what GitHub and each other code host have on an item, and the done-when-merged rule. */
export function DevelopmentLinks(props: LinksProps) {
    const { data } = useDevelopment(props.itemURL)
    const hosts = data?.hosts ?? []
    return (
        <>
            {!(hosts.length && data?.github === "unavailable") && <HostLinks {...props} />}
            {hosts.map((host) => (
                <HostLinks key={host.id} {...props} host={host} />
            ))}
            <DoneWhenMerged {...props} />
        </>
    )
}
