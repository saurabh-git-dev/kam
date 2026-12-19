// What links to code hosts show in descriptions, comments and wiki pages (ATL-227): lines of a file inline, and a card
// for an issue or a pull request. kam reads them with the person's own account at the host, only when the link is
// shown or pointed at, and calls no AI. When the person may not see them, the link stays a plain link.
import { useEffect, useRef, useState } from "react"
import { useQuery } from "@tanstack/react-query"
import { CircleAlert, CircleDot, GitMerge, GitPullRequest } from "@kam/ui/icons"
import type { CodePreviewAnswer } from "@kam/api"
import { previewCodeOptions } from "../api/hooks/codehosts"
import { currentWorkspace } from "../lib/batch"
import { codeHost } from "../../providers/registry"

// The shapes of a file at a commit with a line mark: GitHub's /blob/, GitLab's /-/blob/, Gitea's and Forgejo's
// /src/commit/. The server reads the address again and decides; this only keeps other links from asking.
const linesPath = /\/(?:-\/)?blob\/[0-9a-f]{7,64}\/.+|\/src\/commit\/[0-9a-f]{7,64}\/.+/
const subjectPath = /\/(?:-\/)?(?:issues|pull|pulls|merge_requests)\/[1-9]\d{0,8}(?:\/|$)/

function parsed(href: string) {
    const url = URL.parse(href)
    return url && (url.protocol === "https:" || url.protocol === "http:") && !url.username
        ? url
        : null
}

/** Whether a link may point to lines of a file at a commit. */
export function mayBeCodeLines(href: string) {
    const url = parsed(href)
    return !!url && linesPath.test(url.pathname) && /^#L\d/.test(url.hash)
}

/** Whether a link may point to an issue, a pull request or a merge request. */
export function mayBeCodeSubject(url: URL) {
    return subjectPath.test(url.pathname) && !url.username
}

function HostMark({ answer }: { answer: CodePreviewAnswer }) {
    const Mark = codeHost(answer.hostKind)?.Mark
    return Mark ? <Mark size={14} /> : null
}

/** The colours, loaded with the first lines shown, so that highlight.js stays out of the first screen. */
function useHighlight() {
    return useQuery({
        queryKey: ["highlight"],
        queryFn: () => import("./highlight"),
        staleTime: Infinity,
    }).data
}

/** The lines of a file, coloured by its extension when the colours know it. */
function Coloured({ text, path }: { text: string; path: string }) {
    const highlight = useHighlight()
    if (!highlight) return text
    const extension = /\.([A-Za-z0-9+#-]+)$/.exec(path)?.[1]?.toLowerCase()
    const language = extension && highlight.lowlight.registered(extension) ? extension : undefined
    return highlight.highlighted(text, language)
}

/** Whether the element has come near the screen once. */
function useSeen<T extends Element>() {
    const ref = useRef<T>(null)
    const [seen, setSeen] = useState(false)
    useEffect(() => {
        const el = ref.current
        if (!el || seen) return
        const watch = new IntersectionObserver(
            (entries) => entries.some((one) => one.isIntersecting) && setSeen(true),
            {
                rootMargin: "200px",
            },
        )
        watch.observe(el)
        return () => watch.disconnect()
    }, [seen])
    return [ref, seen] as const
}

/** The lines a link points to, below the paragraph that has the link. Nothing when they can't be shown. */
export function CodeLinesPreview({ href }: { href: string }) {
    const [ref, seen] = useSeen<HTMLDivElement>()
    const preview = useQuery({ ...previewCodeOptions(currentWorkspace(), href), enabled: seen })
    const answer = preview.data
    const lines = answer?.shown ? answer.lines : undefined
    if (!lines) return <div ref={ref} data-slot="code-lines-anchor" className="h-0" />
    const numbers = Array.from({ length: lines.last - lines.first + 1 }, (_, i) => lines.first + i)
    return (
        <figure ref={ref} className="code-block code-lines" aria-label={"Lines of " + lines.path}>
            <figcaption>
                <HostMark answer={answer!} />
                <span className="flex min-w-0 flex-1 gap-1.5 [&_a]:truncate">
                    <span>{answer!.repository}</span>
                    <a href={href} target="_blank" rel="noopener noreferrer nofollow">
                        {lines.path}
                    </a>
                </span>
                <span>
                    {lines.first === lines.last
                        ? "Line " + lines.first
                        : "Lines " + lines.first + "–" + lines.last}{" "}
                    · <code>{lines.commit.slice(0, 7)}</code>
                </span>
            </figcaption>
            <pre>
                <span
                    className="shrink-0 text-right whitespace-pre text-muted-foreground select-none"
                    aria-hidden
                >
                    {numbers.join("\n")}
                </span>
                <code>
                    <Coloured text={lines.text} path={lines.path} />
                </code>
            </pre>
            {lines.more > 0 && (
                <p className="m-0 border-t border-line px-3 py-1 text-[11px] text-muted-foreground">
                    {lines.more} more {lines.more === 1 ? "line" : "lines"} at the link.
                </p>
            )}
        </figure>
    )
}

const stateNames = { open: "Open", draft: "Draft", closed: "Closed", merged: "Merged" }

/**
 * The card of an issue or a pull request, for the link preview. Undefined while it loads or when the person may not
 * see it, so that the preview can show the page as for any other link.
 */
export function useCodeSubject(url: URL) {
    const preview = useQuery(previewCodeOptions(currentWorkspace(), url.href))
    const answer = preview.data
    return {
        loading: preview.isPending,
        answer: answer?.shown && answer.subject ? answer : undefined,
    }
}

export function CodeSubjectCard({ answer }: { answer: CodePreviewAnswer }) {
    const subject = answer.subject!
    const pull = answer.kind === "pull_request"
    const Icon = !pull
        ? subject.state === "closed"
            ? CircleAlert
            : CircleDot
        : subject.state === "merged"
          ? GitMerge
          : GitPullRequest
    return (
        <>
            <div className="flex items-center gap-1.5 text-muted-foreground [&>b]:font-medium [&>b]:text-foreground">
                <HostMark answer={answer} /> <b>{answer.repository}</b>
                <span>
                    {pull
                        ? codeHost(answer.hostKind)?.mergeRequests
                            ? "Merge request"
                            : "Pull request"
                        : "Issue"}{" "}
                    #{subject.number}
                </span>
            </div>
            <strong>{subject.title}</strong>
            <p
                className={
                    "flex items-center gap-1 text-muted-foreground " +
                    (subject.state === "merged"
                        ? "[&_svg]:text-[#8250df]"
                        : subject.state === "closed"
                          ? "[&_svg]:text-destructive"
                          : subject.state === "open"
                            ? "[&_svg]:text-(--success,#1a7f37)"
                            : "")
                }
            >
                <Icon size={14} /> {stateNames[subject.state]}
                {subject.author && <span> · opened by {subject.author}</span>}
            </p>
        </>
    )
}
