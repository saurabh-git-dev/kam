import { productName } from "../../shared/lib/product"
import type { ProjectSetting } from "@kam/api"
import { useId } from "react"
import { PickField } from "../../shared/components/PickField"
import { pilotKeys, setProjectPilotOptions } from "../../shared/api/hooks/pilot"
import { useAction } from "../../shared/api/useAction"
import { ErrorText } from "../../shared/components/ErrorText"
import { usePilotStatus } from "./usePilotStatus"

type Reads = "readFiles" | "readCode" | "readSource" | "inComments"

export function ProjectPilotAccess({
    workspace,
    projectKey,
}: {
    workspace: string
    projectKey: string
}) {
    const ai = usePilotStatus(workspace)
    const id = useId()
    const save = useAction(setProjectPilotOptions(projectKey), [pilotKeys.status(workspace)])
    const project = ai.data?.projects.find((p) => p.key === projectKey)
    if (!project?.canManage) return null
    const shown = {
        ...project,
        ...(save.isPending ? (save.variables as Partial<ProjectSetting>) : {}),
    }
    const hosts = ai.data?.codeHosts ?? []
    const named = hosts.length
        ? new Intl.ListFormat("en", { type: "conjunction" }).format(hosts)
        : ""
    const reads: [Reads, string, string][] = [
        [
            "readFiles",
            "Attached files",
            "Text and code of up to 1 MB, and the images, PDFs and Office files that the model can read. Files added to a chat are always read.",
        ],
        [
            "readCode",
            "Linked issues and pull requests" + (named && " on " + named),
            hosts.length
                ? "Descriptions, comments, reviews and changed code, read with the account that the person who asks has linked there. Answers in comments only use public repositories."
                : "No code host is connected yet. An admin can connect one under Integrations.",
        ],
        [
            "readSource",
            "All code of the connected repositories",
            "To answer questions about code, find causes and make plans. It reads with the linked account of the person who asks, and skips files that hold passwords, such as .env. Answers in comments only use public repositories.",
        ],
        [
            "inComments",
            "Show Pilot’s findings from this project in other projects’ comments",
            "When someone asks @Pilot in a comment in another project, Pilot reads this project with their access. When this is on, the answer is posted for everyone on that work item, including people who can’t open this project. When it’s off, only the person who asked sees the answer.",
        ],
    ]
    return (
        <section className="rounded-lg border border-line bg-panel p-4 text-sm">
            <p className="mb-3 text-ink-faint">
                What Pilot may do with this project’s work items. People only ever get answers from
                projects they can read themselves. Coding agents that people connect can only read,
                and not at all when this is off.
                {!ai.data?.enabled &&
                    ` Pilot is turned off for the whole ${productName} right now.`}
            </p>
            <label htmlFor={id}>Access</label>
            <div className="mt-1">
                <PickField
                    id={id}
                    label="Access"
                    value={shown.mode}
                    disabled={save.isPending}
                    options={[
                        { value: "act", label: "Read, suggest and make clear changes" },
                        { value: "propose", label: "Read and suggest changes" },
                        { value: "read", label: "Read only" },
                        { value: "off", label: "Off" },
                    ]}
                    onChange={(mode) => save.mutate({ mode: mode as ProjectSetting["mode"] })}
                />
            </div>
            {shown.mode !== "off" && (
                <fieldset className="mt-4 space-y-3" disabled={save.isPending}>
                    <legend className="mb-2 font-medium">Pilot may also read</legend>
                    {reads.map(([key, title, text]) => (
                        <label key={key} className="flex items-start gap-2">
                            <input
                                type="checkbox"
                                className="mt-1"
                                checked={shown[key]}
                                onChange={(e) => save.mutate({ [key]: e.target.checked })}
                            />
                            <span>
                                {title}
                                <span className="block text-ink-faint">{text}</span>
                            </span>
                        </label>
                    ))}
                    <p className="text-ink-faint">
                        What Pilot reads is sent to the AI provider to answer the question. Likely
                        passwords and keys are removed first.
                    </p>
                </fieldset>
            )}
            <ErrorText error={save.error} />
        </section>
    )
}
