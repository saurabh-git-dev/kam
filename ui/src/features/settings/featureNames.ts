import type { Features } from "@kam/api"

export type FeatureSwitch = Exclude<keyof Features, "brandColor" | "offInProjects">

/** The parts of kam the workspace can turn off, with what each one is. */
export const workspaceFeatures: [FeatureSwitch, string, string][] = [
    ["cycles", "Cycles", "Time-boxed plans of work."],
    ["modules", "Modules", "Groups of work inside a project."],
    ["wiki", "Wiki", "Pages for the team."],
    ["scheduleViews", "Timeline and calendar", "Views of work over time."],
    ["templates", "Templates", "Work items that start with a title, a text and labels."],
    ["customFields", "Custom fields", "Fields a project adds to its work items."],
    ["decisions", "Decision drafts", "Weekly drafts as pull requests in the decisions repository."],
]

/** The parts one project can turn off for itself. */
export const projectFeatures: [string, string, string][] = [
    ...workspaceFeatures.filter(([id]) => id !== "wiki" && id !== "decisions"),
    ["codeLinks", "Code links", "Pull requests and branches linked to work items."],
]
