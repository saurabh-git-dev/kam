import type { CodeHostView } from "@kam/api"
import { Button, Input, cn } from "@kam/ui"
import { Plus } from "@kam/ui/icons"
import { useState, type FormEvent } from "react"
import { codehostsApi } from "../../../../shared/api/hooks/codehosts"
import { itemAt } from "../../../../shared/api/hooks/items"
import { useAction } from "../../../../shared/api/useAction"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { Refused } from "../../../../shared/lib/request"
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
                    throw new Error(linkError(problem instanceof Refused ? problem.status : 0))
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
    const example = kind?.example ?? "https://git.example.com/owner/repo/pulls/1"
    return (
        <section aria-label={"Development on " + name} className={hostSection}>
            <header className="flex items-center gap-2.5">
                <HostMark kind={host.kind} />
                <h3 className="text-sm font-semibold">{name}</h3>
                {status === "ready" && (
                    <>
                        <span className="text-xs text-muted">{links.length}</span>
                        {canEdit && (
                            <Button
                                variant="outline"
                                size="sm"
                                className="ml-auto"
                                aria-label={"Link issue or " + request}
                                aria-expanded={adding}
                                onClick={() => setAdding(!adding)}
                            >
                                <Plus size={14} />
                                {adding ? "Cancel" : "Link"}
                            </Button>
                        )}
                    </>
                )}
            </header>
            {status === "unavailable" && (
                <p className="text-sm text-muted">{name} is unavailable for this project.</p>
            )}
            {signedOut && hiddenList}
            {signedOut && !hidden.length && (
                <p className="my-2 text-sm text-muted">
                    <a className="underline" href={accountPath}>
                        {status === "unlinked" ? "Connect" : "Reconnect"} your account at {name}
                    </a>{" "}
                    to see linked issues and {request}s.
                </p>
            )}
            {status === "ready" && (
                <>
                    {unverified && (
                        <p role="status" className="my-2 text-sm text-muted">
                            {name} did not confirm your access to every repository, so some links
                            may be missing.
                        </p>
                    )}
                    {links.length === 0 && !hidden.length && !unverified && (
                        <p className="my-2 text-sm text-muted">
                            Mention {itemKey} in a {request} or issue{" "}
                            {kind?.mentions ?? "title, description, branch name or commit message"}{" "}
                            to link it here.
                        </p>
                    )}
                    {canEdit && adding && (
                        <form className="flex items-end gap-2" onSubmit={submit}>
                            <label className="min-w-0 grow text-xs text-muted">
                                Issue or {request} URL
                                <Input
                                    autoFocus
                                    name="url"
                                    type="url"
                                    required
                                    maxLength={2048}
                                    placeholder={example}
                                />
                            </label>
                            <Button variant="outline" type="submit" disabled={write.isPending}>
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
