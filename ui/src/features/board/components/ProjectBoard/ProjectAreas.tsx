import { lazy, Suspense } from "react"
import { projectsApi } from "../../../../shared/api/hooks/projects"
import { LoadingRows } from "../../../../shared/components/Loading"
import { Plans } from "../../../projects/Plans"
import type { TemplateChange } from "../../../projects/Templates"
import { useBoard } from "../../hooks/useBoardContext"

const ProjectSettings = lazy(() =>
    import("../../../projects/ProjectSettings").then((m) => ({ default: m.ProjectSettings })),
)

/** The settings of the project, with its templates saved through the board. */
export function SettingsArea() {
    const { workspace, projectKey, data, write } = useBoard()
    const inProject = { key: projectKey }
    return (
        <div className="min-h-0 flex-1 overflow-auto">
            <Suspense fallback={<LoadingRows label="Loading settings" className="p-6" />}>
                <ProjectSettings
                    workspace={workspace}
                    projectKey={projectKey}
                    canManage={data.canManage}
                    canManageMembers={data.canManageMembers}
                    canManageRepositories={data.canManageRepositories}
                    templates={data.templates}
                    labels={data.labels}
                    pending={write.isPending}
                    save={({ id, body }: TemplateChange, onSuccess) =>
                        write.mutate(
                            () =>
                                !body
                                    ? projectsApi.deleteTemplate({ ...inProject, id: id! })
                                    : id
                                      ? projectsApi.updateTemplate({ ...inProject, id, body })
                                      : projectsApi.addTemplate({ ...inProject, body }),
                            { onSuccess },
                        )
                    }
                />
            </Suspense>
        </div>
    )
}

/** The cycles or the modules of the project. */
export function PlansArea() {
    const { area, loading, data, workspace, projectKey, openItem } = useBoard()
    const kind = area === "cycles" ? "cycle" : "module"
    return (
        <div className="min-h-0 flex-1 overflow-auto">
            <div className="mx-auto max-w-275 px-[clamp(16px,4vw,52px)] py-8 wrap-anywhere **:[.kam-editor]:text-sm">
                {loading && <LoadingRows label="Loading project" rows={6} />}
                {!loading && (area === "cycles" || area === "modules") && (
                    <Plans
                        key={area + new URLSearchParams(location.search).get(kind)}
                        kind={kind}
                        plans={area === "cycles" ? data.cycles : data.modules}
                        items={data.items}
                        states={data.states}
                        people={data.people}
                        workspace={workspace}
                        projectKey={projectKey}
                        canEdit={data.canEdit}
                        openItem={openItem}
                    />
                )}
            </div>
        </div>
    )
}
