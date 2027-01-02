import { lazy, Suspense } from "react"
import { projectsApi } from "../../../../shared/api/hooks/projects"
import { LoadingSettings } from "../../../../shared/components/LoadingPages"
import { LoadingPlans } from "../../../projects/components/Plans/LoadingPlans"
import { Plans } from "../../../projects/Plans"
import type { TemplateChange } from "../../../projects/Templates"
import { useBoard } from "../../hooks/useBoard"

const ProjectSettings = lazy(() =>
    import("../../../projects/ProjectSettings").then((m) => ({ default: m.ProjectSettings })),
)

export function SettingsArea() {
    const { workspace, projectKey, data, write } = useBoard()
    const inProject = { key: projectKey }
    return (
        <div className="flex min-h-0 flex-1 flex-col">
            <Suspense fallback={<LoadingSettings />}>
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

export function PlansArea() {
    const { area, loading, data, workspace, projectKey, openItem } = useBoard()
    const kind = area === "cycles" ? "cycle" : "module"
    if (loading) return <LoadingPlans kind={kind} />
    return (
        <div className="slim-scrollbar min-h-0 flex-1 overflow-auto">
            <div className="mx-auto max-w-275 px-[clamp(16px,4vw,52px)] py-8 wrap-anywhere **:[.kam-editor]:text-sm">
                {(area === "cycles" || area === "modules") && (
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
