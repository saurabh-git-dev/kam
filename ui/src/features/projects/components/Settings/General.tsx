import { Button, Input, Textarea, cn } from "@kam/ui"
import { useId, useState, type FormEvent } from "react"
import { Section } from "../../../settings/SettingsParts"
import { useRenameProject, type Project } from "../../useProjects"

const field = cn("grid gap-1.5 text-sm font-medium")

/** The key first, which stays since item keys and links use it; then the name and the short description. */
export function General({ workspace, project }: { workspace: string; project: Project }) {
    const rename = useRenameProject(workspace, project.key)
    const [saved, setSaved] = useState(false)
    const id = useId()
    function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault()
        const fields = new FormData(event.currentTarget)
        setSaved(false)
        rename.mutate(
            {
                name: String(fields.get("name") ?? ""),
                description: String(fields.get("description") ?? ""),
            },
            { onSuccess: () => setSaved(true) },
        )
    }
    return (
        <Section
            title="General"
            about="The name and a short description, shown on the Projects list."
        >
            <form
                className="grid max-w-xl gap-4"
                onSubmit={submit}
                onChange={() => setSaved(false)}
            >
                <p className="text-sm text-muted">
                    Key <strong className="font-semibold text-foreground">{project.key}</strong>. It
                    stays the same, so item keys and links keep working.
                </p>
                <label className={field} htmlFor={id + "name"}>
                    Name
                    <Input
                        id={id + "name"}
                        name="name"
                        required
                        maxLength={120}
                        defaultValue={project.name}
                    />
                </label>
                <label className={field} htmlFor={id + "description"}>
                    Description
                    <Textarea
                        id={id + "description"}
                        name="description"
                        rows={3}
                        maxLength={500}
                        defaultValue={project.description}
                    />
                </label>
                {rename.error && <p role="alert">Couldn’t save: {rename.error.message}</p>}
                <div className="flex items-center gap-3">
                    <Button type="submit" disabled={rename.isPending}>
                        Save
                    </Button>
                    {saved && (
                        <span role="status" className="text-sm text-muted">
                            Saved.
                        </span>
                    )}
                </div>
            </form>
        </Section>
    )
}
