import { mayBeCodeSubject } from "../../../../shared/editor/CodePreview"
import { currentWorkspace } from "../../../../shared/lib/batch"

export type Target =
    | { kind: "item"; workspace: string; project: string; item: string }
    | { kind: "wiki"; workspace: string; page: string }
    | { kind: "web"; url: URL; workspace?: string; text: string; unchecked?: boolean }

const projectPath = /^\/projects\/([^/]+)\/?$/
const wikiPath = /^\/wiki\/?$/

// Where people and Pilot write: descriptions, comments, wiki pages, chats and summaries. And the links of an item.
const written = ".kam-prose, .summary, .item-links"

/**
 * What a link points to, if it has a preview. Links of the app itself, such as menus, lists and buttons, have none.
 * Downloads and links with their own preview are left out too.
 */
export function read(link: HTMLAnchorElement): Target | undefined {
    if (
        !link.closest(written) ||
        link.matches(".preview-link, [download]") ||
        link.closest("[contenteditable=true]")
    )
        return
    if ((link.getClientRects()[0]?.height ?? 0) > 48) return
    let url: URL
    try {
        url = new URL(link.href)
    } catch {
        // Not an address: no preview.
        return
    }
    if (url.protocol !== "http:" && url.protocol !== "https:") return
    const text = link.textContent ?? ""
    // Pilot's links open no page for a preview; only an issue or a pull request at a code host shows, with the reader's
    // own access there (ATL-227).
    if (link.matches("[data-unchecked]")) {
        if (url.origin === location.origin || !mayBeCodeSubject(url)) return
        return { kind: "web", url, workspace: currentWorkspace(), text, unchecked: true }
    }
    if (url.origin !== location.origin)
        return { kind: "web", url, workspace: currentWorkspace(), text }
    const project = projectPath.exec(url.pathname)
    const item = url.searchParams.get("item")
    if (project && item)
        return { kind: "item", workspace: currentWorkspace(), project: project[1], item }
    const page = url.searchParams.get("page")
    if (wikiPath.test(url.pathname) && page)
        return { kind: "wiki", workspace: currentWorkspace(), page }
}

const bare = (host: string) => host.toLowerCase().replace(/^www\./, "")

/** What a careful reader would want to notice before opening the link. */
export function warnings(url: URL, text: string) {
    const found: string[] = []
    const named = /^\s*(?:https?:\/\/)?((?:[\w-]+\.)+[a-z]{2,})(?=[/:?#\s]|$)/i.exec(text)
    const address = /^\s*https?:\/\//i.test(text)
    if (named && (address || !/\s/.test(text.trim())) && bare(named[1]) !== bare(url.hostname))
        found.push("The text names " + named[1] + ", but the link goes to " + url.hostname + ".")
    if (/(^|\.)xn--/.test(url.hostname))
        found.push("The address uses special letters that can imitate another site.")
    if (url.username || url.password) found.push("The address contains sign-in details.")
    if (url.protocol === "http:") found.push("The connection to this site is not encrypted.")
    return found
}
