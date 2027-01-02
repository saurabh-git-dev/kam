import {
    Archive as ArchiveIcon,
    Ban,
    Download,
    FileText,
    GitBranch,
    Info,
    SlidersHorizontal,
    Sparkles,
    Layers,
    Tag,
    Upload,
    UserRound,
    Workflow,
} from "@kam/ui/icons"
import { useFeatureCheck } from "../../../../shared/lib/features"
import type { ReactNode } from "react"
import { can, useMe } from "../../../../shared/lib/me"
import { ProjectPilotAccess } from "../../../pilot/Summaries"
import { usePilotStatus } from "../../../pilot/usePilotStatus"
import { SectionsFrame } from "../../../settings/components/SectionsFrame"
import { Section } from "../../../settings/SettingsParts"
import type { Template, TemplateChange } from "../../Templates"
import { useProjects } from "../../useProjects"
import { ProjectImport } from "../Import"
import { WorkflowSettings } from "../Workflow"
import { Archive } from "./Archive"
import { Export } from "./Export"
import { Features } from "./Features"
import { General } from "./General"
import { Members } from "./Members"
import { Repositories } from "./Repositories"
import { Templates } from "./Templates"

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
    const ai = usePilotStatus(workspace).data?.projects.find((one) => one.key === projectKey)
    const project = useProjects(workspace).data?.find((one) => one.key === projectKey)
    const me = useMe().data
    const on = useFeatureCheck(projectKey)
    const base = "/projects/" + encodeURIComponent(projectKey) + "?section=settings"
    const archived = !!project?.archivedAt
    const canArchive = !!project?.canArchive
    const parts = [
        { id: "general", label: "General", Icon: Info, shown: canManage && !!project && !archived },
        { id: "members", label: "Members", Icon: UserRound, shown: true },
        { group: "Work", id: "statuses", label: "Statuses", Icon: Workflow, shown: canManage },
        { group: "Work", id: "labels", label: "Labels", Icon: Tag, shown: canManage },
        { group: "Work", id: "blocked", label: "Blocked work", Icon: Ban, shown: canManage },
        {
            group: "Work",
            id: "fields",
            label: "Fields",
            Icon: SlidersHorizontal,
            shown: canManage && on("customFields"),
        },
        {
            group: "Work",
            id: "templates",
            label: "Templates",
            Icon: FileText,
            shown: canManage && on("templates"),
        },
        {
            group: "Work",
            id: "features",
            label: "Features",
            Icon: Layers,
            shown: canManage && !!project && !archived,
        },
        {
            group: "Tools",
            id: "repositories",
            label: "Repositories",
            Icon: GitBranch,
            shown: canManageRepositories,
        },
        { group: "Tools", id: "pilot", label: "Pilot", Icon: Sparkles, shown: !!ai?.canManage },
        {
            group: "Data",
            id: "import",
            label: "Import",
            Icon: Upload,
            shown: canArchive && !archived,
        },
        { group: "Data", id: "export", label: "Export", Icon: Download, shown: canArchive },
        {
            group: "Data",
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
    // In the order of the list, a group for each title, the first without one.
    const groups = [undefined, "Work", "Tools", "Data"]
        .map((title) => ({ title, entries: parts.filter((one) => one.group === title) }))
        .filter((group) => group.entries.length)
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
            <Members projectKey={projectKey} workspace={workspace} canManage={canManageMembers} />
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
        features: project && <Features workspace={workspace} project={project} />,
        repositories: <Repositories projectKey={projectKey} />,
        pilot: (
            <Section title="Pilot" about="What Pilot may read and change in this project.">
                <ProjectPilotAccess projectKey={projectKey} workspace={workspace} />
            </Section>
        ),
        import: <ProjectImport workspace={workspace} projectKey={projectKey} />,
        export: <Export projectKey={projectKey} />,
        archive: project && <Archive workspace={workspace} project={project} />,
    }
    return (
        <SectionsFrame
            label="Project settings"
            heading={<span className="truncate">{project?.name ?? projectKey}</span>}
            groups={groups}
            current={current}
        >
            {pages[current]}
        </SectionsFrame>
    )
}
