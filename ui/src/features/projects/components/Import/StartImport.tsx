import { Button } from "@kam/ui"
import { Upload } from "@kam/ui/icons"
import { useState, type FormEvent } from "react"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { useStartImport } from "../../hooks/useImports"
import { firstSource, typedBefore, type Source, type Typed } from "../../importForm"
import { TrackerFields } from "./TrackerFields"
import { sources, type Run } from "./types"
import { More, Steps } from "../../../settings/SettingsParts"

/** The form in steps: the tracker, then only its fields, then finding the items. It starts with the last import's
 *  tracker and what was typed for it, never its token. */
export function StartImport({ projectKey, last }: { projectKey: string; last?: Run }) {
    const [source, setSource] = useState<Source>(firstSource(last))
    // Only the fields of the tracker used last time are filled in.
    const typed = (name: keyof Typed) => typedBefore(last, source, name)
    const start = useStartImport(projectKey, source)
    function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault()
        const form = new FormData(event.currentTarget)
        if (source === "csv" && form.get("onlyOpen") === "on") form.set("onlyOpen", "true")
        start.mutate(form)
    }
    return (
        <form className="grid max-w-xl gap-4" onSubmit={submit} onChange={() => start.reset()}>
            <Steps
                className=""
                steps={[
                    {
                        title: last
                            ? "Choose the tracker to import again from"
                            : "Choose the tracker",
                        children: (
                            <fieldset className="flex flex-wrap gap-2">
                                <legend className="sr-only">Import from</legend>
                                {sources.map(([id, name]) => (
                                    <label
                                        key={id}
                                        className={
                                            "flex cursor-pointer items-center gap-2 rounded-md border px-3 py-1.5 text-sm has-focus-visible:ring-2 has-focus-visible:ring-ring " +
                                            (source === id
                                                ? "border-primary bg-primary/10 text-accent"
                                                : "border-line")
                                        }
                                    >
                                        <input
                                            type="radio"
                                            name="tracker"
                                            value={id}
                                            checked={source === id}
                                            onChange={() => setSource(id)}
                                            className="sr-only"
                                        />
                                        {name}
                                    </label>
                                ))}
                            </fieldset>
                        ),
                    },
                    {
                        title: "Say where the items are",
                        children: (
                            <div className="grid gap-3">
                                <TrackerFields source={source} typed={typed} />
                                <More className="mt-6" defaultOpen={!!typed("api")}>
                                    <label className="flex items-center gap-2 text-sm">
                                        <input type="checkbox" name="onlyOpen" />
                                        Only work that is not done or cancelled
                                    </label>
                                    {source !== "csv" && (
                                        <label className="flex items-center gap-2 text-sm">
                                            <input type="checkbox" name="noComments" />
                                            Leave out the comments
                                        </label>
                                    )}
                                    {source === "github" && (
                                        <label className="grid gap-1 text-sm font-medium">
                                            GitHub Enterprise API address
                                            <input
                                                name="api"
                                                defaultValue={typed("api")}
                                                placeholder="https://github.example.com/api/v3"
                                                autoComplete="off"
                                            />
                                        </label>
                                    )}
                                </More>
                            </div>
                        ),
                    },
                    {
                        title: "Find the items",
                        children: (
                            <>
                                <p className="text-sm text-muted">
                                    Next you choose which status each item gets. People are matched
                                    by email
                                    {source === "github" ? " or their linked GitHub account" : ""};
                                    others are left unassigned and listed.
                                </p>
                                <ErrorText error={start.error} />
                                <Button type="submit" className="w-fit" disabled={start.isPending}>
                                    <Upload size={15} aria-hidden />
                                    {start.isPending ? "Starting…" : "Find items"}
                                </Button>
                            </>
                        ),
                    },
                ]}
            />
        </form>
    )
}
