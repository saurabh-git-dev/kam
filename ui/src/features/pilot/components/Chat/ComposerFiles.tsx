import { useEffect, useRef, useState } from "react"
import { Paperclip, X } from "@kam/ui/icons"
import { maxChatFiles } from "../../../../shared/api/hooks/pilotFiles"
import type { PilotComposer } from "../../hooks/usePilotComposer"
import { PilotFile } from "../../PilotFile"
import { TipButton } from "../../TipButton"

/** Adds files to the next question. Pilot opens them only when the question needs them. */
export function AttachButton({
    composer,
    disabled,
}: {
    composer: PilotComposer
    disabled: boolean
}) {
    const input = useRef<HTMLInputElement>(null)
    return (
        <>
            <TipButton
                label="Add files"
                tip="Add images, PDFs or text files"
                disabled={disabled || composer.files.length >= maxChatFiles}
                onClick={() => input.current?.click()}
            >
                <Paperclip />
            </TipButton>
            <input
                ref={input}
                type="file"
                multiple
                hidden
                aria-label="Files for Pilot"
                onChange={(event) => {
                    composer.add([...(event.target.files ?? [])])
                    event.target.value = ""
                }}
            />
        </>
    )
}

function Picked({ file, drop }: { file: File; drop: () => void }) {
    const [address, setAddress] = useState("")
    useEffect(() => {
        const made = URL.createObjectURL(file)
        // oxlint-disable-next-line react/set-state-in-effect -- the address of a picked file lives only until the file changes
        setAddress(made)
        return () => URL.revokeObjectURL(made)
    }, [file])
    return (
        <li className="flex max-w-60 items-center rounded-lg border border-line p-1.5 text-[13px]">
            {address && (
                <PilotFile name={file.name} mediaType={file.type} size={file.size} src={address}>
                    <TipButton label={"Remove " + file.name} className="size-6" onClick={drop}>
                        <X size={13} />
                    </TipButton>
                </PilotFile>
            )}
        </li>
    )
}

/** The files that go with the next question, before it is sent. */
export function PickedFiles({ composer }: { composer: PilotComposer }) {
    if (!composer.files.length) return null
    return (
        <ul className="flex flex-wrap gap-2 px-1 pb-2" aria-label="Files to send">
            {composer.files.map((file, i) => (
                <Picked key={i + file.name} file={file} drop={() => composer.drop(file)} />
            ))}
        </ul>
    )
}
