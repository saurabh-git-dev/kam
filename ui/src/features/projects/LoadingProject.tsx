import { LoadingBoard } from "../../shared/components/LoadingBoard"
import { LoadingSettings } from "../../shared/components/LoadingPages"
import { LoadingPlans } from "./components/Plans/LoadingPlans"
import type { Area } from "./projectArea"

/** A project's page while its code or its data is on the way, in the shape of the part the address opens. */
export function LoadingProject({ area }: { area: Area }) {
    if (area === "settings") return <LoadingSettings />
    if (area === "cycles") return <LoadingPlans kind="cycle" />
    if (area === "modules") return <LoadingPlans kind="module" />
    return <LoadingBoard />
}
