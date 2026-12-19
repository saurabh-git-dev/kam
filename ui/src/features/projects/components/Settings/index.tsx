import {
    Archive as ArchiveIcon,
    Ban,
    Download,
    FileText,
    GitBranch,
    Info,
    SlidersHorizontal,
    Sparkles,
    Tag,
    Upload,
    UserRound,
    Workflow,
} from "@kam/ui/icons"
import type { ReactNode } from "react"
import { WithSideMenu } from "../../../../shared/components/SideMenu"
import { can, useMe } from "../../../../shared/lib/me"
import { ProjectAI } from "../../../pilot/Summaries"
import { useAI } from "../../../pilot/useAI"
import { Section } from "../../../settings/SettingsParts"
import type { Template, TemplateChange } from "../../Templates"
import { useProjects } from "../../useProjects"
import { ProjectImport } from "../Import"
import { WorkflowSettings } from "../Workflow"
import { Archive } from "./Archive"
import { Export } from "./Export"
import { General } from "./General"
import { Members } from "./Members"
import { Repositories } from "./Repositories"
import { Templates } from "./Templates"

/** The settings of one project. Parts that someone may not change are not in the menu. */
export function ProjectSettings({
    workspace,
    projectKey,
    canManage,
    canManageMembers,
    canManageRepositories,
    templates,
    labels,
    pending,
    save,
}: {
    workspace: string
    projectKey: string
    canManage: boolean
    canManageMembers: boolean
    canManageRepositories: boolean
    templates: Template[]
    labels: { id: string; name: string }[]
    pending: boolean
    save: (change: TemplateChange, onSuccess?: () => void) => void
}) {
    const ai = useAI(workspace).data?.projects.find((one) => one.key === projectKey)
    const project = useProjects(workspace).data?.find((one) => one.key === projectKey)
    const me = useMe().data
    const base = "/projects/" + encodeURIComponent(projectKey) + "?section=settings"
    const archived = !!project?.archivedAt
    const canArchive = !!project?.canArchive
    const parts = [
        { id: "general", label: "General", Icon: Info, shown: canManage && !!project && !archived },
        { id: "members", label: "Members", Icon: UserRound, shown: true },
        { id: "statuses", label: "Statuses", Icon: Workflow, shown: canManage },
        { id: "labels", label: "Labels", Icon: Tag, shown: canManage },
        { id: "blocked", label: "Blocked work", Icon: Ban, shown: canManage },
        { id: "fields", label: "Fields", Icon: SlidersHorizontal, shown: canManage },
        { id: "templates", label: "Templates", Icon: FileText, shown: canManage },
        {
            id: "repositories",
            label: "Repositories",
            Icon: GitBranch,
            shown: canManageRepositories,
        },
        { id: "pilot", label: "Pilot AI", Icon: Sparkles, shown: !!ai?.canManage },
        { id: "import", label: "Import", Icon: Upload, shown: canArchive && !archived },
        { id: "export", label: "Export", Icon: Download, shown: canArchive },
        {
            id: "archive",
            label: "Archive",
            Icon: ArchiveIcon,
            shown: canArchive || (archived && can(me, "projects.delete")),
        },
    ]
        .filter((one) => one.shown)
        .map(({ shown: _, ...one }, index) => ({
            ...one,
            href: base + (index === 0 ? "" : "&part=" + one.id),
        }))
    const asked = new URLSearchParams(location.search).get("part")
    // Links from before these were separate pages.
    const wanted = asked === "workflow" ? "statuses" : asked
    const current = parts.find((one) => one.id === wanted)?.id ?? parts[0].id
    const workflow = (part: "statuses" | "labels" | "blocked" | "fields") => (
        <WorkflowSettings key={part} workspace={workspace} projectKey={projectKey} part={part} />
    )
    const pages: Record<string, ReactNode> = {
        general: project && <General key={project.key} workspace={workspace} project={project} />,
        members: (
            <Section title="Members" about="Who can open this project, and what they may do in it.">
                <Members
                    projectKey={projectKey}
                    workspace={workspace}
                    canManage={canManageMembers}
                />
            </Section>
        ),
        statuses: workflow("statuses"),
        labels: workflow("labels"),
        blocked: workflow("blocked"),
        fields: workflow("fields"),
        templates: (
            <Section
                title="Templates"
                about="Work items that start with a title, a text and labels."
            >
                <Templates templates={templates} labels={labels} pending={pending} save={save} />
            </Section>
        ),
        repositories: <Repositories projectKey={projectKey} />,
        pilot: (
            <Section title="Pilot AI" about="What Pilot may read and change in this project.">
                <ProjectAI projectKey={projectKey} workspace={workspace} />
            </Section>
        ),
        import: <ProjectImport projectKey={projectKey} />,
        export: <Export projectKey={projectKey} />,
        archive: project && <Archive workspace={workspace} project={project} />,
    }
    return (
        <WithSideMenu label="Project settings" groups={[{ entries: parts }]} current={current}>
            {pages[current]}
        </WithSideMenu>
    )
}
