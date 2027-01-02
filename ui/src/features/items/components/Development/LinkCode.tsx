import {
    Button,
    DialogBody,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
    Input,
} from "@kam/ui"
import type { CodeHostView } from "@kam/api"
import type { FormEvent } from "react"
import { codeHost } from "../../../../providers/registry"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { Popup } from "../../../settings/SettingsParts"
import { addDialogSize } from "../ItemPanel/styles"

type Props = {
    open: boolean
    close: () => void
    host: CodeHostView
    itemKey: string
    busy: boolean
    error: Error | null
    link: (url: string) => void
}

/** Links an issue, a pull request, a branch or a commit to the item by its URL. */
export function LinkCode({ open, close, ...props }: Props) {
    return (
        <Popup value={open || null} size={() => addDialogSize} onClose={close}>
            {() => <LinkForm close={close} {...props} />}
        </Popup>
    )
}

function LinkForm({ close, host, itemKey, busy, error, link }: Omit<Props, "open">) {
    const kind = codeHost(host.kind)
    const { name } = host
    const request = kind?.mergeRequests ? "merge request" : "pull request"
    const mentions = kind?.mentions ?? "title, description, branch name or commit message"
    const submit = (event: FormEvent<HTMLFormElement>) => {
        event.preventDefault()
        link(String(new FormData(event.currentTarget).get("url")))
    }
    return (
        <form aria-label={"Link from " + name} className="contents" onSubmit={submit}>
            <DialogHeader>
                <DialogTitle>Link from {name}</DialogTitle>
                <DialogDescription>
                    Or mention {itemKey} in a {request} or issue {mentions} to link it by itself.
                </DialogDescription>
            </DialogHeader>
            <DialogBody className="gap-3">
                <div className="grid gap-1.5 text-sm">
                    <label htmlFor="link-code-url">{name} URL</label>
                    <Input
                        id="link-code-url"
                        autoFocus
                        name="url"
                        type="url"
                        required
                        maxLength={2048}
                        placeholder={kind?.example ?? "https://git.example.com/owner/repo/pulls/1"}
                        aria-describedby="link-code-hint"
                    />
                    <small id="link-code-hint">A {request}, issue, branch or commit</small>
                </div>
                <ErrorText error={error} />
            </DialogBody>
            <DialogFooter>
                <Button type="button" variant="secondary" onClick={close}>
                    Cancel
                </Button>
                <Button type="submit" disabled={busy}>
                    {busy ? "Linking…" : "Link"}
                </Button>
            </DialogFooter>
        </form>
    )
}
