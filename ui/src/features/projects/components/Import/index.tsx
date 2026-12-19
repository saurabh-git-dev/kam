import { Button } from "@kam/ui"
import { LoadingRows } from "../../../../shared/components/Loading"
import { Section } from "../../../settings/SettingsParts"
import { useImports } from "../../hooks/useImports"
import { Running } from "./Running"
import { StartImport } from "./StartImport"
import { Summary } from "./Summary"
import { running } from "./types"

/** Brings work items from another tracker into this project, for people who manage it. What runs or ran last comes
 *  first, then the steps of a new import. */
export function ProjectImport({ projectKey }: { projectKey: string }) {
    const list = useImports(projectKey)
    const latest = list.data?.runs[0]
    return (
        <Section
            title="Import"
            about="Bring work items from Linear, Jira, GitHub Issues or a CSV file into this project, with their comments. Imported items can be seen by everyone who can open this project."
        >
            <Imports projectKey={projectKey} list={list} latest={latest} />
        </Section>
    )
}

function Imports({
    projectKey,
    list,
    latest,
}: {
    projectKey: string
    list: ReturnType<typeof useImports>
    latest?: NonNullable<ReturnType<typeof useImports>["data"]>["runs"][number]
}) {
    if (list.isPending) return <LoadingRows label="Loading imports" />
    if (list.error)
        return (
            <p role="alert">
                {list.error.message}{" "}
                <Button variant="link" className="h-auto p-0" onClick={() => list.refetch()}>
                    Try again
                </Button>
            </p>
        )
    if (latest && running(latest))
        return <Running projectKey={projectKey} run={latest} states={list.data.states} />
    return (
        <div className="grid gap-8">
            {latest && <Summary run={latest} />}
            {list.data.canImport && (
                <StartImport key={latest?.id} projectKey={projectKey} last={latest} />
            )}
        </div>
    )
}
