import { ItemPicker } from "../../items/components/Pickers/ItemPicker"
import { More } from "../../settings/SettingsParts"
import type { CopySettings } from "../hooks/useCopySettings"
import type { Project } from "../useProjects"

function ProjectName({ project }: { project: Project }) {
    return (
        <>
            <span className="truncate">{project.name}</span>
            <span className="shrink-0 text-xs text-ink-faint">
                {project.key}
                {project.archivedAt && " · Archived"}
            </span>
        </>
    )
}

/** In the New project form: the project to copy settings from, and once one is chosen, which of them. */
export function CopySettingsFields({
    copy,
    fieldId,
    disabled,
}: {
    copy: CopySettings
    fieldId: string
    disabled: boolean
}) {
    const { managed, source, parts, copied } = copy
    if (!managed.length) return null
    return (
        <div className="grid gap-2">
            <div className="grid gap-1.5 text-sm font-medium">
                <ItemPicker
                    title="Copy settings from"
                    name="copyFrom"
                    fieldId={fieldId}
                    search
                    options={[
                        { id: "", text: "Default settings", selected: !source },
                        ...managed.map((one) => ({
                            id: one.key,
                            text: one.name,
                            keywords: one.key + (one.archivedAt ? " archived" : ""),
                            selected: one === source,
                            hint: one.key + (one.archivedAt ? " · Archived" : ""),
                        })),
                    ]}
                    onChoose={copy.choose}
                    busy={disabled}
                    disabled={disabled}
                >
                    {source ? <ProjectName project={source} /> : "Default settings"}
                </ItemPicker>
            </div>
            {source && (
                <More title="What to copy">
                    <div className="grid gap-2 sm:grid-cols-2">
                        {parts.map(({ id, name }) => (
                            <label key={id} className="flex items-center gap-2">
                                <input
                                    type="checkbox"
                                    checked={copied.includes(id)}
                                    disabled={disabled}
                                    onChange={(event) => copy.setCopied(id, event.target.checked)}
                                />
                                {name}
                            </label>
                        ))}
                    </div>
                    <p className="text-xs text-ink-faint">
                        Whatever you leave out starts with the defaults. Work items are never
                        copied.
                    </p>
                </More>
            )}
        </div>
    )
}
