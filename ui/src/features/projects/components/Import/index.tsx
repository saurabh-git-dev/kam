import { Button } from "@kam/ui"
import { LoadingRows } from "../../../../shared/components/Loading"
import { Section } from "../../../settings/SettingsParts"
import { useImports } from "../../hooks/useImports"
import { Review } from "./Review"
import { Running } from "./Running"
import { StartImport } from "./StartImport"
import { Summary } from "./Summary"
import { running } from "./types"

export function ProjectImport({
    workspace,
    projectKey,
}: {
    workspace: string
    projectKey: string
}) {
    const list = useImports(projectKey)
    const latest = list.data?.runs[0]
    return (
        <Section
            title="Import"
            about="Bring work items from Linear, Jira, GitHub Issues, Trello, Asana or any CSV file into this project, with their comments. Imported items can be seen by everyone who can open this project."
        >
            <Imports workspace={workspace} projectKey={projectKey} list={list} latest={latest} />
        </Section>
    )
}

function Imports({
    workspace,
    projectKey,
    list,
    latest,
}: {
    workspace: string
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
    if (latest?.phase === "mapping" && latest.preview)
        return (
            <Review
                key={latest.id}
                workspace={workspace}
                projectKey={projectKey}
                run={latest}
                preview={latest.preview}
                states={list.data.states}
                members={list.data.members}
            />
        )
    if (latest && running(latest)) return <Running projectKey={projectKey} run={latest} />
    return (
        <div className="grid gap-8">
            {latest && <Summary run={latest} />}
            {list.data.canImport && (
                <StartImport key={latest?.id} projectKey={projectKey} last={latest} />
            )}
        </div>
    )
}
