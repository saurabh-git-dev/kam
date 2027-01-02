import type { CodeHostView } from "@kam/api"
import { Button, Input, Tooltip, TooltipContent, TooltipTrigger, cn } from "@kam/ui"
import { Plus } from "@kam/ui/icons"
import { useState, type FormEvent } from "react"
import { codehostsApi } from "../../../../shared/api/hooks/codehosts"
import { itemAt } from "../../../../shared/api/hooks/items"
import { useAction } from "../../../../shared/api/useAction"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { codeHost } from "../../../../providers/registry"
import { HiddenLinks, linkList } from "./HiddenLinks"
import { LinkRow } from "./LinkRow"
import { HostMark } from "./Marks"
import { developmentKey } from "./useDevelopment"
import { linkError } from "./words"

export type LinksProps = {
    itemURL: string
    onChange: () => void
    itemKey: string
    canEdit: boolean
}

export const hostSection = cn("mb-5.5 grid grid-cols-[minmax(0,1fr)] gap-2.5")

/** What one code host has on an item. */
export function HostLinks({
    onChange,
    itemURL,
    itemKey,
    canEdit,
    host,
    settingsPath,
}: LinksProps & { host: CodeHostView; settingsPath: string }) {
    const [adding, setAdding] = useState(false)
    const write = useAction(
        {
            mutationFn: (run: () => Promise<unknown>) =>
                run().catch((problem: unknown) => {
                    throw new Error(linkError(problem))
                }),
        },
        [developmentKey(itemURL)],
        onChange,
    )
    function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault()
        const url = String(new FormData(event.currentTarget).get("url"))
        write.mutate(
            () => codehostsApi.linkItemDevelopment({ ...itemAt(itemURL), body: { url } }),
            { onSuccess: () => setAdding(false) },
        )
    }
    const { status, unverified, name, links, hidden } = host
    const kind = codeHost(host.kind)
    const request = kind?.mergeRequests ? "merge request" : "pull request"
    const accountPath = settingsPath + "#" + host.kind + "-account"
    const signedOut = status === "unlinked" || status === "reconnect"
    const hiddenList = (
        <HiddenLinks hidden={hidden} kind={host.kind} name={name} accountPath={accountPath} />
    )
    const linkWords = "Issue, " + request + ", branch or commit URL"
    return (
        <section aria-label={"Development on " + name} className={hostSection}>
            <header className="flex items-center gap-2.5">
                <HostMark kind={host.kind} />
                <h3 className="text-sm font-semibold">{name}</h3>
                {status === "ready" && (
                    <>
                        <span className="text-xs text-ink-faint">{links.length}</span>
                        {canEdit && adding && (
                            <Button
                                variant="ghost"
                                size="sm"
                                className="ml-auto"
                                aria-expanded
                                onClick={() => setAdding(false)}
                            >
                                Cancel
                            </Button>
                        )}
                        {canEdit && !adding && (
                            <Tooltip delay={400}>
                                <TooltipTrigger
                                    render={
                                        <Button
                                            variant="outline"
                                            size="sm"
                                            className="ml-auto"
                                            aria-label={
                                                "Link issue, " + request + ", branch or commit"
                                            }
                                            aria-expanded={false}
                                            onClick={() => setAdding(true)}
                                        />
                                    }
                                >
                                    <Plus size={14} />
                                    Link
                                </TooltipTrigger>
                                <TooltipContent className="max-w-64">
                                    Or mention {itemKey} in a {request} or issue{" "}
                                    {kind?.mentions ??
                                        "title, description, branch name or commit message"}{" "}
                                    to link it here.
                                </TooltipContent>
                            </Tooltip>
                        )}
                    </>
                )}
            </header>
            {status === "unavailable" && (
                <p className="text-sm text-ink-faint">{name} is unavailable for this project.</p>
            )}
            {signedOut && hiddenList}
            {signedOut && !hidden.length && (
                <p className="my-2 text-sm text-ink-faint">
                    <a className="underline" href={accountPath}>
                        {status === "unlinked" ? "Connect" : "Reconnect"} your account at {name}
                    </a>{" "}
                    to see linked issues and {request}s.
                </p>
            )}
            {status === "ready" && (
                <>
                    {unverified && (
                        <p role="status" className="my-2 text-sm text-ink-faint">
                            {name} did not confirm your access to every repository, so some links
                            may be missing.
                        </p>
                    )}
                    {canEdit && adding && (
                        <form className="flex items-center gap-2" onSubmit={submit}>
                            <Input
                                autoFocus
                                name="url"
                                type="url"
                                required
                                maxLength={2048}
                                aria-label={linkWords}
                                placeholder={"Paste a " + name + " URL"}
                                className="h-ctl-sm flex-1"
                                onKeyDown={(event) => {
                                    if (event.key !== "Escape") return
                                    // Esc closes the form, not the item around it.
                                    event.stopPropagation()
                                    setAdding(false)
                                }}
                            />
                            <Button
                                variant="outline"
                                size="sm"
                                type="submit"
                                disabled={write.isPending}
                            >
                                {write.isPending ? "Saving…" : "Save"}
                            </Button>
                        </form>
                    )}
                    <ErrorText error={write.error} />
                    {links.length > 0 && (
                        <ul className={linkList}>
                            {links.map((link) => (
                                <LinkRow
                                    key={link.url}
                                    link={link}
                                    busy={write.isPending}
                                    onUnlink={
                                        canEdit
                                            ? () =>
                                                  write.mutate(() =>
                                                      codehostsApi.unlinkItemDevelopment({
                                                          ...itemAt(itemURL),
                                                          body: {
                                                              host: link.host,
                                                              repositoryId: link.repositoryId,
                                                              number: link.number,
                                                              kind: link.kind,
                                                              ref: link.ref,
                                                          },
                                                      }),
                                                  )
                                            : undefined
                                    }
                                />
                            ))}
                        </ul>
                    )}
                    {hiddenList}
                </>
            )}
        </section>
    )
}
