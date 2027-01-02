import type { WorkspaceStatusAnswer } from "@kam/api"
import { useEffect, useState } from "react"
import { Button, buttonVariants, cn } from "@kam/ui"
import { setAppIconOptions, slackKeys } from "../../../../shared/api/hooks/slack"
import { useAction } from "../../../../shared/api/useAction"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { productName } from "../../../../shared/lib/product"

/** The address of the icon that the app gets: the uploaded one, or else the logo of this kam. */
export const iconAddress = "/api/v1/integrations/slack/app-icon"

// Slack shows a larger picture sharply; a smaller one is scaled up.
const sharpFrom = 512

const picture = "size-16 rounded-lg border border-line object-contain"

function Picked({
    file,
    busy,
    set,
    cancel,
}: {
    file: File
    busy: boolean
    set: () => void
    cancel: () => void
}) {
    const [address, setAddress] = useState("")
    const [small, setSmall] = useState(false)
    useEffect(() => {
        const made = URL.createObjectURL(file)
        // oxlint-disable-next-line react/set-state-in-effect -- the address of a picked picture lives only until the file changes
        setAddress(made)
        return () => URL.revokeObjectURL(made)
    }, [file])
    return (
        <div className="grid gap-3">
            <div className="flex items-center gap-3">
                {address && (
                    <img
                        src={address}
                        alt="Your new icon"
                        className={picture}
                        onLoad={({ currentTarget: { naturalWidth, naturalHeight } }) =>
                            setSmall(Math.max(naturalWidth, naturalHeight) < sharpFrom)
                        }
                    />
                )}
                <span className="min-w-0 truncate">{file.name}</span>
            </div>
            {small && (
                <p role="status" className="text-sm text-ink-faint">
                    This picture is smaller than {sharpFrom} pixels, so it will look blurry in
                    Slack.
                </p>
            )}
            <div className="flex flex-wrap gap-3">
                <Button disabled={busy} onClick={set}>
                    {busy ? "Setting…" : "Set icon"}
                </Button>
                <Button variant="ghost" disabled={busy} onClick={cancel}>
                    Cancel
                </Button>
            </div>
        </div>
    )
}

export function SetIcon({ slack, workspace }: { slack: WorkspaceStatusAnswer; workspace: string }) {
    const [file, setFile] = useState<File>()
    // The address of the icon stays the same, so the browser needs a new one to read a changed icon.
    const [version, setVersion] = useState(0)
    const set = useAction(setAppIconOptions(), [slackKeys.workspace(workspace)], () => {
        setFile(undefined)
        setVersion((before) => before + 1)
    })
    return (
        <>
            <div className="flex items-center gap-3">
                <img
                    src={`${iconAddress}?v=${version}`}
                    alt="The app’s icon now"
                    className={picture}
                />
                <p className="text-sm text-ink-faint">
                    {slack.ownIcon
                        ? "The app uses the picture you uploaded."
                        : `The app uses the logo of this ${productName}. Set it again after you change the logo.`}
                </p>
            </div>
            {file ? (
                <Picked
                    file={file}
                    busy={set.isPending}
                    set={() => set.mutate(file)}
                    cancel={() => {
                        setFile(undefined)
                        set.reset()
                    }}
                />
            ) : (
                <div className="flex flex-wrap gap-3">
                    <label
                        className={cn(
                            buttonVariants({ variant: "outline" }),
                            "relative cursor-pointer has-focus-visible:ring-2 has-focus-visible:ring-primary",
                        )}
                    >
                        Upload icon
                        <input
                            type="file"
                            className="sr-only"
                            accept="image/png,image/jpeg"
                            disabled={set.isPending}
                            onChange={(event) => {
                                setFile(event.target.files?.[0])
                                event.target.value = ""
                                set.reset()
                            }}
                        />
                    </label>
                    <Button
                        variant="outline"
                        disabled={set.isPending}
                        onClick={() => set.mutate(undefined)}
                    >
                        {set.isPending ? "Setting…" : `Use ${productName}’s icon`}
                    </Button>
                </div>
            )}
            <p className="text-xs text-ink-faint">
                PNG or JPEG, up to 2 MB. {productName} makes it square and keeps it for later
                installs.
            </p>
            {set.isSuccess && <p role="status">The app in Slack has the icon now.</p>}
            <ErrorText error={set.error} />
        </>
    )
}
