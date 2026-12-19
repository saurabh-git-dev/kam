import type { CodeHostLogin } from "@kam/api"
import { useState } from "react"
import { Button } from "@kam/ui"
import { KeyRound, Link2, Link2Off } from "@kam/ui/icons"
import { unlinkCodeHostAccountOptions } from "../../../../shared/api/hooks/codehosts"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { IconAction, Listed, Section, StatusIcon } from "../../../settings/SettingsParts"
import { useCodeHostAccounts, useCodeHostChange } from "../../hooks/useCodeHosts"
import { codeHostFamily, familyOf } from "../../../../providers/registry"
import { TokenForm } from "./Token"
import { productName } from "../../../../shared/lib/product"

function Linked({ one }: { one: CodeHostLogin }) {
    if (!one.login) return <>Not linked</>
    return (
        <>
            Linked as{" "}
            <a
                href={one.address.replace(/\/$/, "") + "/" + one.login}
                target="_blank"
                rel="noreferrer"
                className="text-accent underline-offset-2 hover:underline"
            >
                {one.login}
            </a>
        </>
    )
}

/** Someone's own accounts at the hosts of a family, or at every host. */
export function Accounts({ admin, family }: { admin: boolean; family?: string }) {
    const list = useCodeHostAccounts()
    const own = list.data?.filter((one) => !family || familyOf(one.kind)?.id === family)
    const [linking, setLinking] = useState<string | null>(null)
    const unlink = useCodeHostChange(unlinkCodeHostAccountOptions())
    if (!own?.length && (admin || !family)) return null
    let title = "Other code hosts"
    if (admin) title = "Your accounts"
    else if (family) title = codeHostFamily(family)!.name
    return (
        <Section
            title={title}
            about={`For seeing issues, merge and pull requests and commits that are linked to work items. ${productName} asks the host with your own account, so you only see what you can open there.`}
        >
            <Listed
                list={list}
                empty={!own?.length && "An admin of this workspace has not connected one yet."}
            >
                {() => (
                    <ul className="divide-y divide-line overflow-hidden rounded-xl border border-line bg-panel">
                        {own?.map((one) => (
                            <li key={one.id} className="grid gap-3 p-3">
                                <div className="flex flex-wrap items-center gap-3">
                                    <StatusIcon
                                        tone={one.login ? "ok" : "off"}
                                        label={one.login ? "Linked" : "Not linked"}
                                    />
                                    <span className="min-w-0 flex-1">
                                        <strong>{one.name}</strong>
                                        <small className="block text-xs text-muted">
                                            <Linked one={one} />
                                        </small>
                                    </span>
                                    {linking !== one.id && (
                                        <Button
                                            variant="outline"
                                            onClick={() => setLinking(one.id)}
                                        >
                                            {one.login ? (
                                                <KeyRound aria-hidden />
                                            ) : (
                                                <Link2 aria-hidden />
                                            )}
                                            {one.login ? "New token" : "Link account"}
                                        </Button>
                                    )}
                                    {one.login && (
                                        <IconAction
                                            variant="outline"
                                            label={"Unlink " + one.name}
                                            disabled={unlink.isPending}
                                            onClick={() => unlink.mutate(one.id)}
                                        >
                                            <Link2Off />
                                        </IconAction>
                                    )}
                                </div>
                                {linking === one.id && (
                                    <TokenForm
                                        rights="personRights"
                                        host={one}
                                        button="Link"
                                        onSaved={() => setLinking(null)}
                                    >
                                        <Button
                                            type="button"
                                            variant="outline"
                                            onClick={() => setLinking(null)}
                                        >
                                            Cancel
                                        </Button>
                                    </TokenForm>
                                )}
                            </li>
                        ))}
                    </ul>
                )}
            </Listed>
            <ErrorText error={unlink.error} />
        </Section>
    )
}
