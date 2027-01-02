import type { CodeHostView } from "@kam/api"
import { Button, cn } from "@kam/ui"
import { Plus } from "@kam/ui/icons"
import { useState } from "react"
import { codehostsApi } from "../../../../shared/api/hooks/codehosts"
import { itemAt } from "../../../../shared/api/hooks/items"
import { useAction } from "../../../../shared/api/useAction"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { codeHost } from "../../../../providers/registry"
import { HiddenLinks, linkList } from "./HiddenLinks"
import { LinkCode } from "./LinkCode"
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

export const hostSection = cn("grid grid-cols-[minmax(0,1fr)] gap-2.5 not-last:mb-5.5")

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
    const linkURL = (url: string) =>
        write.mutate(
            () => codehostsApi.linkItemDevelopment({ ...itemAt(itemURL), body: { url } }),
            { onSuccess: () => setAdding(false) },
        )
    const { status, unverified, name, links, hidden } = host
    const kind = codeHost(host.kind)
    const request = kind?.mergeRequests ? "merge request" : "pull request"
    const accountPath = settingsPath + "#" + host.kind + "-account"
    const signedOut = status === "unlinked" || status === "reconnect"
    const hiddenList = (
        <HiddenLinks hidden={hidden} kind={host.kind} name={name} accountPath={accountPath} />
    )
    return (
        <section aria-label={"Development on " + name} className={hostSection}>
            <header className="flex items-center gap-2.5">
                <HostMark kind={host.kind} />
                <h3 className="text-sm font-semibold">{name}</h3>
                {status === "ready" && (
                    <>
                        <span className="text-xs text-ink-faint">{links.length}</span>
                        {canEdit && (
                            <Button
                                variant="outline"
                                size="sm"
                                className="ml-auto"
                                aria-label={"Link issue, " + request + ", branch or commit"}
                                onClick={() => setAdding(true)}
                            >
                                <Plus size={14} />
                                Link
                            </Button>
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
                    {canEdit && (
                        <LinkCode
                            open={adding}
                            close={() => setAdding(false)}
                            host={host}
                            itemKey={itemKey}
                            busy={write.isPending}
                            error={write.error}
                            link={linkURL}
                        />
                    )}
                    {!adding && <ErrorText error={write.error} />}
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
