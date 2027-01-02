import type { SignInProvider } from "@kam/api"
import {
    Button,
    DialogBody,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
    Tabs,
    TabsList,
    TabsTrigger,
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
    return (
        <form ref={form.form} noValidate onSubmit={form.submit} className="contents">
            <DialogHeader>
                <DialogTitle>
                    {id ? form.name : form.open ? "Add a provider" : "Sign in with " + kind.name}
                </DialogTitle>
                <DialogDescription>
                    {id
                        ? `Changes to every tab are saved together, and ${productName} tests them.`
                        : `Fill in each tab, then ${productName} creates the provider and tests it.`}
                </DialogDescription>
                {id && <LastError of={"sign-in:" + id} />}
                <Tabs value={form.tab} onValueChange={(value) => form.setTab(String(value))}>
                    <TabsList
                        variant="line"
                        className="w-full justify-start overflow-x-auto border-b border-line"
                    >
                        {steps.map((step, i) => (
                            <TabsTrigger
                                key={step.value}
                                value={step.value}
                                disabled={!id && i > form.reached}
                                className="flex-none px-3"
                            >
                                {!id && <span className="text-ink-faint">{i + 1}.</span>}{" "}
                                {step.label}
                            </TabsTrigger>
                        ))}
                    </TabsList>
                </Tabs>
            </DialogHeader>
            <DialogBody className="gap-3">
                <ConnectionTab provider={provider} redirectUrl={redirectUrl} form={form} />
                <AccessTab provider={provider} form={form} />
                <RolesTab provider={provider} form={form} />
                {form.open && <SessionsTab form={form} />}
                {change.error && (
                    <p role="alert">
                        {(form.savedBut ? "Saved, but: " : "") + change.error.message}
                    </p>
                )}
                {form.said && (
                    <p role="status" className="text-sm text-ink-faint">
                        {form.said}
                    </p>
                )}
            </DialogBody>
            <DialogFooter>
                {id && (
                    <Button
                        type="button"
                        variant="destructive"
                        className="mr-auto"
                        disabled={change.isPending}
                        onClick={() =>
                            confirm(
                                {
                                    title: "Remove this provider?",
                                    about: "People who only sign in through it can’t get in until they have a password.",
                                    action: "Remove",
                                    danger: true,
                                },
                                () => form.removeProvider(onClose),
                            )
                        }
                    >
                        Remove
                    </Button>
                )}
                <Button type="button" variant="outline" onClick={onClose}>
                    Close
                </Button>
                {!id && at > 0 && (
                    <Button
                        type="button"
                        variant="outline"
                        onClick={() => form.setTab(steps[at - 1].value)}
                    >
                        Back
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
