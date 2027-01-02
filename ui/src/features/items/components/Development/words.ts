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
import { Refused } from "../../../../shared/lib/request"
import { codeHost } from "../../../../providers/registry"

export const stateNames = {
    open: "Open",
    draft: "Draft",
    closed: "Closed",
    merged: "Merged",
}

export const stateTones = {
    open: cn("text-emerald-600 dark:text-emerald-400"),
    draft: cn("text-ink-faint"),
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

/** Whether the hosts of a kind call their pull requests merge requests. */
export const mergeRequestsAt = (hostKind?: string) => !!codeHost(hostKind)?.mergeRequests

type Linked = Pick<DevelopmentLink, "kind" | "number" | "ref" | "hostKind">

const isMergeRequest = (link: Linked) =>
    link.kind === "pull_request" && mergeRequestsAt(link.hostKind)

export const kindName = (link: Linked) =>
    isMergeRequest(link) ? "Merge request" : kindNames[link.kind]

/** "#12", "!12" for a merge request, ":main" for a branch, "@1a2b3c4d" for a commit. A host can keep the number of a
 * merge request below zero, so it is shown without its sign. */
export function short(link: Linked) {
    if (link.ref) return link.kind === "commit" ? "@" + link.ref.slice(0, 8) : ":" + link.ref
    return isMergeRequest(link) ? "!" + Math.abs(link.number) : "#" + link.number
}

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

export function hiddenReason(why: HiddenLink["why"], name: string) {
    const account = "your account at " + name
    if (why === "unlinked") return "Link " + account + " to see more details here."
    if (why === "reconnect") return "Reconnect " + account + " to see more details here."
    if (why === "unverified") return name + " did not answer, so the details are hidden for now."
    return "Your account doesn't have permission to view more details."
}

/** What the server said about the URL, else a sentence for its status. */
export function linkError(problem: unknown) {
    if (!(problem instanceof Refused)) return "Could not save. Check your project access."
    const { status, fields } = problem
    if (fields.url) return fields.url
    if (status === 400)
        return "Enter the URL of an issue, pull request, merge request, branch or commit on a connected code host."
    if (status === 409) return "Reconnect your account in Integrations, then try again."
    if (status === 422) return "There is nothing at this URL that your account can open."
    if (status === 502) return "The code host did not respond. Try again."
    return "Could not save. Check your project access."
}
