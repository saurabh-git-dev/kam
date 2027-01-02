import { useQuery } from "@tanstack/react-query"
import { defaultsOptions } from "../../../shared/api/hooks/features"
import { ErrorText } from "../../../shared/components/ErrorText"
import { can, useMe } from "../../../shared/lib/me"
import { ItemPicker } from "../../items/components/Pickers/ItemPicker"

/** In the New project form: one of the workspace's presets to start from, or none. */
export function PresetField({
    value,
    onChange,
    fieldId,
    disabled,
}: {
    value: string
    onChange: (key: string) => void
    fieldId: string
    disabled: boolean
}) {
    // The presets are read with the defaults, which only those who manage features may read.
    const readable = can(useMe().data, "features.manage")
    const defaults = useQuery({ ...defaultsOptions(), enabled: readable })
    const presets = defaults.data?.projects.presets ?? []
    if (defaults.error) return <ErrorText error={defaults.error} />
    if (!presets.length) return null
    const chosen = presets.find((one) => one.key === value)
    return (
        <div className="grid gap-1.5 text-sm font-medium">
            <ItemPicker
                title="Start from"
                name="preset"
                fieldId={fieldId}
                search="Find presets"
                options={[
                    { id: "", text: "No preset", selected: !chosen },
                    ...presets.map((one) => ({
                        id: one.key,
                        text: one.name + " " + (one.about ?? ""),
                        selected: one === chosen,
                        display: <span className="truncate">{one.name}</span>,
                    })),
                ]}
                onChoose={onChange}
                busy={disabled}
                disabled={disabled}
            >
                {chosen?.name ?? "No preset"}
            </ItemPicker>
            {chosen?.about && <p className="text-xs font-normal text-muted">{chosen.about}</p>}
        </div>
    )
}
