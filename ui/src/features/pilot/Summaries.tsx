import { useEffect, useRef, useState } from "react"
import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { Button, DropdownMenuTrigger, Tooltip, TooltipContent, TooltipTrigger } from "@kam/ui"
import { Sparkles } from "@kam/ui/icons"
import type { Item } from "../items/boardDisplay"
import { pilotKeys } from "../../shared/api/hooks/pilot"
import {
    itemSummaryOptions,
    projectSummaryOptions,
    refreshItemSummaryOptions,
    refreshProjectSummaryOptions,
} from "../../shared/api/hooks/pilotSummaries"
import { ItemNoteView, ProjectFacts, ProjectNoteView, type Work } from "./SummaryParts"
import { closing, PilotMenu, SummaryPopup } from "./SummaryPopup"
import { usePilotStatus } from "./usePilotStatus"

export { ProjectPilotAccess } from "./ProjectPilotAccess"

function useAllowed(workspace: string, projectKey: string) {
    const { data } = usePilotStatus(workspace)
    return !!data?.enabled && data.projects.some((p) => p.key === projectKey && p.mode !== "off")
}

// Nothing is loaded or written until someone asks. The saved summary appears at once, and is replaced if the item changed.
export function ItemSummary({
    workspace,
    projectKey,
    id,
    version,
    work,
}: {
    workspace: string
    projectKey: string
    id: string
    version: string
    work: Work
}) {
    const allowed = useAllowed(workspace, projectKey)
    const client = useQueryClient()
    const [open, setOpen] = useState(false)
    const asked = useRef(false)
    const queryKey = pilotKeys.itemSummary(workspace, projectKey, id)
    const summaryOptions = itemSummaryOptions(workspace, projectKey, id, version)
    const saved = useQuery({
        ...summaryOptions,
        enabled: open,
        retry: false,
        staleTime: 0,
        placeholderData: keepPreviousData,
    })
    const write = useMutation({
        ...refreshItemSummaryOptions(projectKey, id),
        onSuccess: (summary) => client.setQueryData(summaryOptions.queryKey, summary),
        onSettled: () => client.invalidateQueries({ queryKey }),
    })
    const summary = saved.data
    useEffect(() => {
        if (!open || !asked.current || saved.isFetching || !summary) return
        asked.current = false
        if (!summary.note || summary.changed) write.mutate(false)
    }, [open, saved.isFetching, summary, write])
    if (!allowed) return null
    const item = work.items.find((row) => row.id === id)
    let busy: string | false = false
    if (write.isPending && write.variables) busy = "Writing it again…"
    else if (write.isPending && summary?.note) busy = "This item changed. Updating the summary…"
    else if (write.isPending) busy = "Reading this item…"
    else if (saved.isPending) busy = "Loading…"
    return (
        <>
            <PilotMenu
                what="item"
                item
                about={"item=" + projectKey + "-" + item?.number}
                summarize={() => {
                    asked.current = true
                    write.reset()
                    setOpen(true)
                }}
            >
                <DropdownMenuTrigger
                    render={
                        <Button size="icon-sm" variant="ghost" title="Pilot" aria-label="Pilot" />
                    }
                >
                    <Sparkles className="text-primary-text" />
                </DropdownMenuTrigger>
            </PilotMenu>
            <SummaryPopup
                title="Summary"
                subject={item && projectKey + "-" + item.number + " · " + item.title}
                open={open}
                setOpen={setOpen}
                busy={busy}
                again={() => write.mutate(true)}
                error={write.error ?? saved.error}
                retry={() => write.mutate(write.variables ?? false)}
                written={summary?.note ? summary.createdAt : undefined}
                chat={summary?.session}
            >
                {summary?.note && (
                    <ItemNoteView note={summary.note} work={closing(work, () => setOpen(false))} />
                )}
                {summary?.changed && !write.isPending && (
                    <p className="mt-4 text-ink-faint">
                        This item changed since.{" "}
                        <button
                            type="button"
                            className="underline"
                            onClick={() => write.mutate(false)}
                        >
                            Update
                        </button>
                    </p>
                )}
            </SummaryPopup>
        </>
    )
}

export function ProjectSummary({
    workspace,
    work,
    blocked,
}: {
    workspace: string
    work: Work
    blocked: (item: Item) => boolean
}) {
    const { projectKey } = work
    const allowed = useAllowed(workspace, projectKey)
    const client = useQueryClient()
    const [open, setOpen] = useState(false)
    const asked = useRef(false)
    const summaryOptions = projectSummaryOptions(workspace, projectKey)
    const saved = useQuery({ ...summaryOptions, enabled: open, retry: false, staleTime: 0 })
    const write = useMutation({
        ...refreshProjectSummaryOptions(projectKey),
        onSuccess: (summary) => client.setQueryData(summaryOptions.queryKey, summary),
    })
    const summary = saved.data
    useEffect(() => {
        if (!open || !asked.current || saved.isFetching || !summary) return
        asked.current = false
        if (!summary.note || summary.changed) write.mutate(false)
    }, [open, saved.isFetching, summary, write])
    if (!allowed) return null
    let busy: string | false = false
    if (write.isPending && write.variables) busy = "Writing it again…"
    else if (write.isPending && summary?.note) busy = "This project changed. Updating the summary…"
    else if (write.isPending) busy = "Reading this project…"
    else if (saved.isPending) busy = "Loading…"
    return (
        <>
            <PilotMenu
                what="project"
                about={"project=" + encodeURIComponent(projectKey)}
                summarize={() => {
                    asked.current = true
                    write.reset()
                    setOpen(true)
                }}
            >
                <Tooltip delay={250}>
                    <TooltipTrigger
                        render={
                            <DropdownMenuTrigger
                                render={
                                    <Button size="icon-sm" variant="outline" aria-label="Pilot" />
                                }
                            />
                        }
                    >
                        <Sparkles />
                    </TooltipTrigger>
                    <TooltipContent>Pilot</TooltipContent>
                </Tooltip>
            </PilotMenu>
            <SummaryPopup
                title="Project summary"
                open={open}
                setOpen={setOpen}
                busy={busy}
                again={() => write.mutate(true)}
                error={write.error ?? saved.error}
                retry={() => write.mutate(write.variables ?? false)}
                before={<ProjectFacts work={work} blocked={blocked} />}
                written={(summary?.note && summary.createdAt) || undefined}
                chat={summary?.session}
            >
                {summary?.note && (
                    <ProjectNoteView
                        note={summary.note}
                        work={closing(work, () => setOpen(false))}
                    />
                )}
            </SummaryPopup>
        </>
    )
}
