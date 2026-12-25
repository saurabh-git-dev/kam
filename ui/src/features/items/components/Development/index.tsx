import { ErrorText } from "../../../../shared/components/ErrorText"
import { DoneWhenMerged } from "./DoneWhenMerged"
import { HostLinks, type LinksProps } from "./HostLinks"
import { useDevelopment } from "./useDevelopment"

export type { DevelopmentLink } from "@kam/api"
export { DevelopmentActivity, DevelopmentEventRef, MergedBy } from "./Activity"
export { HostMark, HostStack, hostCounts } from "./Marks"
export { DevelopmentSummary } from "./Summary"
export { useDevelopment } from "./useDevelopment"
export { kindIcons, short, stateTones } from "./words"

export function DevelopmentLinks(props: LinksProps) {
    const { data, isPending, error } = useDevelopment(props.itemURL)
    const hosts = data?.hosts ?? []
    // A host that is unavailable is only worth a word when no other host is there.
    const shown = hosts.every((host) => host.status === "unavailable")
        ? hosts
        : hosts.filter((host) => host.status !== "unavailable")
    return (
        <>
            {isPending && <p className="text-sm text-muted">Checking the code hosts…</p>}
            <ErrorText error={error} />
            {shown.map((host) => (
                <HostLinks
                    key={host.id}
                    {...props}
                    host={host}
                    settingsPath={data?.settingsPath ?? ""}
                />
            ))}
            <DoneWhenMerged {...props} />
        </>
    )
}
