import type { RenameInputFeaturesOffEnum } from "@kam/api"
import { useQuery } from "@tanstack/react-query"
import { featuresOptions } from "../../../../shared/api/hooks/features"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { LoadingRows } from "../../../../shared/components/Loading"
import { projectFeatures } from "../../../settings/featureNames"
import { Section, Summary, SwitchRow } from "../../../settings/SettingsParts"
import { useRenameProject, type Project } from "../../useProjects"

/** The parts of kam this project turns off for itself, within what the workspace has on. */
export function Features({ workspace, project }: { workspace: string; project: Project }) {
    const workspaceOn = useQuery(featuresOptions())
    const change = useRenameProject(workspace, project.key)
    const off = project.featuresOff
    const set = (id: string, on: boolean) =>
        change.mutate({
            featuresOff: (on
                ? off.filter((one) => one !== id)
                : [...off, id]) as RenameInputFeaturesOffEnum[],
        })
    // Code links have no workspace switch, so only a switch that is false turns one off here.
    const switches = workspaceOn.data
    const onInWorkspace = (id: string) =>
        !switches || switches[id as keyof typeof switches] !== false
    const shown = projectFeatures.filter(([id]) => onInWorkspace(id))
    return (
        <Section
            title="Features"
            about="Turn off for this project what it doesn't use. Off hides it here and keeps its data."
        >
            <Summary
                facts={[
                    { label: "On here", value: shown.filter(([id]) => !off.includes(id)).length },
                    { label: "Off here", value: off.length, tone: off.length ? "off" : undefined },
                    {
                        label: "Off in the workspace",
                        value: projectFeatures.length - shown.length,
                    },
                ]}
            />
            <ErrorText error={workspaceOn.error ?? change.error} />
            {workspaceOn.isPending ? (
                <LoadingRows label="Loading features" />
            ) : (
                <div className="overflow-hidden rounded-xl border bg-panel">
                    {projectFeatures.map(([id, name, about]) => (
                        <SwitchRow
                            key={id}
                            name={name}
                            about={onInWorkspace(id) ? about : "Off in the workspace."}
                            checked={onInWorkspace(id) && !off.includes(id)}
                            disabled={!onInWorkspace(id) || change.isPending}
                            onChange={(on) => set(id, on)}
                        />
                    ))}
                </div>
            )}
        </Section>
    )
}
