import type { DevelopmentLink, HiddenLink } from "@kam/api"
import {
    Ban,
    CircleAlert,
    CircleDot,
    Code,
    GitBranch,
    GitMerge,
    GitPullRequest,
    Pencil,
} from "@kam/ui/icons"
import { cn } from "@kam/ui"

export const stateNames = {
    open: "Open",
    draft: "Draft",
    closed: "Closed",
    merged: "Merged",
}

/** The colour of each state of a link, for its icons. */
export const stateTones = {
    open: cn("text-emerald-600 dark:text-emerald-400"),
    draft: cn("text-muted"),
    closed: cn("text-rose-600 dark:text-rose-400"),
    merged: cn("text-violet-600 dark:text-violet-400"),
}

export const stateIcons = {
    open: CircleDot,
    draft: Pencil,
    closed: Ban,
    merged: GitMerge,
}

export const kindNames = {
    issue: "Issue",
    pull_request: "Pull request",
    branch: "Branch",
    commit: "Commit",
}

export const kindIcons = {
    issue: CircleAlert,
    pull_request: GitPullRequest,
    branch: GitBranch,
    commit: Code,
}

const plurals = {
    issue: "issues",
    pull_request: "pull requests",
    branch: "branches",
    commit: "commits",
}

/** A merge request on GitLab has a negative number. */
export const kindName = (link: Pick<DevelopmentLink, "kind" | "number">) =>
    link.number < 0 ? "Merge request" : kindNames[link.kind]

/** "#12", "!12" on GitLab, ":main" for a branch, "@1a2b3c4d" for a commit. */
export function short(link: Pick<DevelopmentLink, "kind" | "number" | "ref">) {
    if (link.ref) return link.kind === "commit" ? "@" + link.ref.slice(0, 8) : ":" + link.ref
    return link.number < 0 ? "!" + -link.number : "#" + link.number
}

/** A merge, said short: "PR merged", or "MR merged" on GitLab. */
export const mergedWord = (mergeRequests: boolean) => (mergeRequests ? "MR merged" : "PR merged")

type HiddenRow = { kind: HiddenLink["kind"]; why: HiddenLink["why"]; label: string }

/** Issues and pull requests are shown one by one. Branches and commits can be many, so they are counted. */
export function hiddenRows(hidden: HiddenLink[], mergeRequests: boolean): HiddenRow[] {
    const name = (kind: HiddenLink["kind"]) =>
        mergeRequests && kind === "pull_request" ? "Merge request" : kindNames[kind]
    const rows = hidden
        .filter((one) => one.kind === "issue" || one.kind === "pull_request")
        .map((one) => ({ ...one, label: name(one.kind) }))
    for (const kind of ["branch", "commit"] as const) {
        const all = hidden.filter((one) => one.kind === kind)
        if (all.length)
            rows.push({
                kind,
                why: all[0].why,
                label: all.length > 1 ? all.length + " " + plurals[kind] : name(kind),
            })
    }
    return rows
}

/** Why the details of a link are hidden, in words. */
export function hiddenReason(why: HiddenLink["why"], name: string, github: boolean) {
    const account = github ? "your GitHub account" : "your account at " + name
    if (why === "unlinked") return "Link " + account + " to see more details here."
    if (why === "reconnect") return "Reconnect " + account + " to see more details here."
    if (why === "unverified") return name + " did not answer, so the details are hidden for now."
    return "Your account doesn't have permission to view more details."
}

export function linkError(status: number) {
    if (status === 400)
        return "Enter the URL of an issue, pull request or merge request on GitHub or a connected code host."
    if (status === 409) return "Reconnect your account in Integrations, then try again."
    if (status === 422) return "There is nothing at this URL that your account can open."
    if (status === 502) return "The code host did not respond. Try again."
    return "Could not save. Check your project access."
}
