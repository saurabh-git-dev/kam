import { buttonVariants } from "@kam/ui"
import { Download } from "@kam/ui/icons"
import { useState } from "react"
import { Section, Steps } from "../../../settings/SettingsParts"

/** Downloads everything in a project, for people who manage it, in two steps. Also for an archived one. */
export function Export({ projectKey }: { projectKey: string }) {
    const [files, setFiles] = useState(true)
    const href =
        "/api/v1/projects/" +
        encodeURIComponent(projectKey) +
        "/export" +
        (files ? "" : "?files=false")
    return (
        <Section
            title="Export"
            about="Download this project as a zip file: every work item with its comments and history as JSON, a Markdown page for each item, and the attached files. Statuses, labels, modules, cycles, fields and members are in it too. Each export is written to the History."
        >
            <div className="max-w-xl">
                <Steps
                    className=""
                    steps={[
                        {
                            title: "Choose what goes in",
                            children: (
                                <>
                                    <label className="flex items-center gap-2 text-sm">
                                        <input
                                            type="checkbox"
                                            checked={files}
                                            onChange={(event) => setFiles(event.target.checked)}
                                        />
                                        Include the attached files
                                    </label>
                                    <p className="text-sm text-muted">
                                        Items in other projects are named only if you can open them.
                                        People are listed by their names.
                                    </p>
                                </>
                            ),
                        },
                        {
                            title: "Download it",
                            children: (
                                <a
                                    className={buttonVariants({ variant: "outline" }) + " w-fit"}
                                    href={href}
                                    download
                                >
                                    <Download size={15} aria-hidden />
                                    Download export
                                </a>
                            ),
                        },
                    ]}
                />
            </div>
        </Section>
    )
}
