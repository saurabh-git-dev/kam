import { ChevronDown } from "@kam/ui/icons"
import { ItemPicker, type Option } from "../../../items/ItemPickers"

type Choice = Omit<Option, "selected">

/**
 * One filter of the Filter menu, as a field with the app's own picker. The first choice is "all"; with several
 * allowed, picking a choice adds or removes it and "all" clears them. The field shows the chosen choices as the menu does.
 */
export function FilterPicker({
    name,
    title,
    chosen,
    choices,
    multiple = false,
    search,
    change,
}: {
    name: string
    title: string
    /** The chosen ids; one at most unless several are allowed. */
    chosen: string[]
    choices: Choice[]
    multiple?: boolean
    /** The search box's words, for a list that can be long. */
    search?: string
    change: (chosen: string[]) => void
}) {
    const isChosen = (id: string) =>
        multiple ? (id ? chosen.includes(id) : !chosen.length) : (chosen[0] ?? "") === id
    const options = choices.map((one) => ({ ...one, selected: isChosen(one.id) }))
    const shown = options.filter((one) => one.selected)
    const choose = (id: string) => {
        if (!multiple || !id) return change([id].filter(Boolean))
        change(chosen.includes(id) ? chosen.filter((one) => one !== id) : [...chosen, id])
    }
    return (
        <div className="grid gap-1">
            <ItemPicker
                fieldId={"filter-" + name}
                name={name}
                title={title}
                multiple={multiple}
                search={search}
                busy={false}
                disabled={false}
                options={options}
                onChoose={choose}
            >
                <span className="flex min-w-0 flex-wrap items-center gap-x-3 gap-y-1">
                    {(shown.length ? shown : options.slice(0, 1)).map((one) => (
                        <span key={one.id} className="flex min-w-0 items-center gap-2 truncate">
                            {one.display ?? one.text}
                        </span>
                    ))}
                </span>
                {multiple && <ChevronDown size={12} />}
            </ItemPicker>
        </div>
    )
}

/** The choices of a filter on a list: all of it, then "none" when the filter has it, then each entry. */
export function listChoices(all: string, none: string, list: Choice[]): Choice[] {
    return [{ id: "", text: all }, ...(none ? [{ id: "none", text: none }] : []), ...list]
}
