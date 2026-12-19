import type { ItemReferencesRow } from "@kam/api"
import { itemReferencesOptions, itemsApi } from "../api/hooks/items"
import { keepPreviousData, useQuery } from "@tanstack/react-query"
import { Node, type Editor } from "@tiptap/core"
import { WorkflowIcon } from "@kam/ui/workflow"
import { Lock } from "@kam/ui/icons"
import { AppLink } from "../components/AppLink"
import { batchLoader, currentWorkspace } from "../lib/batch"

// Someone who can't open the item gets only its key and status (ATL-216): no title, and no ID when they asked by key.
export type ItemReference = ItemReferencesRow

// Saved as [#ATL-1](item:id). Titles are not saved, because some readers may not be allowed to see them.
const saved = /^\[#([A-Z][A-Z0-9]*-\d+)\]\(item:([0-9a-f]{8}(?:-[0-9a-f]{4}){3}-[0-9a-f]{12})\)/
export const ItemMention = Node.create({
    name: "itemReference",
    group: "inline",
    inline: true,
    atom: true,
    addAttributes: () => ({
        item: { default: "", parseHTML: (el) => el.getAttribute("data-item") },
        label: {
            default: "",
            parseHTML: (el) => el.getAttribute("data-label") ?? el.textContent?.replace(/^#/, ""),
        },
    }),
    // A shown reference is a link with its title; copied from a page, it becomes a reference again.
    parseHTML: () => [{ tag: "span[data-item]" }, { tag: "a[data-item]", priority: 60 }],
    renderHTML: ({ node }) => [
        "span",
        { "data-item": node.attrs.item, class: "mention" },
        "#" + node.attrs.label,
    ],
    renderText: ({ node }) => "#" + node.attrs.label,
    markdownTokenizer: {
        name: "itemReference",
        level: "inline",
        start: (src) => src.indexOf("[#"),
        tokenize: (src) => {
            const match = saved.exec(src)
            return match
                ? { type: "itemReference", raw: match[0], label: match[1], item: match[2] }
                : undefined
        },
    },
    parseMarkdown: (token) => ({
        type: "itemReference",
        attrs: { item: token.item, label: token.label },
    }),
    renderMarkdown: (node) => "[#" + node.attrs?.label + "](item:" + node.attrs?.item + ")",
})

// By id it is still asked for itself: the API description has no id parameter for this list yet.
const byIds = async (ids: URLSearchParams) =>
    (await itemsApi.itemReferences({ id: ids.getAll("id") })).items
const byKeys = async (keys: string[]) => (await itemsApi.itemReferences({ key: keys })).items

const load = batchLoader(byIds)
const loadKey = batchLoader(async (keys) => {
    const rows = await byKeys(keys.getAll("id"))
    return rows.map((row) => ({ ...row, id: row.projectKey + "-" + row.number }))
})

/** The work items with these keys that this person can open. */
export const itemsWithKeys = async (keys: string[]) =>
    (await byKeys(keys)).filter((item) => !item.restricted)

/** The key of work this person can't open, with only its status and a lock. It is no link, and doesn't look like one. */
function Restricted({ label, item }: { label: string; item: ItemReference }) {
    const about = "Status: " + item.state + ". You can’t open this item."
    return (
        <span
            className="mention item-reference cursor-default text-muted-foreground!"
            title={about}
            aria-label={label + ", " + item.state + ". You can’t open this item."}
        >
            <WorkflowIcon icon={item.icon} color={item.color} /> {label}{" "}
            <Lock size={11} className="inline" aria-hidden />
        </span>
    )
}

/** A key such as ATL-1 in plain text. It only becomes a link for someone who can open the item. */
export function ItemKeyLink({ label, full }: { label: string; full?: boolean }) {
    const { data } = useQuery({
        queryKey: ["item-key", currentWorkspace(), label],
        queryFn: () => loadKey(label),
        staleTime: 30_000,
        retry: false,
    })
    if (!data) return label
    if (data.restricted) return <Restricted label={label} item={data} />
    return (
        <AppLink
            className="mention item-reference"
            href={"/projects/" + data.projectKey + "?item=" + label}
        >
            <WorkflowIcon icon={data.icon} color={data.color} /> {label}{" "}
            {full && <span>{data.title}</span>}
        </AppLink>
    )
}

export function ItemReferenceLink({ id, label }: { id: string; label: string }) {
    const { data } = useQuery({
        queryKey: ["item-reference", currentWorkspace(), id],
        queryFn: () => load(id),
        staleTime: 30_000,
        retry: false,
    })
    if (!data)
        return (
            <span
                className="mention"
                data-item={id}
                data-label={label}
                title={
                    data === null ? "You can’t open this work item, or it was deleted." : undefined
                }
            >
                #{label}
            </span>
        )
    if (data.restricted) return <Restricted label={label} item={data} />
    return (
        <AppLink
            className="mention item-reference"
            data-item={id}
            data-label={label}
            href={"/projects/" + data.projectKey + "?item=" + label}
        >
            <WorkflowIcon icon={data.icon} color={data.color} /> {label} <span>{data.title}</span>
        </AppLink>
    )
}

// What was typed after a # that starts a word. A space right after the # makes a heading instead.
export function referenceQuery(editor: Editor) {
    const { $from, empty } = editor.state.selection
    if (!empty || $from.parent.type.spec.code || editor.isActive("code")) return
    const before = $from.parent.textBetween(0, $from.parentOffset, undefined, "￼")
    return /(?:^|[\s(￼])#((?:[^\s#￼]+ ){0,2}[^\s#￼]*)$/.exec(before)?.[1]
}
export function useFoundItems(query: string | undefined) {
    const asked = query?.trim().toLowerCase() ?? ""
    const { data, isPlaceholderData } = useQuery({
        ...itemReferencesOptions(currentWorkspace(), asked),
        enabled: query !== undefined,
        staleTime: 10_000,
        retry: false,
        placeholderData: keepPreviousData,
    })
    if (query === undefined || !data) return []
    // Until the new answer arrives, keep only what still matches, so Enter never picks something else.
    return isPlaceholderData
        ? data.filter(
              (item) =>
                  [item.projectKey + "-" + item.number, String(item.number)].some((name) =>
                      name.toLowerCase().startsWith(asked),
                  ) || item.title.toLowerCase().includes(asked),
          )
        : data
}
export function insertReference(editor: Editor, item: ItemReference) {
    const to = editor.state.selection.from
    editor
        .chain()
        .focus()
        .insertContentAt({ from: to - (referenceQuery(editor)?.length ?? -1) - 1, to }, [
            {
                type: "itemReference",
                attrs: { item: item.id, label: item.projectKey + "-" + item.number },
            },
            { type: "text", text: " " },
        ])
        .run()
}
