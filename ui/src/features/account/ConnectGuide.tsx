import { useState, type ReactNode } from "react"
import {
    Button,
    DialogBody,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
} from "@kam/ui"
import { ChevronRight } from "@kam/ui/icons"
import { CopyField, List, Popup, RowButton, RowText } from "../settings/SettingsParts"
import { productName } from "../../shared/lib/product"

type Guide = { name: string; about: string; steps: (address: string) => ReactNode }

const signIn = (
    <p className="text-sm text-ink-faint">
        The sign-in opens {productName} in your browser. There you choose what it may do. Then start
        a new session.
    </p>
)

const guides: Guide[] = [
    {
        name: "Claude Code",
        about: "Two commands in a terminal",
        steps: (address) => (
            <>
                <CopyField
                    label={`1. Add ${productName}`}
                    value={`claude mcp add --scope user --transport http ${productName} ${address}`}
                />
                <CopyField label="2. Sign in" value={`claude mcp login ${productName}`} />
                {signIn}
                <p className="text-sm text-ink-faint">
                    This also works for Claude Code in the Claude desktop app.
                </p>
            </>
        ),
    },
    {
        name: "Codex",
        about: "Two commands in a terminal",
        steps: (address) => (
            <>
                <CopyField
                    label={`1. Add ${productName}`}
                    value={`codex mcp add ${productName} --url ${address}`}
                />
                <CopyField label="2. Sign in" value={`codex mcp login ${productName}`} />
                {signIn}
            </>
        ),
    },
    {
        name: "Other tools",
        about: "The MCP address",
        steps: () => (
            <>
                <p className="text-sm text-ink-faint">
                    Add it as a remote MCP server (streamable HTTP) with OAuth. The tool has to
                    describe itself at a web address, as Claude Code and Codex do. If it asks for a
                    client ID instead, add an app under Your own apps.
                </p>
            </>
        ),
    },
]

export function ConnectGuide({ problem }: { problem: string }) {
    const [open, setOpen] = useState<Guide | null>(null)
    const address = location.origin + "/mcp"
    return (
        <section aria-labelledby="connect-guide-title">
            <h2 id="connect-guide-title" className="text-base font-semibold">
                Guide to connect
            </h2>
            <p className="mt-1 text-ink-faint">
                Let an AI tool use {productName} as you. It works in projects where AI is allowed,
                and what it reads goes to the AI service behind it.
            </p>
            {problem ? (
                <p
                    role="status"
                    className="mt-4 rounded-lg border bg-panel px-4 py-3 text-ink-faint"
                >
                    {problem}
                </p>
            ) : (
                <div className="mt-4">
                    <List label="Tools">
                        {guides.map((guide) => (
                            <RowButton key={guide.name} onClick={() => setOpen(guide)}>
                                <RowText title={guide.name} about={guide.about} />
                                <ChevronRight size={16} className="text-ink-faint" aria-hidden />
                            </RowButton>
                        ))}
                    </List>
                </div>
            )}
            <Popup wide value={open} onClose={() => setOpen(null)}>
                {(guide) => (
                    <>
                        <DialogHeader>
                            <DialogTitle>
                                Connect {guide.name === "Other tools" ? "another tool" : guide.name}
                            </DialogTitle>
                            <DialogDescription className="sr-only">{guide.about}</DialogDescription>
                        </DialogHeader>
                        <DialogBody className="gap-3">
                            <CopyField label="MCP address" value={address} />
                            {guide.steps(address)}
                        </DialogBody>
                        <DialogFooter>
                            <Button onClick={() => setOpen(null)}>Done</Button>
                        </DialogFooter>
                    </>
                )}
            </Popup>
        </section>
    )
}
