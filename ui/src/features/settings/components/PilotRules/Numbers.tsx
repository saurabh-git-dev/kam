import type { Rules, RulesInput } from "@kam/api"
import { Button } from "@kam/ui"
import type { UseMutationResult } from "@tanstack/react-query"

type Field = keyof Rules & keyof RulesInput

/** A form of whole numbers of the team's rules, each with its bounds, saved together. */
export function Numbers({
    title,
    rules,
    save,
    fields,
}: {
    title?: string
    rules: Rules
    save: UseMutationResult<void, Error, RulesInput>
    fields: [Field, string, number, number][]
}) {
    return (
        <form
            className="grid gap-4"
            key={fields.map(([name]) => rules[name]).join()}
            onSubmit={(event) => {
                event.preventDefault()
                const form = new FormData(event.currentTarget)
                save.mutate(
                    Object.fromEntries(
                        fields.map(([name]) => [name, Math.round(Number(form.get(name)))]),
                    ),
                )
            }}
        >
            {title && <h3 className="font-semibold">{title}</h3>}
            <div className="flex flex-wrap gap-4">
                {fields.map(([name, label, min, max]) => (
                    <label key={name}>
                        {label}
                        <input
                            name={name}
                            type="number"
                            required
                            min={min}
                            max={max}
                            step="1"
                            defaultValue={Number(rules[name])}
                        />
                    </label>
                ))}
            </div>
            <Button type="submit" className="justify-self-start" disabled={save.isPending}>
                {save.isPending ? "Saving…" : "Save changes"}
            </Button>
        </form>
    )
}
