import { useQuery } from "@tanstack/react-query"
import { listItemDiscussionsOptions } from "../../../../shared/api/hooks/discussions"
import { Faces } from "../../../../shared/components/People"
import { useFeature } from "../../../../shared/lib/features"
import { DevelopmentLinks, useDevelopment } from "../../DevelopmentLinks"
import { useItemPanelLinks } from "../../hooks/useItemPanelLinks"
import { useSideFolds } from "../../hooks/useSideFolds"
import { usePanel } from "./context"
import { Discussions } from "./Discussions"
import { ItemFiles, shownFiles } from "./ItemFiles"
import { Properties } from "./Properties"
import { RelatedItems } from "./RelatedItems"
import { FoldAll, SideSection } from "./SideSection"
import { SubItems } from "./SubItems"

/** The side column, with its own scroll: the properties, then the sections that fold. */
export function Side() {
    const { detail, url, canEdit, onSave, projectKey } = usePanel()
    const chat = useQuery({ ...listItemDiscussionsOptions(url), retry: false }).data
    const codeLinks = useFeature("codeLinks", projectKey)
    const code = useDevelopment(url).data?.links.length ?? 0
    const links = useItemPanelLinks()
    const children = links.children.length + links.restrictedChildren.length
    const files = detail ? shownFiles(detail, detail.description).length + detail.links.length : 0
    const sections = [
        { name: "subs", title: "Sub-items", count: children },
        {
            name: "relations",
            title: "Relations",
            count: links.relations.length + links.restrictedBlocks.length,
        },
        ...(codeLinks ? [{ name: "code", title: "Code", count: code }] : []),
        ...(chat?.connected.length
            ? [
                  {
                      name: "slack",
                      title: "Channel and Threads",
                      count: detail?.counts.discussions ?? 0,
                  },
              ]
            : []),
        { name: "files", title: "Files and links", count: files },
        { name: "watchers", title: "Watchers", count: detail?.watchers.length ?? 0 },
    ]
    const folds = useSideFolds(sections)
    if (!detail) return null
    const part = (
        name: string,
        count: string | number = sections.find((one) => one.name === name)!.count,
    ) => ({
        open: folds.isOpen(name),
        toggle: () => folds.toggle(name),
        count,
    })
    return (
        <div className="[--face-ring:0_0_0_2px_var(--k-panel)] [--face:--spacing(5)]">
            <Properties />
            <SideSection
                id="panel-SubItems"
                title="Sub-items"
                {...part("subs", children ? links.completedChildren + " of " + children : 0)}
                extra={
                    <FoldAll
                        expanded={folds.expanded}
                        expand={folds.expandAll}
                        fold={folds.foldAll}
                    />
                }
            >
                <SubItems />
            </SideSection>
            <SideSection id="panel-Relations" title="Relations" {...part("relations")}>
                <RelatedItems />
            </SideSection>
            {codeLinks && (
                <SideSection id="panel-Code" title="Code" {...part("code")}>
                    <div className="px-2">
                        <DevelopmentLinks
                            onChange={onSave}
                            itemURL={url}
                            itemKey={projectKey + "-" + detail.number}
                            canEdit={canEdit}
                        />
                    </div>
                </SideSection>
            )}
            {!!chat?.connected.length && (
                <SideSection id="panel-Discussions" title="Channel and Threads" {...part("slack")}>
                    <div className="px-2">
                        <Discussions />
                    </div>
                </SideSection>
            )}
            <SideSection id="panel-Files" title="Files and links" {...part("files")}>
                <ItemFiles description={detail.description} />
            </SideSection>
            <SideSection id="panel-Watchers" title="Watchers" {...part("watchers")}>
                <p className="flex items-center gap-2 px-2 text-sm text-ink-faint">
                    {detail.watchers.length ? (
                        <>
                            <Faces people={detail.watchers.map((name) => ({ name }))} />
                            <span className="truncate">{detail.watchers.join(", ")}</span>
                        </>
                    ) : (
                        "Nobody is watching this."
                    )}
                </p>
            </SideSection>
        </div>
    )
}
