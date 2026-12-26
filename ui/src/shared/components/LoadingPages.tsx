import { Skeleton } from "@kam/ui"
import { AppMark } from "./AppMark"
import { LoadingRows } from "./Loading"
import { LoadingBoard } from "./LoadingBoard"

export { LoadingBoard }

// The frame of each page, shown while its code or its first data is on the way, in the shape of what comes.

const bar = (width: string, className = "") => (
    <Skeleton className={"h-3.5 " + className} style={{ width }} />
)

/** The page tree beside a page of text. */
export function LoadingWiki() {
    return (
        <div className="flex min-h-0 flex-1" role="status" aria-label="Loading wiki">
            <aside className="hidden shrink-0 content-start gap-3 border-r bg-sidebar p-4 md:grid md:w-72">
                {[70, 55, 62, 48, 66, 40].map((width, i) => (
                    <div key={i} className={"flex items-center gap-2" + (i % 3 ? " pl-5" : "")}>
                        <Skeleton className="size-3.5" />
                        {bar(width + "%")}
                    </div>
                ))}
            </aside>
            <div className="mx-auto grid w-full max-w-3xl content-start gap-4 p-6 sm:p-10">
                {bar("30%", "h-3")}
                <LoadingText label="Loading page" />
            </div>
        </div>
    )
}

/** The list of chats beside a chat. */
export function LoadingPilot() {
    return (
        <div className="flex min-h-0 flex-1" role="status" aria-label="Loading Pilot">
            <aside className="hidden w-64 shrink-0 content-start gap-3 border-r bg-sidebar p-3 md:grid">
                <Skeleton className="h-8" />
                <Skeleton className="mb-2 h-8" />
                <LoadingChats />
            </aside>
            <div className="flex min-w-0 flex-1 flex-col">
                <div className="flex h-13 items-center border-b px-5">{bar("10rem")}</div>
                <LoadingMessages />
                <div className="mx-auto mt-auto w-full max-w-195 p-5">
                    <Skeleton className="h-24 rounded-xl" />
                </div>
            </div>
        </div>
    )
}

/** Rows of chat titles in the side list. */
export function LoadingChats() {
    return (
        <div className="grid gap-3.5 px-2 py-1" role="status" aria-label="Loading chats">
            {[80, 64, 72, 50, 68, 58].map((width) => (
                <div key={width}>{bar(width + "%")}</div>
            ))}
        </div>
    )
}

/** A question on the right and an answer of a few lines under it. */
export function LoadingMessages() {
    return (
        <div
            className="mx-auto grid w-full max-w-195 gap-6 p-5"
            role="status"
            aria-label="Loading chat"
        >
            <Skeleton className="ml-auto h-10 w-2/5 rounded-2xl" />
            <div className="grid gap-3">
                {[92, 96, 84, 60].map((width) => (
                    <div key={width}>{bar(width + "%")}</div>
                ))}
            </div>
            <Skeleton className="ml-auto h-10 w-1/3 rounded-2xl" />
            <div className="grid gap-3">
                {[88, 70].map((width) => (
                    <div key={width}>{bar(width + "%")}</div>
                ))}
            </div>
        </div>
    )
}

/** Notifications: who, what happened, and a line of what was said. */
export function LoadingNotices() {
    return (
        <div role="status" aria-label="Loading inbox">
            {bar("5rem", "mb-3 h-3")}
            {[72, 58, 66, 50, 62].map((width) => (
                <div key={width} className="flex items-start gap-3 border-b border-line py-3">
                    <Skeleton className="size-7 shrink-0 rounded-full" />
                    <div className="grid flex-1 gap-2">
                        {bar(width + "%")}
                        {bar(width - 20 + "%", "h-3 opacity-70")}
                    </div>
                    {bar("2.5rem", "h-3")}
                </div>
            ))}
        </div>
    )
}

/** Work items in groups: title over key and status. */
export function LoadingAssigned() {
    return (
        <div role="status" aria-label="Loading assigned items">
            {[3, 2].map((rows, group) => (
                <div key={group} className="mb-6">
                    {bar("6rem", "mb-2 h-3")}
                    {Array.from({ length: rows }, (_, i) => (
                        <div key={i} className="grid gap-2 border-b border-line py-3">
                            {bar([62, 48, 70][i] + "%")}
                            <div className="flex gap-2">
                                {bar("3.5rem", "h-3")}
                                {bar("4.5rem", "h-3")}
                            </div>
                        </div>
                    ))}
                </div>
            ))}
        </div>
    )
}

/** Reminders: name and when, with the switch on the right. */
export function LoadingReminders() {
    return (
        <div className="mt-4 border-t border-line" role="status" aria-label="Loading reminders">
            {[54, 40, 62].map((width) => (
                <div key={width} className="flex items-center gap-3 border-b border-line py-3">
                    <Skeleton className="size-4 shrink-0" />
                    <div className="grid flex-1 gap-2">
                        {bar(width + "%")}
                        {bar("8rem", "h-3 opacity-70")}
                    </div>
                    <Skeleton className="h-5 w-9 rounded-full" />
                </div>
            ))}
        </div>
    )
}

/** Projects: mark, name and a line about it, in one bordered list. */
export function LoadingProjects() {
    return (
        <div
            className="divide-y divide-line rounded-xl border border-line bg-panel"
            role="status"
            aria-label="Loading projects"
        >
            {[38, 50, 30].map((width) => (
                <div key={width} className="flex items-center gap-3 px-5 py-4">
                    <Skeleton className="size-8 shrink-0 rounded-lg" />
                    <div className="grid flex-1 gap-2">
                        {bar(width + "%")}
                        {bar(width + 20 + "%", "h-3 opacity-70")}
                    </div>
                </div>
            ))}
        </div>
    )
}

/** Found pages and items: a title over a line of what matched. */
export function LoadingResults() {
    return (
        <div role="status" aria-label="Searching">
            {bar("6rem", "mb-2")}
            {[52, 64, 44, 58].map((width) => (
                <div key={width} className="grid gap-2 border-b border-line py-3">
                    {bar(width + "%")}
                    {bar(width + 30 + "%", "h-3 opacity-70")}
                </div>
            ))}
        </div>
    )
}

/** The text of a page: a title and paragraphs. */
export function LoadingText({ label }: { label: string }) {
    return (
        <div className="grid gap-4" role="status" aria-label={label}>
            <Skeleton className="mb-4 h-7 w-1/2" />
            {[96, 90, 94, 72, 0, 92, 88, 60].map((width, i) =>
                width ? <div key={i}>{bar(width + "%")}</div> : <div key={i} className="h-2" />,
            )}
        </div>
    )
}

type Page = {
    projectKey?: string
    wiki?: boolean
    pilot?: boolean
    inbox?: boolean
    reminders?: boolean
    mine?: boolean
    // Settings, search and the developer docs, which keep the spinner.
    other?: boolean
}

function LoadingPage({ page }: { page: Page }) {
    if (page.other) return <LoadingRows label="Loading page" className="p-6" />
    if (page.projectKey) return <LoadingBoard />
    if (page.wiki) return <LoadingWiki />
    if (page.pilot) return <LoadingPilot />
    return (
        <div className="mx-auto w-full max-w-275 px-[clamp(16px,4vw,52px)] py-8">
            <Skeleton className="mb-6 h-6 w-36" />
            <List page={page} />
        </div>
    )
}

/** The rows under the heading of Inbox, Reminders, My work or Projects. */
export function List({ page }: { page: Page }) {
    if (page.inbox) return <LoadingNotices />
    if (page.reminders) return <LoadingReminders />
    if (page.mine) return <LoadingAssigned />
    return <LoadingProjects />
}

/** The menu and the frame of the page, while the app itself is starting. */
export function LoadingWorkspace({ page = { other: true } }: { page?: Page }) {
    return (
        <main className="flex h-dvh" role="status" aria-label="Loading workspace">
            <div className="hidden w-56 content-start gap-4 border-r p-4 md:grid">
                <div className="flex items-center gap-2">
                    <AppMark size={28} />
                    <Skeleton className="h-4 w-20" />
                </div>
                <Skeleton className="mb-4 h-8" />
                {[60, 44, 52, 40].map((width) => (
                    <Skeleton key={width} className="h-4" style={{ width: width + "%" }} />
                ))}
            </div>
            <div className="flex grow flex-col">
                <div className="flex h-13 shrink-0 items-center border-b px-6">
                    <Skeleton className="h-4 w-40" />
                </div>
                <LoadingPage page={page} />
            </div>
        </main>
    )
}
