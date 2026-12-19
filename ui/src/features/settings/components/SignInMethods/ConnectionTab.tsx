import type { SignInProvider } from "@kam/api"
import type { ReactNode } from "react"
import { CopyText } from "../../../../shared/components/linked"
import type { ProviderForm } from "../../hooks/useEditProvider"
import { Advanced, Steps } from "../Kit/Layout"
import { SwitchRow } from "../Kit/Inputs"
import { signIn } from "../../../../providers/registry"
import { Group } from "./providerKinds"

/** An address to give the provider, with a button that copies it. */
function Address({ name, value }: { name: string; value?: string }) {
    return (
        <>
            <dt className="text-muted">{name}</dt>
            <dd className="m-0 flex min-w-0 items-center gap-1">
                {value ? (
                    <>
                        <code className="truncate">{value}</code>
                        <CopyText label={"Copy " + name.toLowerCase()} text={() => value} />
                    </>
                ) : (
                    <span className="text-muted">Shown once you save</span>
                )}
            </dd>
        </>
    )
}

const Labelled = ({ children }: { children: ReactNode }) => (
    <div className="grid gap-3 sm:grid-cols-2 sm:items-start">{children}</div>
)

/** Where the provider is and how kam signs in there, as the steps to set it up. */
export function ConnectionTab({
    provider,
    redirectUrl,
    form,
}: {
    provider: SignInProvider
    redirectUrl: string
    form: ProviderForm
}) {
    const kind = signIn(provider.kind)!
    const { open } = form
    return (
        <Group tab="connection" shown={form.tab}>
            <Steps
                label="Connect the provider"
                className=""
                steps={[
                    { title: "Create an app at the provider", about: kind.setUp },
                    {
                        title: "Give it these addresses",
                        about: (
                            <dl className="m-0 mt-1 grid grid-cols-[auto_minmax(0,1fr)] gap-x-3 gap-y-1 rounded-md border p-3 text-sm text-foreground">
                                <Address name={kind.returnName} value={redirectUrl} />
                                {open && (
                                    <>
                                        <Address
                                            name="Post-logout redirect URI"
                                            value={location.origin + "/login"}
                                        />
                                        <Address
                                            name="Back-channel logout URL"
                                            value={provider.backChannelUrl}
                                        />
                                    </>
                                )}
                            </dl>
                        ),
                    },
                    { title: "Copy its client ID and secret here" },
                ]}
            />
            <Labelled>
                <label>
                    Name
                    <input
                        name="name"
                        maxLength={60}
                        defaultValue={provider.name}
                        placeholder="Keycloak"
                        required
                    />
                </label>
                {open ? (
                    <label>
                        Issuer address
                        <input
                            name="issuer"
                            type="url"
                            defaultValue={provider.issuer}
                            placeholder="https://…"
                            required
                        />
                    </label>
                ) : (
                    <label>
                        {kind.from}
                        <input
                            name="onlyFrom"
                            value={form.from}
                            onChange={(event) => form.setFrom(event.target.value)}
                            placeholder={kind.fromHint}
                            spellCheck={false}
                            autoCapitalize="none"
                        />
                        <small className="block">{kind.fromAbout}</small>
                    </label>
                )}
                <label>
                    Client ID
                    <input
                        name="clientId"
                        defaultValue={provider.clientId}
                        autoComplete="off"
                        required
                    />
                </label>
                <label>
                    Client secret
                    <input
                        name="secret"
                        type="password"
                        autoComplete="new-password"
                        placeholder={provider.hasSecret ? "Saved. Leave empty to keep it" : ""}
                    />
                </label>
            </Labelled>
            {open && (
                <Advanced title="Scopes and roles claim" keepMounted>
                    <Labelled>
                        <label>
                            Scopes
                            <input name="scopes" defaultValue={provider.scopes} />
                        </label>
                        <label>
                            Where the roles are
                            <input
                                name="rolesPath"
                                defaultValue={provider.rolesPath}
                                placeholder="realm_access.roles"
                                spellCheck={false}
                            />
                        </label>
                    </Labelled>
                </Advanced>
            )}
            <SwitchRow
                name="On"
                about="Shows the button on the sign-in page."
                checked={form.switches.enabled}
                onChange={(enabled) => form.turn({ enabled })}
            />
        </Group>
    )
}
