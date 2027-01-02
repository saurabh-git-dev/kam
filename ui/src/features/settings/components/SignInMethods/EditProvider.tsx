import type { SignInProvider } from "@kam/api"
import {
    Button,
    DialogBody,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogSections,
    DialogTitle,
    DangerZone,
    Stepper,
} from "@kam/ui"
import { confirm } from "../../../../shared/lib/confirm"
import { useEditProvider } from "../../hooks/useEditProvider"
import { LastError } from "../../LastError"
import { AccessTab, SessionsTab } from "./AccessTab"
import { ConnectionTab } from "./ConnectionTab"
import { signIn } from "../../../../providers/registry"
import { RolesTab } from "./RolesTab"
import { productName } from "../../../../shared/lib/product"

export function EditProvider({
    provider,
    redirectUrl,
    onClose,
}: {
    provider: SignInProvider
    redirectUrl: string
    onClose: () => void
}) {
    const form = useEditProvider(provider)
    const kind = signIn(provider.kind)!
    const { id, steps, at, change } = form
    const last = at === steps.length - 1
    const remove = () =>
        confirm(
            {
                title: "Remove this provider?",
                about: "People who only sign in through it can’t get in until they have a password.",
                action: "Remove",
                danger: true,
            },
            () => form.removeProvider(onClose),
        )
    const parts = (
        <>
            <ConnectionTab provider={provider} redirectUrl={redirectUrl} form={form} />
            <AccessTab provider={provider} form={form} />
            <RolesTab provider={provider} form={form} />
            {form.open && <SessionsTab form={form} />}
            {change.error && (
                <p role="alert">{(form.savedBut ? "Saved, but: " : "") + change.error.message}</p>
            )}
            {form.said && (
                <p role="status" className="text-sm text-ink-faint">
                    {form.said}
                </p>
            )}
        </>
    )
    return (
        <form ref={form.form} noValidate onSubmit={form.submit} className="contents">
            <DialogHeader>
                <DialogTitle>
                    {id ? form.name : form.open ? "Add a provider" : "Sign in with " + kind.name}
                </DialogTitle>
                <DialogDescription>
                    {id
                        ? `Changes to every part are saved together, and ${productName} tests them.`
                        : `Fill in each step, then ${productName} creates the provider and tests it.`}
                </DialogDescription>
                {id && <LastError of={"sign-in:" + id} />}
                {!id && (
                    <Stepper
                        steps={steps.map((one) => one.step ?? one.label)}
                        current={at}
                        reached={form.reached}
                        onStep={(i) => form.setTab(steps[i].value)}
                        className="mt-3"
                    />
                )}
            </DialogHeader>
            {id ? (
                <DialogSections
                    label="Parts of the provider"
                    sections={steps.map(({ value, label, icon }) => ({ id: value, label, icon }))}
                    value={form.tab}
                    onValueChange={form.setTab}
                >
                    {parts}
                    {last && (
                        <DangerZone>
                            <div className="flex flex-wrap items-center gap-3">
                                <p className="min-w-0 flex-1 text-sm text-ink-soft">
                                    People who only sign in through it can’t get in until they have
                                    a password.
                                </p>
                                <Button
                                    type="button"
                                    variant="danger"
                                    disabled={change.isPending}
                                    onClick={remove}
                                >
                                    Remove provider
                                </Button>
                            </div>
                        </DangerZone>
                    )}
                </DialogSections>
            ) : (
                <DialogBody className="sm:h-112">{parts}</DialogBody>
            )}
            <DialogFooter>
                {id ? (
                    <Button type="button" variant="secondary" onClick={onClose}>
                        Cancel
                    </Button>
                ) : at > 0 ? (
                    <Button
                        type="button"
                        variant="secondary"
                        onClick={() => form.setTab(steps[at - 1].value)}
                    >
                        Back
                    </Button>
                ) : (
                    <Button type="button" variant="secondary" onClick={onClose}>
                        Cancel
                    </Button>
                )}
                {!id && !last ? (
                    <Button key="next" type="button" onClick={form.next}>
                        Next
                    </Button>
                ) : (
                    <Button key="save" type="submit" data-save disabled={change.isPending}>
                        {id ? "Save and test" : "Create and test"}
                    </Button>
                )}
            </DialogFooter>
        </form>
    )
}
