import { Button } from "@kam/ui"
import { Search } from "@kam/ui/icons"
import { useState, type FormEvent } from "react"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { useStartImport } from "../../hooks/useImports"
import { firstSource, typedBefore, type Source, type Typed } from "../../importForm"
import { Chips } from "./Chips"
import { TrackerFields } from "./TrackerFields"
import { sources, type Run } from "./types"
import { More, Steps } from "../../../settings/SettingsParts"

/** The form in steps: the tracker, then only its fields, then finding the items. It starts with the last import's
 *  tracker and what was typed for it, never its token. */
export function StartImport({ projectKey, last }: { projectKey: string; last?: Run }) {
    const [source, setSource] = useState<Source>(firstSource(last))
    const typed = (name: keyof Typed) => typedBefore(last, source, name)
    const start = useStartImport(projectKey, source)
    function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault()
        const form = new FormData(event.currentTarget)
        // A file goes up as a form, where a box that is checked says "true".
        if (source === "file")
            for (const box of ["onlyOpen", "noComments", "archived"])
                if (form.get(box) === "on") form.set(box, "true")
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
                            <Chips
                                name="tracker"
                                legend="Import from"
                                options={sources}
                                value={source}
                                onChoose={setSource}
                            />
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
                                    <label className="flex items-center gap-2 text-sm">
                                        <input type="checkbox" name="noComments" />
                                        Leave out the comments
                                    </label>
                                    {source === "file" && (
                                        <label className="flex items-center gap-2 text-sm">
                                            <input type="checkbox" name="archived" />
                                            Also bring archived cards of a Trello board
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
                                <p className="text-sm text-ink-faint">
                                    Next you see what was found and check its statuses and people.
                                    Nothing is added before you say so.
                                </p>
                                <ErrorText error={start.error} />
                                <Button type="submit" className="w-fit" disabled={start.isPending}>
                                    <Search size={15} aria-hidden />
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
