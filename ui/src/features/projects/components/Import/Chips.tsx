/** One choice of a few, each as a chip. */
export function Chips<T extends string>({
    name,
    legend,
    options,
    value,
    onChoose,
}: {
    name: string
    legend: string
    options: { id: T; text: string }[]
    value: T | undefined
    onChoose: (id: T) => void
}) {
    return (
        <fieldset className="flex flex-wrap gap-2">
            <legend className="sr-only">{legend}</legend>
            {options.map((one) => (
                <label
                    key={one.id}
                    className={
                        "flex cursor-pointer items-center gap-2 rounded-md border px-3 py-1.5 text-sm has-focus-visible:ring-2 has-focus-visible:ring-primary " +
                        (value === one.id
                            ? "border-primary bg-primary/10 text-primary-text"
                            : "border-line")
                    }
                >
                    <input
                        type="radio"
                        name={name}
                        value={one.id}
                        checked={value === one.id}
                        onChange={() => onChoose(one.id)}
                        className="sr-only"
                    />
                    {one.text}
                </label>
            ))}
        </fieldset>
    )
}
